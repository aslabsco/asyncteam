package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"github.com/asyncteam/asyncteam/internal/session"
)

// RegisterInteractionRoutes adds interaction routes to the router.
func RegisterInteractionRoutes(r *mux.Router, svc *session.Service) {
	r.HandleFunc("/api/sessions/{id}/interactions", createInteraction(svc)).Methods("POST")
	r.HandleFunc("/api/sessions/{id}/interactions", listInteractions(svc)).Methods("GET")
}

func createInteraction(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		idStr := mux.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_id", "invalid session id")
			return
		}

		var req struct {
			Type    string `json:"type"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}

		req.Type = strings.TrimSpace(req.Type)
		if req.Type != "approve" && req.Type != "reject" && req.Type != "comment" {
			JSONError(w, http.StatusBadRequest, "invalid_type", "type must be approve, reject, or comment")
			return
		}
		if req.Type == "comment" && strings.TrimSpace(req.Content) == "" {
			JSONError(w, http.StatusBadRequest, "missing_content", "comment requires content")
			return
		}

		interaction, err := svc.SendInteraction(r.Context(), id, req.Type, req.Content)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			if strings.Contains(err.Error(), "not running") || strings.Contains(err.Error(), "no active process") {
				JSONError(w, http.StatusConflict, "not_running", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(interaction)
	}
}

func listInteractions(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_id", "invalid session id")
			return
		}

		interactions, err := svc.ListInteractions(r.Context(), id)
		if err != nil {
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"interactions": interactions})
	}
}
