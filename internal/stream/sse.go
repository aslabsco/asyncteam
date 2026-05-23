package stream

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// writeSSERaw writes a Server-Sent Event to the writer without flushing.
func writeSSERaw(w io.Writer, event string, data []byte) error {
	_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(data))
	return err
}

// WriteSSE writes a Server-Sent Event to the response writer.
func WriteSSE(w http.ResponseWriter, event string, data []byte) error {
	if err := writeSSERaw(w, event, data); err != nil {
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

	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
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
				_ = writeSSERaw(w, "chunk", data)
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			_ = writeSSERaw(w, evt.Name, evt.Data)

			// Try to batch more events from the channel
		batchLoop:
			for i := 0; i < 100; i++ { // Limit batch size to avoid blocking for too long
				select {
				case nextEvt, ok := <-ch:
					if !ok {
						break batchLoop
					}
					_ = writeSSERaw(w, nextEvt.Name, nextEvt.Data)
				default:
					break batchLoop
				}
			}

			if flusher != nil {
				flusher.Flush()
			}
		case <-ticker.C:
			_ = WriteSSE(w, "ping", []byte(`{}`))
		case <-r.Context().Done():
			return
		}
	}
}
