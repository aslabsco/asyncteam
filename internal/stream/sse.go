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

	// Subscribe FIRST to avoid losing events between history and live stream
	ch := hub.Subscribe(sessionID)
	defer hub.Unsubscribe(sessionID, ch)

	// Buffer events that arrive during history send
	pending := make([]Event, 0, 16)
	drainPending := func() {
		for _, evt := range pending {
			_ = WriteSSE(w, evt.Name, evt.Data)
		}
		pending = pending[:0]
	}

	// Drain any events that arrived immediately after subscription
	go func() {
		time.Sleep(50 * time.Millisecond)
		for {
			select {
			case evt, ok := <-ch:
				if !ok {
					return
				}
				pending = append(pending, evt)
			default:
				return
			}
		}
	}()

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

	// Now drain any events that arrived during history send
	time.Sleep(50 * time.Millisecond)
	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			pending = append(pending, evt)
		default:
			goto doneDraining
		}
	}
doneDraining:
	drainPending()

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
