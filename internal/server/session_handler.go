package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"github.com/asyncteam/asyncteam/internal/session"
	"github.com/asyncteam/asyncteam/internal/stream"
)

// RegisterSessionRoutes adds session routes to the router.
func RegisterSessionRoutes(r *mux.Router, svc *session.Service) {
	r.HandleFunc("/api/agents/{name}/start", startSession(svc)).Methods("POST")
	r.HandleFunc("/api/agents/{name}/stop", stopSession(svc)).Methods("POST")
	r.HandleFunc("/api/sessions/{id}", getSession(svc)).Methods("GET")
	r.HandleFunc("/api/sessions/{id}/chunks", getChunks(svc)).Methods("GET")
	r.HandleFunc("/api/sessions/{id}/stream", streamSession(svc)).Methods("GET")
}

func startSession(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := mux.Vars(r)["name"]
		s, err := svc.StartAgent(r.Context(), name)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			if strings.Contains(err.Error(), "already has an active") {
				JSONError(w, http.StatusConflict, "already_running", err.Error())
				return
			}
			if strings.Contains(err.Error(), "folder") || strings.Contains(err.Error(), "prompt") || strings.Contains(err.Error(), "PATH") {
				JSONError(w, http.StatusBadRequest, "bad_request", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"session_id": s.ID,
			"status":     s.Status,
			"started_at": s.StartedAt,
		})
	}
}

func stopSession(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := mux.Vars(r)["name"]
		s, err := svc.StopAgent(r.Context(), name)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			if strings.Contains(err.Error(), "no active") {
				JSONError(w, http.StatusConflict, "not_running", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"session_id": s.ID,
			"status":     s.Status,
			"ended_at":   s.EndedAt,
		})
	}
}

func getSession(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_id", "invalid session id")
			return
		}
		s, err := svc.GetSession(r.Context(), id)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s)
	}
}

func getChunks(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_id", "invalid session id")
			return
		}
		afterStr := r.URL.Query().Get("after")
		after := -1
		if afterStr != "" {
			after, _ = strconv.Atoi(afterStr)
		}
		chunks, err := svc.GetChunks(r.Context(), id, after)
		if err != nil {
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"chunks": chunks})
	}
}

func streamSession(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			JSONError(w, http.StatusBadRequest, "invalid_id", "invalid session id")
			return
		}

		// Verify session exists
		if _, err := svc.GetSession(r.Context(), id); err != nil {
			if strings.Contains(err.Error(), "not found") {
				JSONError(w, http.StatusNotFound, "not_found", err.Error())
				return
			}
			JSONError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}

		stream.ServeSSE(w, r, svc.Hub(), id, func(sw io.Writer) error {
			chunks, err := svc.GetChunks(r.Context(), id, -1)
			if err != nil {
				return err
			}
			flusher, _ := sw.(http.Flusher)
			for i, c := range chunks {
				data, _ := json.Marshal(map[string]interface{}{
					"sequence":   c.Sequence,
					"content":    c.Content,
					"created_at": c.CreatedAt.Format("2006-01-02T15:04:05Z"),
				})
				_ = stream.WriteSSERaw(sw, "chunk", data)
				if flusher != nil && (i+1)%100 == 0 {
					flusher.Flush()
				}
			}
			return nil
		})
	}
}

func streamSystemEvents(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stream.ServeSSE(w, r, svc.Hub(), stream.SystemID, nil)
	}
}
