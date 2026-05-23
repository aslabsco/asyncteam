package stream

import (
	"log/slog"
	"sync"
)

// Hub manages SSE subscribers per session.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[int64]map[chan Event]struct{}
}

const SystemID int64 = 0

// Event represents a message sent to subscribers.
type Event struct {
	Name string
	Data []byte
}

// NewHub creates a new SSE hub.
func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[int64]map[chan Event]struct{}),
	}
}

// Subscribe registers a new subscriber for a session.
func (h *Hub) Subscribe(sessionID int64) chan Event {
	ch := make(chan Event, 256)
	h.mu.Lock()
	if h.subscribers[sessionID] == nil {
		h.subscribers[sessionID] = make(map[chan Event]struct{})
	}
	h.subscribers[sessionID][ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// Unsubscribe removes a subscriber.
func (h *Hub) Unsubscribe(sessionID int64, ch chan Event) {
	h.mu.Lock()
	if subs, ok := h.subscribers[sessionID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(h.subscribers, sessionID)
		}
	}
	h.mu.Unlock()
	close(ch)
}

// Broadcast sends an event to all subscribers of a session.
func (h *Hub) Broadcast(sessionID int64, evt Event) {
	h.BroadcastMany(sessionID, []Event{evt})
}

// BroadcastMany sends multiple events to all subscribers of a session.
func (h *Hub) BroadcastMany(sessionID int64, evts []Event) {
	if len(evts) == 0 {
		return
	}
	h.mu.RLock()
	subs := make([]chan Event, 0, len(h.subscribers[sessionID]))
	for ch := range h.subscribers[sessionID] {
		subs = append(subs, ch)
	}
	h.mu.RUnlock()

	for _, ch := range subs {
		for _, evt := range evts {
			select {
			case ch <- evt:
			default:
				// Drop for slow clients
				slog.Warn("dropping event for slow client", "session", sessionID)
			}
		}
	}
}
