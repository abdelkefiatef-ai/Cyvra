package handlers

import (
    "encoding/json"
    "net/http"
    "time"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/security"
    "github.com/sirupsen/logrus"
)

type OverviewHandler struct {
    db     *graph.Driver
    log    *logrus.Logger
    secCtx *security.Context
}

type OverviewResponse struct {
    RiskScore          float64              `json:"risk_score"`
    TotalAssets        int                  `json:"total_assets"`
    TotalConflicts     int                  `json:"total_conflicts"`
    CriticalConflicts  int                  `json:"critical_conflicts"`
    RemediationComplete float64             `json:"remediation_complete"`
    TrendData          []TrendPoint         `json:"trend_data"`
    AssetDistribution  []AssetDistribution  `json:"asset_distribution"`
    TopConflicts       []ConflictSummary    `json:"top_conflicts"`
    LastUpdated        time.Time            `json:"last_updated"`
}

type TrendPoint struct {
    Date  string  `json:"date"`
    Score float64 `json:"score"`
}

type AssetDistribution struct {
    Type  string `json:"type"`
    Count int    `json:"count"`
}

type ConflictSummary struct {
    ID          string  `json:"id"`
    AssetID     string  `json:"asset_id"`
    ControlID   string  `json:"control_id"`
    RiskScore   float64 `json:"risk_score"`
    CreatedAt   time.Time `json:"created_at"`
}

func NewOverviewHandler(db *graph.Driver, log *logrus.Logger, secCtx *security.Context) *OverviewHandler {
    return &OverviewHandler{
        db:     db,
        log:    log,
        secCtx: secCtx,
    }
}

func (h *OverviewHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
    claims, ok := r.Context().Value("claims").(*security.Claims)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    ctx := r.Context()
    
    // Get total assets
    totalAssets, err := h.db.GetAssetCount(ctx)
    if err != nil {
        h.log.WithError(err).Error("Failed to get asset count")
        http.Error(w, "Failed to retrieve overview", http.StatusInternalServerError)
        return
    }

    // Get total conflicts
    totalConflicts, err := h.db.GetConflictCount(ctx, "")
    if err != nil {
        h.log.WithError(err).Error("Failed to get conflict count")
        http.Error(w, "Failed to retrieve overview", http.StatusInternalServerError)
        return
    }

    // Get critical conflicts
    criticalConflicts, err := h.db.GetConflictCount(ctx, "CRITICAL")
    if err != nil {
        h.log.WithError(err).Error("Failed to get critical conflict count")
        http.Error(w, "Failed to retrieve overview", http.StatusInternalServerError)
        return
    }

    // Get risk score (weighted average of conflict risk scores)
    riskScore, err := h.db.GetOverallRiskScore(ctx)
    if err != nil {
        h.log.WithError(err).Error("Failed to get risk score")
        riskScore = 0.0
    }

    // Get trend data (last 30 days)
    trendData, err := h.db.GetRiskTrend(ctx, 30)
    if err != nil {
        h.log.WithError(err).Error("Failed to get trend data")
        trendData = []graph.TrendPoint{}
    }

    // Get asset distribution
    assetDist, err := h.db.GetAssetDistribution(ctx)
    if err != nil {
        h.log.WithError(err).Error("Failed to get asset distribution")
        assetDist = []graph.AssetDistribution{}
    }

    // Get top conflicts
    topConflicts, err := h.db.GetTopConflicts(ctx, 5)
    if err != nil {
        h.log.WithError(err).Error("Failed to get top conflicts")
        topConflicts = []graph.ConflictSummary{}
    }

    // Calculate remediation completion
    remediationComplete, err := h.db.GetRemediationCompletion(ctx)
    if err != nil {
        h.log.WithError(err).Error("Failed to get remediation completion")
        remediationComplete = 0.0
    }

    response := OverviewResponse{
        RiskScore:          riskScore,
        TotalAssets:        totalAssets,
        TotalConflicts:     totalConflicts,
        CriticalConflicts:  criticalConflicts,
        RemediationComplete: remediationComplete,
        TrendData:          convertTrendData(trendData),
        AssetDistribution:  convertAssetDistribution(assetDist),
        TopConflicts:       convertConflictSummary(topConflicts),
        LastUpdated:        time.Now(),
    }

    h.log.WithFields(logrus.Fields{
        "user_id":      claims.UserID,
        "risk_score":   riskScore,
        "conflicts":    totalConflicts,
    }).Info("Overview retrieved")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func convertTrendData(points []graph.TrendPoint) []TrendPoint {
    result := make([]TrendPoint, len(points))
    for i, p := range points {
        result[i] = TrendPoint{
            Date:  p.Date,
            Score: p.Score,
        }
    }
    return result
}

func convertAssetDistribution(dist []graph.AssetDistribution) []AssetDistribution {
    result := make([]AssetDistribution, len(dist))
    for i, d := range dist {
        result[i] = AssetDistribution{
            Type:  d.Type,
            Count: d.Count,
        }
    }
    return result
}

func convertConflictSummary(conflicts []graph.ConflictSummary) []ConflictSummary {
    result := make([]ConflictSummary, len(conflicts))
    for i, c := range conflicts {
        result[i] = ConflictSummary{
            ID:        c.ID,
            AssetID:   c.AssetID,
            ControlID: c.ControlID,
            RiskScore: c.RiskScore,
            CreatedAt: c.CreatedAt,
        }
    }
    return result
}
