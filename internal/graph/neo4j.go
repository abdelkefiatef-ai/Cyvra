package graph

import (
    "context"
    "fmt"
    "time"
    "github.com/neo4j/neo4j-go-driver/v5/neo4j"
    "github.com/sirupsen/logrus"
    "github.com/cyvra/platform/pkg/models"
)

type Config struct {
    URI      string
    Username string
    Password string
    Database string
    MaxPool  int
    Timeout  time.Duration
}

type Driver struct {
    driver neo4j.DriverWithContext
    config Config
    log    *logrus.Logger
}

func NewNeo4jDriver(cfg Config, log *logrus.Logger) (*Driver, error) {
    driver, err := neo4j.NewDriverWithContext(
        cfg.URI,
        neo4j.BasicAuth(cfg.Username, cfg.Password, ""),
        func(conf *neo4j.Config) {
            conf.MaxConnectionPoolSize = cfg.MaxPool
            conf.ConnectionAcquisitionTimeout = cfg.Timeout
        },
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create neo4j driver: %w", err)
    }

    // Verify connectivity
    if err := driver.VerifyConnectivity(context.Background()); err != nil {
        return nil, fmt.Errorf("failed to verify neo4j connectivity: %w", err)
    }

    log.WithFields(logrus.Fields{
        "uri": cfg.URI,
        "pool_size": cfg.MaxPool,
    }).Info("Neo4j connection established")

    return &Driver{
        driver: driver,
        config: cfg,
        log:    log,
    }, nil
}

func (d *Driver) Close() error {
    ctx := context.Background()
    return d.driver.Close(ctx)
}

func (d *Driver) UpsertFact(ctx context.Context, fact models.Fact) error {
    session := d.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeWrite,
        DatabaseName: d.config.Database,
    })
    defer session.Close(ctx)

    query := `
        MERGE (a:Asset {id: $asset_id})
        ON CREATE SET a.created_at = datetime()
        ON MATCH SET a.updated_at = datetime()
        
        MERGE (c:Control {id: $control_id})
        
        MERGE (a)-[r:HAS_POSTURE {
            source: $source,
            method: $method
        }]->(c)
        ON CREATE SET 
            r.created_at = datetime(),
            r.confidence = $confidence,
            r.confidence_level = $confidence_level,
            r.limitation = $limitation,
            r.limitation_text = $limitation_text,
            r.data_hash = $data_hash
        ON MATCH SET 
            r.updated_at = datetime(),
            r.confidence = $confidence,
            r.confidence_level = $confidence_level,
            r.state = $state,
            r.data_hash = $data_hash
    `

    params := map[string]interface{}{
        "asset_id":        fact.AssetID,
        "control_id":      fact.ControlID,
        "state":           fact.ObservedState,
        "confidence":      fact.ConfidenceScore,
        "confidence_level": string(fact.GetConfidenceLevel()),
        "source":          fact.SourceSystem,
        "method":          string(fact.VerificationMethod),
        "limitation":      fact.LimitationFlag,
        "limitation_text": fact.LimitationText,
        "data_hash":       fact.RawDataHash,
    }

    _, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
        return tx.Run(ctx, query, params)
    })

    if err != nil {
        d.log.WithError(err).WithField("asset_id", fact.AssetID).Error("Failed to upsert fact")
        return fmt.Errorf("failed to upsert fact: %w", err)
    }

    d.log.WithField("asset_id", fact.AssetID).Debug("Fact upserted successfully")
    return nil
}

func (d *Driver) FindConflicts(ctx context.Context) ([]models.Conflict, error) {
    session := d.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeRead,
        DatabaseName: d.config.Database,
    })
    defer session.Close(ctx)

    // Detect Ghost Policies: EDR says Enabled, GPO says Disabled
    query := `
        MATCH (a:Asset)-[e1:HAS_POSTURE]->(c:Control)
        MATCH (a)-[e2:HAS_POSTURE]->(c)
        WHERE e1.source <> e2.source
        AND e1.state <> e2.state
        AND e1.confidence >= 0.6
        AND e2.confidence >= 0.6
        RETURN 
            a.id as asset_id,
            c.id as control_id,
            e1.source as source_a,
            e1.state as state_a,
            e1.confidence as confidence_a,
            e2.source as source_b,
            e2.state as state_b,
            e2.confidence as confidence_b
    `

    results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (neo4j.Result, error) {
        return tx.Run(ctx, query, nil)
    })
    if err != nil {
        return nil, fmt.Errorf("failed to find conflicts: %w", err)
    }

    var conflicts []models.Conflict
    for results.Next(ctx) {
        record := results.Record()
        
        // Calculate risk score based on confidence delta
        confA := record.Values[4].(float64)
        confB := record.Values[7].(float64)
        riskScore := (confA + confB) / 2.0

        conflicts = append(conflicts, models.Conflict{
            ID:             fmt.Sprintf("conflict-%d", time.Now().UnixNano()),
            AssetID:        record.Values[0].(string),
            ControlID:      record.Values[1].(string),
            ConflictType:   "GHOST_POLICY",
            SourceA:        record.Values[2].(string),
            StateA:         record.Values[3].(string),
            ConfidenceA:    confA,
            SourceB:        record.Values[5].(string),
            StateB:         record.Values[6].(string),
            ConfidenceB:    confB,
            RiskScore:      riskScore,
            RequiresReview: riskScore > 0.7,
            CreatedAt:      time.Now(),
        })
    }

    d.log.WithField("conflict_count", len(conflicts)).Info("Conflicts detected")
    return conflicts, nil
}

func (d *Driver) GetAssetPosture(ctx context.Context, assetID string) ([]models.Fact, error) {
    session := d.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeRead,
        DatabaseName: d.config.Database,
    })
    defer session.Close(ctx)

    query := `
        MATCH (a:Asset {id: $asset_id})-[r:HAS_POSTURE]->(c:Control)
        RETURN 
            a.id as asset_id,
            c.id as control_id,
            r.state as state,
            r.confidence as confidence,
            r.confidence_level as confidence_level,
            r.source as source,
            r.method as method,
            r.limitation as limitation,
            r.limitation_text as limitation_text,
            r.data_hash as data_hash
    `

    params := map[string]interface{}{"asset_id": assetID}
    
    results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (neo4j.Result, error) {
        return tx.Run(ctx, query, params)
    })
    if err != nil {
        return nil, err
    }

    var facts []models.Fact
    for results.Next(ctx) {
        record := results.Record()
        facts = append(facts, models.Fact{
            AssetID:          record.Values[0].(string),
            ControlID:        record.Values[1].(string),
            ObservedState:    record.Values[2].(string),
            ConfidenceScore:  record.Values[3].(float64),
            ConfidenceLevel:  models.ConfidenceLevel(record.Values[4].(string)),
            SourceSystem:     record.Values[5].(string),
            VerificationMethod: models.SourceType(record.Values[6].(string)),
            LimitationFlag:   record.Values[7].(bool),
            LimitationText:   record.Values[8].(string),
            RawDataHash:      record.Values[9].(string),
        })
    }

    return facts, nil
}
