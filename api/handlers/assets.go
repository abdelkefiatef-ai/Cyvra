package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "time"
    "github.com/gorilla/mux"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/security"
    "github.com/sirupsen/logrus"
)

type AssetHandler struct {
    db     *graph.Driver
    log    *logrus.Logger
    secCtx *security.Context
}

type AssetResponse struct {
    ID                 string    `json:"id"`
    Hostname           string    `json:"hostname"`
    AssetType          string    `json:"asset_type"` // WORKSTATION, SERVER, DC
    Tier               int       `json:"tier"`       // 0, 1, 2
    VerificationStatus string    `json:"verification_status"`
    FactCount          int       `json:"fact_count"`
    ConflictCount      int       `json:"conflict_count"`
    LastSeen           time.Time `json:"last_seen"`
    Facts              []FactDetail `json:"facts,omitempty"`
}

type FactDetail struct {
    ControlID        string  `json:"control_id"`
    State            string  `json:"state"`
    Confidence       float64 `json:"confidence"`
    ConfidenceLevel  string  `json:"confidence_level"`
    Source           string  `json:"source"`
    LimitationFlag   bool    `json:"limitation_flag"`
    LimitationText   string  `json:"limitation_text"`
    LastVerified     time.Time `json:"last_verified"`
}

func NewAssetHandler(db *graph.Driver, log *logrus.Logger, secCtx *security.Context) *AssetHandler {
    return &AssetHandler{
        db:     db,
        log:    log,
        secCtx: secCtx,
    }
}

func (h *AssetHandler) GetAssets(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    ctx := r.Context()
    
    // Parse query parameters
    tier := r.URL.Query().Get("tier")
    assetType := r.URL.Query().Get("type")
    status := r.URL.Query().Get("status")
    limitStr := r.URL.Query().Get("limit")
    
    limit := 100
    if limitStr != "" {
        if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 && parsed <= 1000 {
            limit = parsed
        }
    }

    assets, err := h.db.GetAssets(ctx, graph.AssetFilter{
        Tier:       tier,
        AssetType:  assetType,
        Status:     status,
        Limit:      limit,
    })
    if err != nil {
        h.log.WithError(err).Error("Failed to get assets")
        http.Error(w, "Failed to retrieve assets", http.StatusInternalServerError)
        return
    }

    h.log.WithFields(logrus.Fields{
        "user_id": claims.UserID,
        "count":   len(assets),
    }).Info("Assets retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(assets)
}

func (h *AssetHandler) GetAsset(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    vars := mux.Vars(r)
    assetID := vars["id"]

    ctx := r.Context()
    
    asset, err := h.db.GetAsset(ctx, assetID)
    if err != nil {
        h.log.WithError(err).WithField("asset_id", assetID).Error("Failed to get asset")
        http.Error(w, "Asset not found", http.StatusNotFound)
        return
    }

    // Get facts for this asset
    facts, err := h.db.GetAssetPosture(ctx, assetID)
    if err != nil {
        h.log.WithError(err).Error("Failed to get asset facts")
        http.Error(w, "Failed to retrieve asset facts", http.StatusInternalServerError)
        return
    }

    // Get conflict count
    conflicts, err := h.db.GetAssetConflicts(ctx, assetID)
    if err != nil {
        h.log.WithError(err).Error("Failed to get asset conflicts")
        http.Error(w, "Failed to retrieve asset conflicts", http.StatusInternalServerError)
        return
    }

    response := AssetResponse{
        ID:                 asset.ID,
        Hostname:           asset.Hostname,
        AssetType:          asset.AssetType,
        Tier:               asset.Tier,
        VerificationStatus: asset.VerificationStatus,
        FactCount:          len(facts),
        ConflictCount:      len(conflicts),
        LastSeen:           asset.LastSeen,
    }

    // Convert facts to detail format
    for _, fact := range facts {
        response.Facts = append(response.Facts, FactDetail{
            ControlID:      fact.ControlID,
            State:          fact.ObservedState,
            Confidence:     fact.ConfidenceScore,
            ConfidenceLevel: string(fact.ConfidenceLevel),
            Source:         fact.SourceSystem,
            LimitationFlag: fact.LimitationFlag,
            LimitationText: fact.LimitationText,
            LastVerified:   fact.UpdatedAt,
        })
    }

    h.log.WithFields(logrus.Fields{
        "user_id":  claims.UserID,
        "asset_id": assetID,
    }).Info("Asset details retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *AssetHandler) GetAssetFacts(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    vars := mux.Vars(r)
    assetID := vars["id"]

    ctx := r.Context()
    
    facts, err := h.db.GetAssetPosture(ctx, assetID)
    if err != nil {
        h.log.WithError(err).Error("Failed to get asset facts")
        http.Error(w, "Failed to retrieve facts", http.StatusInternalServerError)
        return
    }

    h.log.WithFields(logrus.Fields{
        "user_id":  claims.UserID,
        "asset_id": assetID,
        "count":    len(facts),
    }).Info("Asset facts retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(facts)
}
