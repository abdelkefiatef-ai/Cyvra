package api

import (
    "context"
    "encoding/json"
    "net/http"
    "time"
    "fmt"
    "github.com/gorilla/mux"
    "github.com/rs/cors"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "github.com/cyvra/platform/internal/graph"
    "github.com/cyvra/platform/internal/security"
    "github.com/sirupsen/logrus"
)

type Server struct {
    router     *mux.Router
    db         *graph.Driver
    secCtx     *security.Context
    log        *logrus.Logger
    config     ServerConfig
}

type ServerConfig struct {
    Port        int
    Host        string
    CORSOrigins []string
    RateLimit   int
}

func NewServer(db *graph.Driver, secCtx *security.Context, log *logrus.Logger, cfg ServerConfig) *Server {
    s := &Server{
        router: mux.NewRouter(),
        db:     db,
        secCtx: secCtx,
        log:    log,
        config: cfg,
    }
    s.setupRoutes()
    return s
}

func (s *Server) setupRoutes() {
    // Health check (no auth)
    s.router.HandleFunc("/health", s.healthHandler).Methods("GET")
    
    // Metrics (no auth)
    s.router.Handle("/metrics", promhttp.Handler()).Methods("GET")

    // API v1 (auth required)
    api := s.router.PathPrefix("/api/v1").Subrouter()
    api.Use(s.authMiddleware)
    api.Use(s.loggingMiddleware)
    
    api.HandleFunc("/facts", s.getFactsHandler).Methods("GET")
    api.HandleFunc("/facts/{asset_id}", s.getAssetFactsHandler).Methods("GET")
    api.HandleFunc("/conflicts", s.getConflictsHandler).Methods("GET")
    api.HandleFunc("/remediation", s.proposeRemediationHandler).Methods("POST")
    api.HandleFunc("/remediation/{id}/approve", s.approveRemediationHandler).Methods("POST")
}

func (s *Server) Start() error {
    // CORS
    c := cors.New(cors.Options{
        AllowedOrigins: s.config.CORSOrigins,
        AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
        AllowedHeaders: []string{"Authorization", "Content-Type"},
    })

    handler := c.Handler(s.router)

    addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
    s.log.WithField("address", addr).Info("API server starting")

    server := &http.Server{
        Addr:         addr,
        Handler:      handler,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    return server.ListenAndServe()
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Missing authorization header", http.StatusUnauthorized)
            return
        }

        // Extract token (Bearer scheme)
        tokenString := authHeader[7:] // Remove "Bearer "
        
        claims, err := s.secCtx.ValidateToken(tokenString)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Add claims to context
        ctx := context.WithValue(r.Context(), "claims", claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        s.log.WithFields(logrus.Fields{
            "method":   r.Method,
            "path":     r.URL.Path,
            "duration": time.Since(start),
        }).Info("Request completed")
    })
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{
        "status": "healthy",
        "version": "1.0.0-mvp",
    })
}

func (s *Server) getFactsHandler(w http.ResponseWriter, r *http.Request) {
    // Implementation: retrieve all facts from graph
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Not implemented in MVP"})
}

func (s *Server) getConflictsHandler(w http.ResponseWriter, r *http.Request) {
    // Implementation: retrieve conflicts from graph
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Not implemented in MVP"})
}

func (s *Server) proposeRemediationHandler(w http.ResponseWriter, r *http.Request) {
    // Implementation: trigger Swarm debate
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Not implemented in MVP"})
}

func (s *Server) approveRemediationHandler(w http.ResponseWriter, r *http.Request) {
    // Implementation: approve and execute remediation
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Not implemented in MVP"})
}

func (s *Server) getAssetFactsHandler(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    assetID := vars["asset_id"]
    // Implementation: retrieve facts for specific asset
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "asset_id": assetID,
        "message":  "Not implemented in MVP",
    })
}
