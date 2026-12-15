package wa

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// LogEntry represents a single diagnostic log line captured in memory (never contains message content).
type LogEntry struct {
	TS    int64             `json:"ts"`
	Level string            `json:"level"`
	Msg   string            `json:"msg"`
	Attrs map[string]string `json:"attrs,omitempty"`
}

// LogBuffer stores the most recent diagnostic slog entries in a thread-safe ring buffer.
type LogBuffer struct {
	mu      sync.RWMutex
	cap     int
	entries []LogEntry
}

// NewLogBuffer creates a LogBuffer retaining up to cap entries.
func NewLogBuffer(cap int) *LogBuffer {
	if cap <= 0 {
		cap = 200
	}
	return &LogBuffer{
		cap:     cap,
		entries: make([]LogEntry, 0, cap),
	}
}

func (b *LogBuffer) append(entry LogEntry) {
	b.mu.Lock()
	if len(b.entries) >= b.cap {
		copy(b.entries, b.entries[1:])
		b.entries[len(b.entries)-1] = entry
	} else {
		b.entries = append(b.entries, entry)
	}
	b.mu.Unlock()
}

// Entries returns up to limit newest log entries (newest first).
func (b *LogBuffer) Entries(limit int) []LogEntry {
	if b == nil {
		return []LogEntry{}
	}
	if limit <= 0 {
		limit = 100
	}
	b.mu.RLock()
	defer b.mu.RUnlock()

	n := len(b.entries)
	if n == 0 {
		return []LogEntry{}
	}
	if limit > n {
		limit = n
	}
	out := make([]LogEntry, 0, limit)
	for i := n - 1; i >= n-limit; i-- {
		out = append(out, b.entries[i])
	}
	return out
}

// TeeHandler forwards slog records both to a primary slog.Handler and a LogBuffer.
type TeeHandler struct {
	primary slog.Handler
	buf     *LogBuffer
	attrs   []slog.Attr
	group   string
}

// NewTeeHandler creates a slog.Handler that writes to primary and records into buf.
func NewTeeHandler(primary slog.Handler, buf *LogBuffer) *TeeHandler {
	return &TeeHandler{
		primary: primary,
		buf:     buf,
	}
}

func (h *TeeHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if h.primary != nil {
		return h.primary.Enabled(ctx, level)
	}
	return true
}

func (h *TeeHandler) Handle(ctx context.Context, r slog.Record) error {
	if h.buf != nil {
		attrs := make(map[string]string)
		for _, a := range h.attrs {
			k := a.Key
			if h.group != "" {
				k = h.group + "." + k
			}
			attrs[k] = fmt.Sprint(a.Value.Any())
		}
		r.Attrs(func(a slog.Attr) bool {
			k := a.Key
			if h.group != "" {
				k = h.group + "." + k
			}
			attrs[k] = fmt.Sprint(a.Value.Any())
			return true
		})
		ts := r.Time
		if ts.IsZero() {
			ts = time.Now()
		}
		h.buf.append(LogEntry{
			TS:    ts.Unix(),
			Level: r.Level.String(),
			Msg:   r.Message,
			Attrs: attrs,
		})
	}
	if h.primary != nil {
		return h.primary.Handle(ctx, r)
	}
	return nil
}

func (h *TeeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	nextAttrs := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	nextAttrs = append(nextAttrs, h.attrs...)
	nextAttrs = append(nextAttrs, attrs...)
	var nextPrimary slog.Handler
	if h.primary != nil {
		nextPrimary = h.primary.WithAttrs(attrs)
	}
	return &TeeHandler{
		primary: nextPrimary,
		buf:     h.buf,
		attrs:   nextAttrs,
		group:   h.group,
	}
}

func (h *TeeHandler) WithGroup(name string) slog.Handler {
	nextGroup := name
	if h.group != "" && name != "" {
		nextGroup = h.group + "." + name
	}
	var nextPrimary slog.Handler
	if h.primary != nil {
		nextPrimary = h.primary.WithGroup(name)
	}
	return &TeeHandler{
		primary: nextPrimary,
		buf:     h.buf,
		attrs:   h.attrs,
		group:   nextGroup,
	}
}
