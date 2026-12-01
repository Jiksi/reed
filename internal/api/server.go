package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type scopeContextKey struct{}

// WithScope attaches a store.Scope to the request context.
func WithScope(ctx context.Context, s store.Scope) context.Context {
	return context.WithValue(ctx, scopeContextKey{}, s)
}

// ScopeFromContext extracts store.Scope from the request context (defaults to unrestricted).
func ScopeFromContext(ctx context.Context) store.Scope {
	if s, ok := ctx.Value(scopeContextKey{}).(store.Scope); ok {
		return s
	}
	return store.Scope{}
}

// WAStatusProvider reports whether the WhatsApp client is currently connected.
type WAStatusProvider interface {
	IsConnected() bool
}

// ServerConfig configures the read-only HTTP API server.
type ServerConfig struct {
	Listen         string
	Store          *store.Store
	Redactor       *privacy.Redactor
	WAStatus       WAStatusProvider
	Logger         *slog.Logger
	RateLimitPerMn int
	AuthMiddleware func(http.Handler) http.Handler
	PauseChecker   func() bool
	AuditEnabled   bool
}

type auditCountKey struct{}

func withAuditCounter(ctx context.Context, n *int) context.Context {
	return context.WithValue(ctx, auditCountKey{}, n)
}

func setAuditCount(ctx context.Context, n int) {
	if ptr, ok := ctx.Value(auditCountKey{}).(*int); ok && ptr != nil {
		*ptr = n
	}
}

// Server wraps the chi router and HTTP server.
type Server struct {
	cfg     ServerConfig
	router  chi.Router
	limiter *rateLimiter
}

// ValidateListenAddr ensures the server only binds to loopback addresses (NFR-2).
func ValidateListenAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", addr, err)
	}
	if port == "" {
		return fmt.Errorf("listen address %q missing port", addr)
	}
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("refusing non-loopback listen address %q: only 127.0.0.1/::1/localhost allowed", addr)
	}
	return nil
}

// NewServer constructs a Server with GET-only guard, rate limiting, and routes.
func NewServer(cfg ServerConfig) (*Server, error) {
	if err := ValidateListenAddr(cfg.Listen); err != nil {
		return nil, err
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.RateLimitPerMn <= 0 {
		cfg.RateLimitPerMn = 60
	}

	s := &Server{
		cfg:     cfg,
		limiter: newRateLimiter(cfg.RateLimitPerMn, time.Minute),
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(s.methodGuard)
	r.Use(s.safeLogger)
	r.Use(s.rateLimitMiddleware)

	r.Get("/health", s.handleHealth)

	r.Group(func(pr chi.Router) {
		if cfg.AuthMiddleware != nil {
			pr.Use(cfg.AuthMiddleware)
		}
		if cfg.AuditEnabled && cfg.Store != nil {
			pr.Use(s.auditMiddleware)
		}
		pr.Use(s.pauseGuard)
		pr.Get("/chats", s.handleListChats)
		pr.Get("/chats/{chat}/messages", s.handleGetMessages)
		pr.Get("/search", s.handleSearch)
		pr.Get("/messages/{id}/context", s.handleGetContext)
	})

	// Ensure non-GET on unknown or known routes still returns 405 consistently.
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is allowed")
	})

	s.router = r
	return s, nil
}

// Handler returns the http.Handler for serving or httptest.
func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) methodGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) auditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var nResults int
		ctx := withAuditCounter(r.Context(), &nResults)
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r.WithContext(ctx))

		if err := s.cfg.Store.RecordAudit(
			r.Context(),
			TokenNameFromContext(ctx),
			r.URL.Path,
			r.URL.RawQuery,
			nResults,
			ww.Status(),
		); err != nil {
			s.cfg.Logger.Warn("failed to record audit log", "err", err)
		}
	})
}

func (s *Server) pauseGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.PauseChecker != nil && s.cfg.PauseChecker() {
			writeError(w, http.StatusServiceUnavailable, "paused", "service is paused")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) safeLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.cfg.Logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		if key == "" {
			key = r.RemoteAddr
		}
		if !s.limiter.allow(key) {
			writeError(w, http.StatusTooManyRequests, "rate_limited", "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:  limit,
		window: window,
		hits:   make(map[string][]time.Time),
	}
}

func (rl *rateLimiter) allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	times := rl.hits[key]
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rl.limit {
		rl.hits[key] = kept
		return false
	}
	rl.hits[key] = append(kept, now)
	return true
}
