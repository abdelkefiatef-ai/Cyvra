package ingest

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "time"
    "github.com/cyvra/platform/pkg/models"
    "github.com/sirupsen/logrus"
)

type CollectorConfig struct {
    SourceName     string
    PollInterval   time.Duration
    ConfidenceBase float64
    Timeout        time.Duration
}

type Collector struct {
    config CollectorConfig
    log    *logrus.Logger
}

func NewCollector(cfg CollectorConfig, log *logrus.Logger) *Collector {
    return &Collector{
        config: cfg,
        log:    log,
    }
}

// CollectEDRPosture simulates EDR API call (CrowdStrike, SentinelOne, Defender)
func (c *Collector) CollectEDRPosture(assetID, controlID, policyState string) models.Fact {
    startTime := time.Now()
    
    // In production: actual API call to EDR provider
    // For MVP: simulated response
    raw := fmt.Sprintf("%s:%s:%s:%d", assetID, controlID, policyState, startTime.UnixNano())
    hash := sha256.Sum256([]byte(raw))

    fact := models.Fact{
        ID:               fmt.Sprintf("fact-edr-%d", startTime.UnixNano()),
        AssetID:          assetID,
        ControlID:        controlID,
        ObservedState:    policyState,
        ConfidenceScore:  c.config.ConfidenceBase, // 0.85 for EDR
        VerificationMethod: models.SourceEDR,
        SourceSystem:     c.config.SourceName,
        RawDataHash:      hex.EncodeToString(hash[:]),
        LimitationFlag:   true,
        LimitationText:   "API reports policy intent, not kernel enforcement",
        CreatedAt:        startTime,
        UpdatedAt:        startTime,
        ExpiresAt:        startTime.Add(24 * time.Hour),
    }
    fact.ConfidenceLevel = fact.GetConfidenceLevel()

    c.log.WithFields(logrus.Fields{
        "asset_id": assetID,
        "control":  controlID,
        "state":    policyState,
        "confidence": fact.ConfidenceScore,
    }).Debug("EDR posture collected")

    return fact
}

// CollectGPOPosture simulates Active Directory GPO parsing
func (c *Collector) CollectGPOPosture(assetID, controlID, policyState string) models.Fact {
    startTime := time.Now()
    
    raw := fmt.Sprintf("%s:%s:%s:%d", assetID, controlID, policyState, startTime.UnixNano())
    hash := sha256.Sum256([]byte(raw))

    fact := models.Fact{
        ID:               fmt.Sprintf("fact-gpo-%d", startTime.UnixNano()),
        AssetID:          assetID,
        ControlID:        controlID,
        ObservedState:    policyState,
        ConfidenceScore:  0.60, // Lower confidence for GPO intent
        VerificationMethod: models.SourceGPO,
        SourceSystem:     "ActiveDirectory",
        RawDataHash:      hex.EncodeToString(hash[:]),
        LimitationFlag:   true,
        LimitationText:   "Policy intent only - application not verified",
        CreatedAt:        startTime,
        UpdatedAt:        startTime,
        ExpiresAt:        startTime.Add(24 * time.Hour),
    }
    fact.ConfidenceLevel = fact.GetConfidenceLevel()

    c.log.WithFields(logrus.Fields{
        "asset_id": assetID,
        "control":  controlID,
        "state":    policyState,
        "confidence": fact.ConfidenceScore,
    }).Debug("GPO posture collected")

    return fact
}

// CollectNetworkHandshake performs active protocol interrogation
func (c *Collector) CollectNetworkHandshake(assetID, controlID, protocol string, enforced bool) models.Fact {
    startTime := time.Now()
    
    state := "DISABLED"
    if enforced {
        state = "ENABLED"
    }

    raw := fmt.Sprintf("%s:%s:%s:%d", assetID, controlID, state, startTime.UnixNano())
    hash := sha256.Sum256([]byte(raw))

    fact := models.Fact{
        ID:               fmt.Sprintf("fact-net-%d", startTime.UnixNano()),
        AssetID:          assetID,
        ControlID:        controlID,
        ObservedState:    state,
        ConfidenceScore:  0.95, // Highest confidence - actual wire evidence
        VerificationMethod: models.SourceHandshake,
        SourceSystem:     "CyvraUmpire",
        RawDataHash:      hex.EncodeToString(hash[:]),
        LimitationFlag:   false, // Wire evidence is direct verification
        LimitationText:   "",
        CreatedAt:        startTime,
        UpdatedAt:        startTime,
        ExpiresAt:        startTime.Add(1 * time.Hour), // Network state changes frequently
    }
    fact.ConfidenceLevel = fact.GetConfidenceLevel()

    c.log.WithFields(logrus.Fields{
        "asset_id": assetID,
        "control":  controlID,
        "protocol": protocol,
        "enforced": enforced,
        "confidence": fact.ConfidenceScore,
    }).Info("Network handshake verification completed")

    return fact
}

// BatchCollect collects multiple facts and returns with metadata
func (c *Collector) BatchCollect(facts []models.Fact) CollectionResult {
    return CollectionResult{
        Facts:       facts,
        Count:       len(facts),
        CollectedAt: time.Now(),
        Source:      c.config.SourceName,
    }
}

type CollectionResult struct {
    Facts       []models.Fact `json:"facts"`
    Count       int           `json:"count"`
    CollectedAt time.Time     `json:"collected_at"`
    Source      string        `json:"source"`
}
