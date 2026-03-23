package debate

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "os/exec"
    "time"
    "github.com/sirupsen/logrus"
    "github.com/cyvra/platform/pkg/models"
)

type SwarmConfig struct {
    PythonPath     string
    ScriptPath     string
    Timeout        time.Duration
    MaxRetries     int
    OllamaBaseURL  string
}

type SwarmResult struct {
    RedAnalysis   json.RawMessage `json:"red_analysis"`
    BlueAnalysis  json.RawMessage `json:"blue_analysis"`
    Verdict       Verdict         `json:"verdict"`
    Timestamp     int64           `json:"timestamp"`
    ExecutionTime time.Duration   `json:"execution_time"`
}

type Verdict struct {
    Verdict         string  `json:"verdict"`
    ApprovedAction  string  `json:"approved_action"`
    ConfidenceLevel string  `json:"confidence_level"`
    Reasoning       string  `json:"reasoning"`
}

func TriggerSwarm(conflicts []models.Conflict, log *logrus.Logger) *SwarmResult {
    cfg := SwarmConfig{
        PythonPath:     "python3",
        ScriptPath:     "cmd/swarm/main.py",
        Timeout:        5 * time.Minute,
        MaxRetries:     2,
        OllamaBaseURL:  "http://localhost:11434",
    }

    return executeSwarm(cfg, conflicts, log)
}

func executeSwarm(cfg SwarmConfig, conflicts []models.Conflict, log *logrus.Logger) *SwarmResult {
    startTime := time.Now()
    
    // Serialize conflicts for Python
    conflictData, err := json.Marshal(conflicts)
    if err != nil {
        log.WithError(err).Error("Failed to marshal conflicts")
        return nil
    }

    // Execute Python script with timeout
    ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
    defer cancel()

    cmd := exec.CommandContext(ctx, cfg.PythonPath, cfg.ScriptPath, string(conflictData))
    cmd.Env = append(cmd.Environ(), 
        "OLLAMA_BASE_URL="+cfg.OllamaBaseURL,
        "LLM_MODEL=llama3",
    )

    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr

    log.WithField("conflict_count", len(conflicts)).Info("Executing Swarm debate")
    
    err = cmd.Run()
    executionTime := time.Since(startTime)

    if err != nil {
        log.WithFields(logrus.Fields{
            "error": err,
            "stderr": stderr.String(),
            "duration": executionTime,
        }).Error("Swarm execution failed")
        
        // Retry logic
        // In production: implement exponential backoff
        return nil
    }

    // Parse result
    var result SwarmResult
    if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
        log.WithError(err).Error("Failed to parse Swarm output")
        return nil
    }

    result.ExecutionTime = executionTime

    log.WithFields(logrus.Fields{
        "verdict": result.Verdict.Verdict,
        "confidence": result.Verdict.ConfidenceLevel,
        "duration": executionTime,
    }).Info("Swarm debate completed")

    return &result
}

// ValidateVerdict ensures the AI output meets security constraints
func ValidateVerdict(verdict *Verdict, allowedTemplates []string) error {
    if verdict.Verdict == "VALIDATED" {
        // Check if approved action exists in signed template manifest
        found := false
        for _, t := range allowedTemplates {
            if t == verdict.ApprovedAction {
                found = true
                break
            }
        }
        if !found {
            return fmt.Errorf("approved action %s not in signed template manifest", verdict.ApprovedAction)
        }
    }
    return nil
}
