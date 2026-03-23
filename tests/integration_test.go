package tests

import (
    "context"
    "testing"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/ingest"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
)

func TestFactIngestion(t *testing.T) {
    log := logrus.New()
    log.SetLevel(logrus.ErrorLevel) // Suppress logs during test

    // Skip if no Neo4j available
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    db, err := graph.NewNeo4jDriver(graph.Config{
        URI:      "neo4j://localhost:7687",
        Username: "neo4j",
        Password: "password",
        Database: "neo4j",
    }, log)
    assert.NoError(t, err)
    defer db.Close()

    collector := ingest.NewCollector(ingest.CollectorConfig{
        SourceName:     "TestEDR",
        ConfidenceBase: 0.85,
    }, log)

    fact := collector.CollectEDRPosture("test-asset-01", "LSA_PROTECTION", "ENABLED")

    ctx := context.Background()
    err = db.UpsertFact(ctx, fact)
    assert.NoError(t, err)

    // Verify fact was stored
    facts, err := db.GetAssetPosture(ctx, "test-asset-01")
    assert.NoError(t, err)
    assert.Len(t, facts, 1)
    assert.Equal(t, "ENABLED", facts[0].ObservedState)
}

func TestConflictDetection(t *testing.T) {
    log := logrus.New()
    log.SetLevel(logrus.ErrorLevel)

    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    db, _ := graph.NewNeo4jDriver(graph.Config{
        URI:      "neo4j://localhost:7687",
        Username: "neo4j",
        Password: "password",
    }, log)
    defer db.Close()

    // Insert conflicting facts
    ctx := context.Background()
    
    edrFact := ingest.NewCollector(ingest.CollectorConfig{SourceName: "EDR"}, log).
        CollectEDRPosture("conflict-test", "SMB_SIGNING", "ENABLED")
    gpoFact := ingest.NewCollector(ingest.CollectorConfig{SourceName: "GPO"}, log).
        CollectGPOPosture("conflict-test", "SMB_SIGNING", "DISABLED")

    db.UpsertFact(ctx, edrFact)
    db.UpsertFact(ctx, gpoFact)

    // Detect conflict
    conflicts, err := db.FindConflicts(ctx)
    assert.NoError(t, err)
    assert.GreaterOrEqual(t, len(conflicts), 1)
    assert.Equal(t, "GHOST_POLICY", conflicts[0].ConflictType)
}
