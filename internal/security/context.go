package security

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "github.com/sirupsen/logrus"
)

type SecurityConfig struct {
    JWTSecret      string
    SessionTimeout time.Duration
    AuditEnabled   bool
    MFARequired    bool
}

type Context struct {
    Config     SecurityConfig
    AuditLog   *AuditLogger
}

type Claims struct {
    UserID       string   `json:"user_id"`
    Organization string   `json:"organization"`
    Roles        []string `json:"roles"`
    jwt.RegisteredClaims
}

func NewContext(cfg SecurityConfig) (*Context, error) {
    // Generate secret if not provided
    if cfg.JWTSecret == "" {
        secret, err := generateSecureSecret(32)
        if err != nil {
            return nil, fmt.Errorf("failed to generate JWT secret: %w", err)
        }
        cfg.JWTSecret = secret
    }

    auditLog := NewAuditLogger(cfg.AuditEnabled)

    return &Context{
        Config:   cfg,
        AuditLog: auditLog,
    }, nil
}

func (c *Context) GenerateToken(userID, org string, roles []string) (string, error) {
    claims := Claims{
        UserID:       userID,
        Organization: org,
        Roles:        roles,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(c.Config.SessionTimeout)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "cyvra-umpire",
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(c.Config.JWTSecret))
}

func (c *Context) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(c.Config.JWTSecret), nil
    })

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token claims")
    }

    return claims, nil
}

func (c *Context) RequireRole(claims *Claims, requiredRole string) bool {
    for _, role := range claims.Roles {
        if role == requiredRole {
            return true
        }
    }
    return false
}

func generateSecureSecret(length int) (string, error) {
    bytes := make([]byte, length)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return hex.EncodeToString(bytes), nil
}

// AuditLogger for compliance
type AuditLogger struct {
    enabled bool
    log     *logrus.Logger
}

func NewAuditLogger(enabled bool) *AuditLogger {
    log := logrus.New()
    log.SetFormatter(&logrus.JSONFormatter{})
    // In production: write to separate audit log file/SIEM
    log.SetOutput(logrus.StandardLogger().Out)
    
    return &AuditLogger{
        enabled: enabled,
        log:     log,
    }
}

func (a *AuditLogger) Log(action, userID, resource, result string) {
    if !a.enabled {
        return
    }
    a.log.WithFields(logrus.Fields{
        "action":   action,
        "user_id":  userID,
        "resource": resource,
        "result":   result,
        "timestamp": time.Now().UTC().Format(time.RFC3339),
    }).Info("Audit event")
}
