package server

import (
	"embed"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/config"
	"github.com/asyncteam/asyncteam/internal/session"
)

//go:embed all:static
var staticFS embed.FS

// Router creates and returns the application HTTP router with all routes wired.
func Router(agentSvc *agent.Service, launcherSvc *config.Service, sessionSvc *session.Service) *mux.Router {
	r := mux.NewRouter()
	r.Use(LoggingMiddleware)

	// Health check
	r.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}).Methods("GET")

	// Launcher routes
	if launcherSvc != nil {
		RegisterLauncherRoutes(r, launcherSvc)
	}

	// Agent routes
	if agentSvc != nil {
		RegisterAgentRoutes(r, agentSvc, sessionSvc)
	}

	// Session and interaction routes
	if sessionSvc != nil {
		RegisterSessionRoutes(r, sessionSvc)
		RegisterInteractionRoutes(r, sessionSvc)
	}

	// Static web UI
	r.PathPrefix("/").Handler(http.FileServer(http.FS(staticFS)))

	return r
}
