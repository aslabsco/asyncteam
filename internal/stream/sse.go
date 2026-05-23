package stream

import (
	"io"
	"net/http"
	"time"
)

// WriteSSERaw writes a Server-Sent Event to the writer without flushing.
func WriteSSERaw(w io.Writer, event string, data []byte) error {
	buf := make([]byte, 0, len("event: ")+len(event)+len("\ndata: ")+len(data)+4)
	buf = append(buf, "event: "...)
	buf = append(buf, event...)
	buf = append(buf, "\ndata: "...)
	buf = append(buf, data...)
	buf = append(buf, "\n\n"...)
	_, err := w.Write(buf)
	return err
}

// WriteSSE writes a Server-Sent Event to the response writer and flushes.
func WriteSSE(w http.ResponseWriter, event string, data []byte) error {
	if err := WriteSSERaw(w, event, data); err != nil {
		return err
	}
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	return nil
}

// ServeSSE handles an SSE connection for a session.
func ServeSSE(w http.ResponseWriter, r *http.Request, hub *Hub, sessionID int64, writeHistory func(w io.Writer) error) {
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
	if writeHistory != nil {
		if err := writeHistory(w); err == nil {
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
			_ = WriteSSERaw(w, evt.Name, evt.Data)

			// Try to batch more events from the channel
		batchLoop:
			for i := 0; i < 100; i++ { // Limit batch size to avoid blocking for too long
				select {
				case nextEvt, ok := <-ch:
					if !ok {
						break batchLoop
					}
					_ = WriteSSERaw(w, nextEvt.Name, nextEvt.Data)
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
