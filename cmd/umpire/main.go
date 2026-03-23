package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"
    "github.com/sirupsen/logrus"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/ingest"
    "github.com/cyvra/platform/internal/debate"
    "github.com/cyvra/platform/internal/security"
    "github.com/cyvra/platform/pkg/config"
)

func main() {
    // Initialize structured logging
    log := logrus.New()
    log.SetFormatter(&logrus.JSONFormatter{
        TimestampFormat: time.RFC3339,
    })
    log.SetOutput(os.Stdout)
    log.SetLevel(logrus.InfoLevel)

    log.WithField("version", config.Version).Info("Cyvra Umpire starting...")

    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.WithError(err).Fatal("Failed to load configuration")
    }

    // Initialize security context
    secCtx, err := security.NewContext(cfg.Security)
    if err != nil {
        log.WithError(err).Fatal("Failed to initialize security context")
    }
    log.Info("Security context initialized")

    // Initialize Graph Database
    graphCfg := graph.Config{
        URI:      cfg.Neo4j.URI,
        Username: cfg.Neo4j.Username,
        Password: cfg.Neo4j.Password,
        Database: cfg.Neo4j.Database,
        MaxPool:  10,
        Timeout:  30 * time.Second,
    }
    
    db, err := graph.NewNeo4jDriver(graphCfg, log)
    if err != nil {
        log.WithError(err).Fatal("Failed to connect to Neo4j")
    }
    defer db.Close()
    log.Info("Graph database connected")

    // Initialize Collectors
    edrCollector := ingest.NewCollector(ingest.CollectorConfig{
        SourceName:     "CrowdStrike",
        PollInterval:   15 * time.Minute,
        ConfidenceBase: 0.85,
        Timeout:        30 * time.Second,
    }, log)

    gpoCollector := ingest.NewCollector(ingest.CollectorConfig{
        SourceName:     "ActiveDirectory",
        PollInterval:   30 * time.Minute,
        ConfidenceBase: 0.60,
        Timeout:        30 * time.Second,
    }, log)

    // Context for graceful shutdown
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Handle OS signals
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    // Start ingestion loop
    go func() {
        ticker := time.NewTicker(cfg.Ingestion.Interval)
        defer ticker.Stop()

        for {
            select {
            case <-ctx.Done():
                log.Info("Ingestion loop stopped")
                return
            case <-ticker.C:
                log.Info("Starting ingestion cycle...")
                runIngestionCycle(ctx, db, edrCollector, gpoCollector, log)
            }
        }
    }()

    log.Info("Cyvra Umpire is running. Press Ctrl+C to stop.")

    // Wait for shutdown signal
    <-sigChan
    log.Info("Shutdown signal received")
    cancel()

    // Graceful shutdown
    log.Info("Cyvra Umpire stopped")
}

func runIngestionCycle(ctx context.Context, db *graph.Driver, edr, gpo *ingest.Collector, log *logrus.Logger) {
    // Simulate asset discovery (in production: query AD/CMDB)
    assets := []string{"srv-sql-01", "srv-web-01", "wkstn-fin-09"}
    
    var allFacts []ingest.CollectionResult

    // Collect from all pillars
    for _, assetID := range assets {
        // Pillar 1: GPO Intent
        gpoFact := gpo.CollectGPOPosture(assetID, "LSA_PROTECTION", "ENABLED")
        
        // Pillar 2: EDR Reported
        edrFact := edr.CollectEDRPosture(assetID, "LSA_PROTECTION", "DISABLED")
        
        // Pillar 3: Network Handshake (simulated)
        netFact := edr.CollectNetworkHandshake(assetID, "SMB_SIGNING", "SMB", true)

        // Store in graph
        for _, fact := range []interface{}{gpoFact, edrFact, netFact} {
            // Type assertion and store
            // In production: proper type handling
        }
    }

    // Detect conflicts
    conflicts, err := db.FindConflicts(ctx)
    if err != nil {
        log.WithError(err).Error("Conflict detection failed")
        return
    }

    if len(conflicts) > 0 {
        log.WithField("count", len(conflicts)).Warn("Ghost policies detected")
        
        // Trigger AI Swarm for analysis
        debate.TriggerSwarm(conflicts, log)
    } else {
        log.Info("No conflicts detected - posture consistent")
    }

    log.WithField("duration", time.Since(time.Now())).Info("Ingestion cycle completed")
}
