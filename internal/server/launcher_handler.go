package server

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/asyncteam/asyncteam/internal/config"
)

// RegisterLauncherRoutes adds launcher routes to the router.
func RegisterLauncherRoutes(r *mux.Router, svc *config.Service) {
	r.HandleFunc("/api/launchers", func(w http.ResponseWriter, req *http.Request) {
		launchers := svc.ListLaunchers()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"launchers": launchers})
	}).Methods("GET")
}
