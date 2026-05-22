package stream

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WriteSSE writes a Server-Sent Event to the response writer.
func WriteSSE(w http.ResponseWriter, event string, data []byte) error {
	_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(data))
	if err != nil {
		return err
	}
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	return nil
}

// ServeSSE handles an SSE connection for a session.
func ServeSSE(w http.ResponseWriter, r *http.Request, hub *Hub, sessionID int64, getHistory func() ([]map[string]interface{}, error)) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// Subscribe before sending history so we don't drop events
	ch := hub.Subscribe(sessionID)
	defer hub.Unsubscribe(sessionID, ch)

	// Send history if available
	if getHistory != nil {
		history, err := getHistory()
		if err == nil {
			for _, item := range history {
				data, _ := json.Marshal(item)
				_ = WriteSSE(w, "chunk", data)
			}
		}
	}

	// Flush any buffered events that arrived between subscription and history send
	drainStart := time.Now()
	for time.Since(drainStart) < 100*time.Millisecond {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			_ = WriteSSE(w, evt.Name, evt.Data)
		default:
			goto doneDraining
		}
	}
doneDraining:

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			_ = WriteSSE(w, evt.Name, evt.Data)
		case <-ticker.C:
			_ = WriteSSE(w, "ping", []byte(`{}`))
		case <-r.Context().Done():
			return
		}
	}
}
