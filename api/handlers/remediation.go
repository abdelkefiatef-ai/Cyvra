package handlers

import (
    "encoding/json"
    "net/http"
    "time"
    "fmt"
    "github.com/gorilla/mux"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/debate"
    "github.com/cyvra/platform/internal/security"
    "github.com/sirupsen/logrus"
)

type RemediationHandler struct {
    db     *graph.Driver
    log    *logrus.Logger
    secCtx *security.Context
}

type RemediationRequest struct {
    ConflictID string `json:"conflict_id"`
}

type RemediationResponse struct {
    ID              string  `json:"id"`
    ConflictID      string  `json:"conflict_id"`
    ActionType      string  `json:"action_type"`
    TemplateID      string  `json:"template_id"`
    RiskReduction   float64 `json:"risk_reduction"`
    BusinessImpact  string  `json:"business_impact"`
    Status          string  `json:"status"`
    CreatedAt       time.Time `json:"created_at"`
    RequiresApproval bool   `json:"requires_approval"`
}

func NewRemediationHandler(db *graph.Driver, log *logrus.Logger, secCtx *security.Context) *RemediationHandler {
    return &RemediationHandler{
        db:     db,
        log:    log,
        secCtx: secCtx,
    }
}

func (h *RemediationHandler) ProposeRemediation(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var req RemediationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    h.log.WithFields(logrus.Fields{
        "user_id":    claims.UserID,
        "conflict_id": req.ConflictID,
    }).Info("Remediation proposed")

    // Get conflict details
    conflict, err := h.db.GetConflict(r.Context(), req.ConflictID)
    if err != nil {
        http.Error(w, "Conflict not found", http.StatusNotFound)
        return
    }

    // Trigger Swarm debate for remediation proposal
    swarmResult := debate.TriggerSwarm([]graph.Conflict{*conflict}, h.log)
    if swarmResult == nil {
        http.Error(w, "Failed to generate remediation proposal", http.StatusInternalServerError)
        return
    }

    // Create remediation record
    response := RemediationResponse{
        ID:              fmt.Sprintf("rem-%d", time.Now().UnixNano()),
        ConflictID:      req.ConflictID,
        ActionType:      swarmResult.Verdict.ApprovedAction,
        TemplateID:      swarmResult.Verdict.ApprovedAction,
        RiskReduction:   conflict.RiskScore,
        BusinessImpact:  "MEDIUM", // From swarm result
        Status:          "PENDING",
        CreatedAt:       time.Now(),
        RequiresApproval: conflict.RiskScore > 0.7,
    }

    // Store in database
    err = h.db.CreateRemediation(r.Context(), response)
    if err != nil {
        http.Error(w, "Failed to store remediation", http.StatusInternalServerError)
        return
    }

    // Audit log
    h.secCtx.AuditLog.Log(
        "REMEDIATION_PROPOSED",
        claims.UserID,
        response.ID,
        "SUCCESS",
    )

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *RemediationHandler) ApproveRemediation(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    vars := mux.Vars(r)
    remediationID := vars["id"]

    h.log.WithFields(logrus.Fields{
        "user_id":        claims.UserID,
        "remediation_id": remediationID,
    }).Info("Remediation approved")

    // Get remediation details
    remediation, err := h.db.GetRemediation(r.Context(), remediationID)
    if err != nil {
        http.Error(w, "Remediation not found", http.StatusNotFound)
        return
    }

    // Check if user has approval权限
    if !h.secCtx.RequireRole(claims, "admin") && remediation.RequiresApproval {
        http.Error(w, "Insufficient permissions", http.StatusForbidden)
        return
    }

    // Update status
    remediation.Status = "APPROVED"
    err = h.db.UpdateRemediation(r.Context(), *remediation)
    if err != nil {
        http.Error(w, "Failed to update remediation", http.StatusInternalServerError)
        return
    }

    // Execute remediation via template
    err = h.executeRemediation(r.Context(), remediation)
    if err != nil {
        remediation.Status = "FAILED"
        h.db.UpdateRemediation(r.Context(), *remediation)
        http.Error(w, "Remediation execution failed", http.StatusInternalServerError)
        return
    }

    remediation.Status = "EXECUTED"
    h.db.UpdateRemediation(r.Context(), *remediation)

    // Audit log
    h.secCtx.AuditLog.Log(
        "REMEDIATION_APPROVED",
        claims.UserID,
        remediationID,
        "SUCCESS",
    )

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "approved",
        "id":     remediationID,
    })
}

func (h *RemediationHandler) executeRemediation(ctx context.Context, rem *RemediationResponse) error {
    // In production: Execute via SOAR/EDR API
    // For MVP: Log the action
    h.log.WithFields(logrus.Fields{
        "template_id": rem.TemplateID,
        "conflict_id": rem.ConflictID,
    }).Info("Executing remediation template")

    // Placeholder for actual execution
    // - Call EDR API to update policy
    // - Call AD to update GPO
    // - Call firewall to update rules
    return nil
}
