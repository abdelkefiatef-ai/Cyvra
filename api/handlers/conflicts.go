package handlers

import (
    "encoding/json"
    "net/http"
    "time"
    "github.com/gorilla/mux"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/security"
    "github.com/sirupsen/logrus"
)

type ConflictHandler struct {
    db     *graph.Driver
    log    *logrus.Logger
    secCtx *security.Context
}

type ConflictResponse struct {
    ID             string    `json:"id"`
    AssetID        string    `json:"asset_id"`
    AssetHostname  string    `json:"asset_hostname"`
    ControlID      string    `json:"control_id"`
    ConflictType   string    `json:"conflict_type"`
    SourceA        string    `json:"source_a"`
    StateA         string    `json:"state_a"`
    ConfidenceA    float64   `json:"confidence_a"`
    SourceB        string    `json:"source_b"`
    StateB         string    `json:"state_b"`
    ConfidenceB    float64   `json:"confidence_b"`
    RiskScore      float64   `json:"risk_score"`
    RiskLevel      string    `json:"risk_level"` // LOW, MEDIUM, HIGH, CRITICAL
    RequiresReview bool      `json:"requires_review"`
    Status         string    `json:"status"` // OPEN, IN_REVIEW, RESOLVED, FALSE_POSITIVE
    CreatedAt      time.Time `json:"created_at"`
    ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
    Resolution     string    `json:"resolution,omitempty"`
}

func NewConflictHandler(db *graph.Driver, log *logrus.Logger, secCtx *security.Context) *ConflictHandler {
    return &ConflictHandler{
        db:     db,
        log:    log,
        secCtx: secCtx,
    }
}

func (h *ConflictHandler) GetConflicts(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    ctx := r.Context()
    
    // Parse query parameters
    status := r.URL.Query().Get("status")
    riskLevel := r.URL.Query().Get("risk_level")
    assetID := r.URL.Query().Get("asset_id")
    
    conflicts, err := h.db.GetConflicts(ctx, graph.ConflictFilter{
        Status:    status,
        RiskLevel: riskLevel,
        AssetID:   assetID,
    })
    if err != nil {
        h.log.WithError(err).Error("Failed to get conflicts")
        http.Error(w, "Failed to retrieve conflicts", http.StatusInternalServerError)
        return
    }

    // Enrich with asset hostnames
    var responses []ConflictResponse
    for _, c := range conflicts {
        asset, err := h.db.GetAsset(ctx, c.AssetID)
        hostname := c.AssetID
        if err == nil {
            hostname = asset.Hostname
        }

        responses = append(responses, ConflictResponse{
            ID:             c.ID,
            AssetID:        c.AssetID,
            AssetHostname:  hostname,
            ControlID:      c.ControlID,
            ConflictType:   c.ConflictType,
            SourceA:        c.SourceA,
            StateA:         c.StateA,
            ConfidenceA:    c.ConfidenceA,
            SourceB:        c.SourceB,
            StateB:         c.StateB,
            ConfidenceB:    c.ConfidenceB,
            RiskScore:      c.RiskScore,
            RiskLevel:      getRiskLevel(c.RiskScore),
            RequiresReview: c.RequiresReview,
            Status:         c.Status,
            CreatedAt:      c.CreatedAt,
            ResolvedAt:     c.ResolvedAt,
            Resolution:     c.Resolution,
        })
    }

    h.log.WithFields(logrus.Fields{
        "user_id": claims.UserID,
        "count":   len(responses),
    }).Info("Conflicts retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(responses)
}

func (h *ConflictHandler) GetConflict(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    vars := mux.Vars(r)
    conflictID := vars["id"]

    ctx := r.Context()
    
    conflict, err := h.db.GetConflictByID(ctx, conflictID)
    if err != nil {
        h.log.WithError(err).WithField("conflict_id", conflictID).Error("Failed to get conflict")
        http.Error(w, "Conflict not found", http.StatusNotFound)
        return
    }

    response := ConflictResponse{
        ID:             conflict.ID,
        AssetID:        conflict.AssetID,
        ControlID:      conflict.ControlID,
        ConflictType:   conflict.ConflictType,
        SourceA:        conflict.SourceA,
        StateA:         conflict.StateA,
        ConfidenceA:    conflict.ConfidenceA,
        SourceB:        conflict.SourceB,
        StateB:         conflict.StateB,
        ConfidenceB:    conflict.ConfidenceB,
        RiskScore:      conflict.RiskScore,
        RiskLevel:      getRiskLevel(conflict.RiskScore),
        RequiresReview: conflict.RequiresReview,
        Status:         conflict.Status,
        CreatedAt:      conflict.CreatedAt,
    }

    h.log.WithFields(logrus.Fields{
        "user_id":     claims.UserID,
        "conflict_id": conflictID,
    }).Info("Conflict details retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *ConflictHandler) ResolveConflict(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    vars := mux.Vars(r)
    conflictID := vars["id"]

    var req struct {
        Status     string `json:"status"`
        Resolution string `json:"resolution"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    if req.Status != "RESOLVED" && req.Status != "FALSE_POSITIVE" {
        http.Error(w, "Invalid status", http.StatusBadRequest)
        return
    }

    ctx := r.Context()
    
    now := time.Now()
    err := h.db.ResolveConflict(ctx, conflictID, req.Status, req.Resolution, claims.UserID, now)
    if err != nil {
        h.log.WithError(err).Error("Failed to resolve conflict")
        http.Error(w, "Failed to resolve conflict", http.StatusInternalServerError)
        return
    }

    // Audit log
    h.secCtx.AuditLog.Log(
        "CONFLICT_RESOLVED",
        claims.UserID,
        conflictID,
        req.Status,
    )

    h.log.WithFields(logrus.Fields{
        "user_id":     claims.UserID,
        "conflict_id": conflictID,
        "status":      req.Status,
    }).Info("Conflict resolved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "success",
        "id":     conflictID,
    })
}

func getRiskLevel(score float64) string {
    if score >= 0.9 {
        return "CRITICAL"
    } else if score >= 0.7 {
        return "HIGH"
    } else if score >= 0.5 {
        return "MEDIUM"
    }
    return "LOW"
}
