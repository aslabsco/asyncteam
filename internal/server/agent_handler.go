package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gorilla/mux"

	"github.com/asyncteam/asyncteam/internal/agent"
	"github.com/asyncteam/asyncteam/internal/session"
)

// RegisterAgentRoutes adds agent CRUD routes to the router.
func RegisterAgentRoutes(r *mux.Router, svc *agent.Service, sessionSvc *session.Service) {
	r.HandleFunc("/api/agents", listAgents(svc)).Methods("GET")
	r.HandleFunc("/api/agents", createAgent(svc)).Methods("POST")
	r.HandleFunc("/api/agents/{name}", getAgent(svc)).Methods("GET")
	r.HandleFunc("/api/agents/{name}", updateAgent(svc)).Methods("PUT")
	r.HandleFunc("/api/agents/{name}", deleteAgent(svc)).Methods("DELETE")
	r.HandleFunc("/api/agents/{name}/session", getAgentSession(svc, sessionSvc)).Methods("GET")
}

func listAgents(svc *agent.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		agents, err := svc.List(r.Context())
		if err != nil {
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"agents": agents})
	}
}

func createAgent(svc *agent.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var req struct {
			Name     string `json:"name"`
			Folder   string `json:"folder"`
			Prompt   string `json:"prompt"`
			Launcher string `json:"launcher"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}

		a := &agent.Agent{
			Name:     strings.TrimSpace(req.Name),
			Folder:   strings.TrimSpace(req.Folder),
			Prompt:   strings.TrimSpace(req.Prompt),
			Launcher: strings.TrimSpace(req.Launcher),
		}

		created, err := svc.Create(r.Context(), a)
		if err != nil {
			if strings.Contains(err.Error(), "validation") {
				JSONError(w, http.StatusBadRequest, "validation_error", err.Error())
				return
			}
			// Assume unique constraint violation or other DB error
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			JSONError(w, http.StatusConflict, "conflict", err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(created)
	}
}

func getAgent(svc *agent.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := mux.Vars(r)["name"]
		a, err := svc.GetByName(r.Context(), name)
		if err != nil {
			if errors.Is(err, errors.New("agent not found")) || strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a)
	}
}

func updateAgent(svc *agent.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		name := mux.Vars(r)["name"]
		var req struct {
			Folder   string `json:"folder"`
			Prompt   string `json:"prompt"`
			Launcher string `json:"launcher"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}

		updates := &agent.Agent{
			Folder:   req.Folder,
			Prompt:   req.Prompt,
			Launcher: req.Launcher,
		}

		updated, err := svc.Update(r.Context(), name, updates)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			if strings.Contains(err.Error(), "validation") {
				JSONError(w, http.StatusBadRequest, "validation_error", err.Error())
				return
			}
			JSONError(w, http.StatusConflict, "conflict", err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updated)
	}
}

func deleteAgent(svc *agent.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := mux.Vars(r)["name"]
		if err := svc.Delete(r.Context(), name); err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			if strings.Contains(err.Error(), "active") {
				JSONError(w, http.StatusConflict, "active_session", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func getAgentSession(agentSvc *agent.Service, sessionSvc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := mux.Vars(r)["name"]
		a, err := agentSvc.GetByName(r.Context(), name)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		session, err := sessionSvc.GetActiveSessionForAgent(r.Context(), a.ID)
		if err != nil {
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		if session == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(session)
	}
}
