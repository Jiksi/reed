package wa

import (
	"sync"
	"time"
)

// ServerEvent is broadcast to connected Web UI SSE clients.
type ServerEvent struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
	TS      int64  `json:"ts"`
}

// EventHub fans out live WhatsApp, sync, and audit events to SSE subscribers.
type EventHub struct {
	mu     sync.RWMutex
	nextID uint64
	subs   map[uint64]chan ServerEvent
}

// NewEventHub creates an EventHub.
func NewEventHub() *EventHub {
	return &EventHub{
		subs: make(map[uint64]chan ServerEvent),
	}
}

// Subscribe registers a listener channel and returns a cleanup function.
func (h *EventHub) Subscribe() (<-chan ServerEvent, func()) {
	ch := make(chan ServerEvent, 64)
	h.mu.Lock()
	h.nextID++
	id := h.nextID
	h.subs[id] = ch
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		if existing, ok := h.subs[id]; ok {
			delete(h.subs, id)
			close(existing)
		}
		h.mu.Unlock()
	}
}

// Publish broadcasts an event to all subscribers without blocking.
func (h *EventHub) Publish(eventType string, payload any) {
	if h == nil {
		return
	}
	evt := ServerEvent{
		Type:    eventType,
		Payload: payload,
		TS:      time.Now().Unix(),
	}
	h.mu.RLock()
	for _, ch := range h.subs {
		select {
		case ch <- evt:
		default:
			// Drop for slow consumers so ingestion never blocks.
		}
	}
	h.mu.RUnlock()
}
