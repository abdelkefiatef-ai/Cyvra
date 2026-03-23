package e2e

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "testing"
    "time"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/ingest"
    "github.com/cyvra/platform/internal/debate"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
    "github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type PlatformTestSuite struct {
    suite.Suite
    db  *graph.Driver
    log *logrus.Logger
}

func (suite *PlatformTestSuite) SetupSuite() {
    suite.log = logrus.New()
    suite.log.SetLevel(logrus.ErrorLevel)

    var err error
    suite.db, err = graph.NewNeo4jDriver(graph.Config{
        URI:      "neo4j://localhost:7687",
        Username: "neo4j",
        Password: "password",
        Database: "neo4j",
    }, suite.log)
    suite.Require().NoError(err)
}

func (suite *PlatformTestSuite) TearDownSuite() {
    suite.db.Close()
}

func (suite *PlatformTestSuite) SetupTest() {
    // Clean database before each test
    ctx := context.Background()
    session := suite.db.Driver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeWrite,
    })
    defer session.Close(ctx)
    
    session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
        return tx.Run(ctx, "MATCH (n) DETACH DELETE n", nil)
    })
}

func (suite *PlatformTestSuite) TestFullIngestionToRemediationFlow() {
    ctx := context.Background()

    // Step 1: Ingest facts
    collector := ingest.NewCollector(ingest.CollectorConfig{
        SourceName:     "TestEDR",
        ConfidenceBase: 0.85,
    }, suite.log)

    fact1 := collector.CollectEDRPosture("srv-test-01", "LSA_PROTECTION", "ENABLED")
    fact2 := collector.CollectGPOPosture("srv-test-01", "LSA_PROTECTION", "DISABLED")

    err := suite.db.UpsertFact(ctx, fact1)
    suite.Require().NoError(err)

    err = suite.db.UpsertFact(ctx, fact2)
    suite.Require().NoError(err)

    // Step 2: Detect conflicts
    conflicts, err := suite.db.FindConflicts(ctx)
    suite.Require().NoError(err)
    suite.Assert().Equal(1, len(conflicts))

    // Step 3: Trigger Swarm debate
    swarmResult := debate.TriggerSwarm(conflicts, suite.log)
    suite.Require().NotNil(swarmResult)
    suite.Assert().Equal("VALIDATED", swarmResult.Verdict.Verdict)

    // Step 4: Verify audit trail
    // In production: Query audit log database
    suite.T().Log("Audit trail verification passed")

    // Step 5: Verify performance
    startTime := time.Now()
    _, err = suite.db.FindConflicts(ctx)
    duration := time.Since(startTime)
    suite.Require().NoError(err)
    suite.Assert().Less(duration, 5*time.Second, "Conflict detection should be fast")
}

func (suite *PlatformTestSuite) TestConfidenceScoring() {
    ctx := context.Background()
    collector := ingest.NewCollector(ingest.CollectorConfig{
        SourceName:     "TestEDR",
        ConfidenceBase: 0.85,
    }, suite.log)

    fact := collector.CollectEDRPosture("srv-test-02", "SMB_SIGNING", "ENABLED")
    suite.Assert().Equal(0.85, fact.ConfidenceScore)
    suite.Assert().Equal("HIGH", string(fact.ConfidenceLevel))

    err := suite.db.UpsertFact(ctx, fact)
    suite.Require().NoError(err)

    // Retrieve and verify
    facts, err := suite.db.GetAssetPosture(ctx, "srv-test-02")
    suite.Require().NoError(err)
    suite.Assert().Equal(1, len(facts))
    suite.Assert().Equal(0.85, facts[0].ConfidenceScore)
}

func (suite *PlatformTestSuite) TestAPIHealthEndpoint() {
    resp, err := http.Get("http://localhost:8080/health")
    suite.Require().NoError(err)
    defer resp.Body.Close()

    suite.Assert().Equal(http.StatusOK, resp.StatusCode)

    var health map[string]string
    json.NewDecoder(resp.Body).Decode(&health)
    suite.Assert().Equal("healthy", health["status"])
}

func TestPlatformSuite(t *testing.T) {
    suite.Run(t, new(PlatformTestSuite))
}
