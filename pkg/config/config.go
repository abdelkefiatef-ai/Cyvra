package config

import (
    "fmt"
    "os"
    "time"
    "github.com/spf13/viper"
)

const Version = "1.0.0-mvp"

type Config struct {
    Version    string
    Neo4j      Neo4jConfig
    Ingestion  IngestionConfig
    Security   SecurityConfig
    Swarm      SwarmConfig
    API        APIConfig
}

type Neo4jConfig struct {
    URI      string `mapstructure:"neo4j_uri"`
    Username string `mapstructure:"neo4j_username"`
    Password string `mapstructure:"neo4j_password"`
    Database string `mapstructure:"neo4j_database"`
}

type IngestionConfig struct {
    Interval time.Duration `mapstructure:"interval"`
    Timeout  time.Duration `mapstructure:"timeout"`
}

type SecurityConfig struct {
    JWTSecret      string        `mapstructure:"jwt_secret"`
    SessionTimeout time.Duration `mapstructure:"session_timeout"`
    AuditEnabled   bool          `mapstructure:"audit_enabled"`
    MFARequired    bool          `mapstructure:"mfa_required"`
}

type SwarmConfig struct {
    Enabled       bool          `mapstructure:"enabled"`
    ModelName     string        `mapstructure:"model_name"`
    OllamaBaseURL string        `mapstructure:"ollama_base_url"`
    Timeout       time.Duration `mapstructure:"timeout"`
}

type APIConfig struct {
    Port         int    `mapstructure:"port"`
    Host         string `mapstructure:"host"`
    CORSOrigins  []string `mapstructure:"cors_origins"`
}

func Load() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("/etc/cyvra/")
    viper.AddConfigPath("$HOME/.cyvra")
    viper.AddConfigPath(".")

    // Set defaults
    setDefaults()

    // Read environment variables
    viper.AutomaticEnv()

    // Read config file
    if err := viper.ReadInConfig(); err != nil {
        // Config file not found is OK - use env vars
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, err
        }
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    cfg.Version = Version
    return &cfg, nil
}

func setDefaults() {
    viper.SetDefault("neo4j_uri", "neo4j://localhost:7687")
    viper.SetDefault("neo4j_username", "neo4j")
    viper.SetDefault("neo4j_database", "neo4j")
    viper.SetDefault("ingestion_interval", 15*time.Minute)
    viper.SetDefault("ingestion_timeout", 30*time.Second)
    viper.SetDefault("session_timeout", 8*time.Hour)
    viper.SetDefault("audit_enabled", true)
    viper.SetDefault("swarm_enabled", true)
    viper.SetDefault("swarm_model_name", "llama3")
    viper.SetDefault("ollama_base_url", "http://localhost:11434")
    viper.SetDefault("api_port", 8080)
    viper.SetDefault("api_host", "0.0.0.0")
}
