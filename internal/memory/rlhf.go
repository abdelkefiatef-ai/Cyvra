package memory

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/neo4j/neo4j-go-driver/v5/neo4j"
    "github.com/sirupsen/logrus"
)

type Precedent struct {
    ID           string    `json:"id"`
    ConflictType string    `json:"conflict_type"`
    ControlID    string    `json:"control_id"`
    ActionTaken  string    `json:"action_taken"`
    HumanFeedback string   `json:"human_feedback"`
    Outcome      string    `json:"outcome"`
    Similarity   float64   `json:"similarity"`
    CreatedAt    time.Time `json:"created_at"`
    UsedCount    int       `json:"used_count"`
}

type MemoryStore struct {
    driver neo4j.DriverWithContext
    log    *logrus.Logger
}

func NewMemoryStore(uri, user, password string, log *logrus.Logger) (*MemoryStore, error) {
    driver, err := neo4j.NewDriverWithContext(
        uri,
        neo4j.BasicAuth(user, password, ""),
    )
    if err != nil {
        return nil, err
    }

    return &MemoryStore{
        driver: driver,
        log:    log,
    }, nil
}

func (m *MemoryStore) Close() error {
    return m.driver.Close(context.Background())
}

func (m *MemoryStore) StorePrecedent(ctx context.Context, precedent Precedent) error {
    session := m.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeWrite,
    })
    defer session.Close(ctx)

    query := `
        CREATE (p:Precedent {
            id: $id,
            conflict_type: $conflict_type,
            control_id: $control_id,
            action_taken: $action_taken,
            human_feedback: $human_feedback,
            outcome: $outcome,
            created_at: datetime(),
            used_count: 0
        })
    `

    params := map[string]interface{}{
        "id":             precedent.ID,
        "conflict_type":  precedent.ConflictType,
        "control_id":     precedent.ControlID,
        "action_taken":   precedent.ActionTaken,
        "human_feedback": precedent.HumanFeedback,
        "outcome":        precedent.Outcome,
    }

    _, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
        return tx.Run(ctx, query, params)
    })

    if err != nil {
        m.log.WithError(err).Error("Failed to store precedent")
        return fmt.Errorf("failed to store precedent: %w", err)
    }

    m.log.WithField("precedent_id", precedent.ID).Info("Precedent stored")
    return nil
}

func (m *MemoryStore) FindSimilarPrecedents(ctx context.Context, conflictType, controlID string, limit int) ([]Precedent, error) {
    session := m.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeRead,
    })
    defer session.Close(ctx)

    query := `
        MATCH (p:Precedent)
        WHERE p.conflict_type = $conflict_type OR p.control_id = $control_id
        RETURN p
        ORDER BY p.used_count DESC, p.created_at DESC
        LIMIT $limit
    `

    params := map[string]interface{}{
        "conflict_type": conflictType,
        "control_id":    controlID,
        "limit":         limit,
    }

    results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (neo4j.Result, error) {
        return tx.Run(ctx, query, params)
    })
    if err != nil {
        return nil, err
    }

    var precedents []Precedent
    for results.Next(ctx) {
        record := results.Record()
        node := record.Values[0].(neo4j.Node)
        
        precedent := Precedent{
            ID:            node.Props["id"].(string),
            ConflictType:  node.Props["conflict_type"].(string),
            ControlID:     node.Props["control_id"].(string),
            ActionTaken:   node.Props["action_taken"].(string),
            HumanFeedback: node.Props["human_feedback"].(string),
            Outcome:       node.Props["outcome"].(string),
            CreatedAt:     time.Now(), // Parse from datetime
            UsedCount:     int(node.Props["used_count"].(int64)),
        }
        precedents = append(precedents, precedent)
    }

    return precedents, nil
}

func (m *MemoryStore) IncrementPrecedentUse(ctx context.Context, precedentID string) error {
    session := m.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeWrite,
    })
    defer session.Close(ctx)

    query := `
        MATCH (p:Precedent {id: $id})
        SET p.used_count = p.used_count + 1
    `

    params := map[string]interface{}{"id": precedentID}

    _, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
        return tx.Run(ctx, query, params)
    })

    return err
}

// GetLearningSummary returns statistics for dashboard
func (m *MemoryStore) GetLearningSummary(ctx context.Context) (map[string]interface{}, error) {
    session := m.driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeRead,
    })
    defer session.Close(ctx)

    query := `
        MATCH (p:Precedent)
        RETURN 
            count(p) as total_precedents,
            sum(p.used_count) as total_uses,
            avg(p.used_count) as avg_uses
    `

    results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (neo4j.Result, error) {
        return tx.Run(ctx, query, nil)
    })
    if err != nil {
        return nil, err
    }

    summary := make(map[string]interface{})
    if results.Next(ctx) {
        record := results.Record()
        summary["total_precedents"] = record.Values[0]
        summary["total_uses"] = record.Values[1]
        summary["avg_uses"] = record.Values[2]
    }

    return summary, nil
}
