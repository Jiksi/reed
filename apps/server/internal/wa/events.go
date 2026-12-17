package wa

import (
	"sync"
	"time"
)

type ServerEvent struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
	TS      int64  `json:"ts"`
}

type EventHub struct {
	mu     sync.RWMutex
	nextID uint64
	subs   map[uint64]chan ServerEvent
}

func NewEventHub() *EventHub {
	return &EventHub{
		subs: make(map[uint64]chan ServerEvent),
	}
}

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

		}
	}
	h.mu.RUnlock()
}
