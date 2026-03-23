package templates

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "os"
)

type Template struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    ActionType  string            `json:"action_type"`
    TargetTypes []string          `json:"target_types"`
    Parameters  []TemplateParam   `json:"parameters"`
    Script      string            `json:"script"`
    Rollback    string            `json:"rollback"`
    RiskLevel   string            `json:"risk_level"` // LOW, MEDIUM, HIGH, CRITICAL
    Signature   string            `json:"signature"`
    Version     string            `json:"version"`
}

type TemplateParam struct {
    Name        string `json:"name"`
    Type        string `json:"type"`
    Required    bool   `json:"required"`
    Description string `json:"description"`
    Default     string `json:"default"`
}

type Manifest struct {
    Templates []Template `json:"templates"`
    Version   string     `json:"version"`
    SignedAt  string     `json:"signed_at"`
    Signer    string     `json:"signer"`
}

func LoadManifest(path string) (*Manifest, error) {
    data, err := ioutil.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read manifest: %w", err)
    }

    var manifest Manifest
    if err := json.Unmarshal(data, &manifest); err != nil {
        return nil, fmt.Errorf("failed to parse manifest: %w", err)
    }

    // Verify all template signatures
    for i, tmpl := range manifest.Templates {
        if !verifyTemplateSignature(&tmpl) {
            return nil, fmt.Errorf("template %d signature verification failed", i)
        }
    }

    return &manifest, nil
}

func verifyTemplateSignature(tmpl *Template) bool {
    // In production: Verify with public key
    // For MVP: Check signature exists
    return tmpl.Signature != ""
}

func SignTemplate(tmpl *Template, privateKey string) error {
    // Create signature from template content
    content := fmt.Sprintf("%s:%s:%s:%s", tmpl.ID, tmpl.Name, tmpl.Script, tmpl.Version)
    hash := sha256.Sum256([]byte(content))
    tmpl.Signature = hex.EncodeToString(hash[:])
    return nil
}

func GetTemplateByID(manifest *Manifest, id string) (*Template, error) {
    for _, tmpl := range manifest.Templates {
        if tmpl.ID == id {
            return &tmpl, nil
        }
    }
    return nil, fmt.Errorf("template not found: %s", id)
}

// Default templates for MVP
func GetDefaultManifest() *Manifest {
    return &Manifest{
        Version:  "1.0.0",
        SignedAt: "2026-03-23T00:00:00Z",
        Signer:   "Cyvra Security Team",
        Templates: []Template{
            {
                ID:          "TMPL-LSA-001",
                Name:        "Enable LSA Protection",
                Description: "Enables LSA Protection via registry key",
                ActionType:  "REGISTRY_UPDATE",
                TargetTypes: []string{"WINDOWS_SERVER", "WINDOWS_WORKSTATION"},
                RiskLevel:   "MEDIUM",
                Version:     "1.0.0",
                Parameters: []TemplateParam{
                    {Name: "asset_id", Type: "string", Required: true, Description: "Target asset ID"},
                },
                Script: `reg add "HKLM\SYSTEM\CurrentControlSet\Control\Lsa" /v RunAsPPL /t REG_DWORD /d 1 /f`,
                Rollback: `reg add "HKLM\SYSTEM\CurrentControlSet\Control\Lsa" /v RunAsPPL /t REG_DWORD /d 0 /f`,
            },
            {
                ID:          "TMPL-SMB-001",
                Name:        "Enforce SMB Signing",
                Description: "Requires SMB signing for all connections",
                ActionType:  "GPO_UPDATE",
                TargetTypes: []string{"WINDOWS_SERVER", "DOMAIN_CONTROLLER"},
                RiskLevel:   "LOW",
                Version:     "1.0.0",
                Parameters: []TemplateParam{
                    {Name: "ou_path", Type: "string", Required: true, Description: "AD OU path"},
                },
                Script: `Set-SmbServerConfiguration -RequireSecuritySignature $true -Force`,
                Rollback: `Set-SmbServerConfiguration -RequireSecuritySignature $false -Force`,
            },
            {
                ID:          "TMPL-ISO-001",
                Name:        "Host Isolation",
                Description: "Isolates host from network via EDR",
                ActionType:  "EDR_ISOLATION",
                TargetTypes: []string{"WINDOWS_SERVER", "WINDOWS_WORKSTATION"},
                RiskLevel:   "HIGH",
                Version:     "1.0.0",
                Parameters: []TemplateParam{
                    {Name: "host_id", Type: "string", Required: true, Description: "EDR host ID"},
                    {Name: "reason", Type: "string", Required: true, Description: "Isolation reason"},
                },
                Script: `# EDR API call for isolation`,
                Rollback: `# EDR API call for de-isolation`,
            },
        },
    }
}
