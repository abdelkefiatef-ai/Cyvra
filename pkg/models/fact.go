package models

import (
    "crypto/sha256"
    "encoding/hex"
    "time"
    "fmt"
)

// SourceType represents the 5 Pillars of Cyvra Ingestion
type SourceType string

const (
    SourceGPO        SourceType = "GPO_INTENT"
    SourceEDR        SourceType = "EDR_REPORTED"
    SourceHandshake  SourceType = "WIRE_OBSERVED"
    SourceNetFlow    SourceType = "BEHAVIORAL"
    SourceIdentity   SourceType = "IDENTITY"
)

// ConfidenceLevel for UI rendering
type ConfidenceLevel string

const (
    ConfidenceVerified   ConfidenceLevel = "VERIFIED"    // > 0.95
    ConfidenceHigh       ConfidenceLevel = "HIGH"        // 0.80 - 0.95
    ConfidenceMedium     ConfidenceLevel = "MEDIUM"      // 0.60 - 0.80
    ConfidenceLow        ConfidenceLevel = "LOW"         // < 0.60
)

// Fact represents a single security posture observation
type Fact struct {
    ID               string        `json:"id" bson:"id"`
    AssetID          string        `json:"asset_id" bson:"asset_id"`
    ControlID        string        `json:"control_id" bson:"control_id"`
    ObservedState    string        `json:"observed_state" bson:"observed_state"`
    ConfidenceScore  float64       `json:"confidence_score" bson:"confidence_score"`
    ConfidenceLevel  ConfidenceLevel `json:"confidence_level" bson:"confidence_level"`
    VerificationMethod SourceType  `json:"verification_method" bson:"verification_method"`
    SourceSystem     string        `json:"source_system" bson:"source_system"`
    RawDataHash      string        `json:"raw_data_hash" bson:"raw_data_hash"`
    LimitationFlag   bool          `json:"limitation_flag" bson:"limitation_flag"`
    LimitationText   string        `json:"limitation_text" bson:"limitation_text"`
    CreatedAt        time.Time     `json:"created_at" bson:"created_at"`
    UpdatedAt        time.Time     `json:"updated_at" bson:"updated_at"`
    ExpiresAt        time.Time     `json:"expires_at" bson:"expires_at"`
}

// ComputeHash generates SHA256 hash for audit integrity
func (f *Fact) ComputeHash() string {
    raw := fmt.Sprintf("%s:%s:%s:%s:%d", 
        f.AssetID, 
        f.ControlID, 
        f.ObservedState, 
        f.SourceSystem,
        f.CreatedAt.Unix(),
    )
    hash := sha256.Sum256([]byte(raw))
    return hex.EncodeToString(hash[:])
}

// GetConfidenceLevel converts score to human-readable level
func (f *Fact) GetConfidenceLevel() ConfidenceLevel {
    if f.ConfidenceScore >= 0.95 {
        return ConfidenceVerified
    } else if f.ConfidenceScore >= 0.80 {
        return ConfidenceHigh
    } else if f.ConfidenceScore >= 0.60 {
        return ConfidenceMedium
    }
    return ConfidenceLow
}

// Conflict represents a detected policy discrepancy
type Conflict struct {
    ID             string  `json:"id"`
    AssetID        string  `json:"asset_id"`
    ControlID      string  `json:"control_id"`
    ConflictType   string  `json:"conflict_type"` // GHOST_POLICY, DRIFT, MISMATCH
    SourceA        string  `json:"source_a"`
    StateA         string  `json:"state_a"`
    ConfidenceA    float64 `json:"confidence_a"`
    SourceB        string  `json:"source_b"`
    StateB         string  `json:"state_b"`
    ConfidenceB    float64 `json:"confidence_b"`
    RiskScore      float64 `json:"risk_score"`
    RequiresReview bool    `json:"requires_review"`
    CreatedAt      time.Time `json:"created_at"`
}
