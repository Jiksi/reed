package api

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"github.com/Jiksi/reed/internal/wa"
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

// WAController provides full WhatsApp lifecycle and directory operations for Admin APIs.
type WAController interface {
	WAStatusProvider
	Status() wa.StatusSnapshot
	Reconnect(ctx context.Context) error
	Logout(ctx context.Context) error
	ResetSession(ctx context.Context) error
	RefreshDirectory(ctx context.Context, st *store.Store) (int, error)
	GetGroupMembers(ctx context.Context, groupJID string) ([]wa.GroupMemberInfo, error)
}

// SyncController manages on-demand history backfill jobs.
type SyncController interface {
	StartChatSync(ctx context.Context, chatJID string, maxChunks int) (store.SyncJob, error)
	StartSyncAll(ctx context.Context, maxChunksPerChat int, onlyGaps bool) ([]store.SyncJob, error)
	CancelJob(ctx context.Context, jobID int64) bool
}

// ServerConfig configures the HTTP API, MCP HTTP, Admin API, and Web UI server.
type ServerConfig struct {
	Listen         string
	Store          *store.Store
	Filter         *privacy.Filter
	Redactor       *privacy.Redactor
	WAStatus       WAStatusProvider
	WAControl      WAController
	SyncManager    SyncController
	EventHub       *wa.EventHub
	LogBuffer      *wa.LogBuffer
	Logger         *slog.Logger
	RateLimitPerMn int
	AuthMiddleware func(http.Handler) http.Handler
	DynamicAuth    *DynamicAuth
	MCPHandler     http.Handler
	WebFS          fs.FS
	MediaDir       string
	PauseChecker   func() bool
	AuditEnabled   bool
	AuditChecker   func() bool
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

// NewServer constructs a Server with strict GET-only AI endpoints, Streamable HTTP MCP,
// loopback-protected Admin APIs, and optional embedded Web UI.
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
	if cfg.WAControl == nil && cfg.WAStatus != nil {
		if wc, ok := cfg.WAStatus.(WAController); ok {
			cfg.WAControl = wc
		}
	}

	s := &Server{
		cfg:     cfg,
		limiter: newRateLimiter(cfg.RateLimitPerMn, time.Minute),
	}

	authMW := cfg.AuthMiddleware
	if authMW == nil && cfg.DynamicAuth != nil {
		authMW = cfg.DynamicAuth.Middleware()
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(s.safeLogger)

	// 1. AI Read-Only API (strictly GET-only + rate-limited)
	aiGroup := func(gr chi.Router) {
		gr.Use(s.methodGuard)
		gr.Use(s.rateLimitMiddleware)
		gr.Get("/health", s.handleHealth)

		gr.Group(func(pr chi.Router) {
			if authMW != nil {
				pr.Use(authMW)
			}
			if cfg.Store != nil && (cfg.AuditEnabled || cfg.AuditChecker != nil) {
				pr.Use(s.auditMiddleware)
			}
			pr.Use(s.pauseGuard)
			pr.Get("/chats", s.handleListChats)
			pr.Get("/chats/{chat}/messages", s.handleGetMessages)
			pr.Get("/chats/{chat}/stats", s.handleGetChatStats)
			pr.Get("/search", s.handleSearch)
			pr.Get("/messages/{id}/context", s.handleGetContext)
			pr.Get("/links", s.handleListLinks)
		})
	}
	r.Group(aiGroup)

	// Ensure non-GET on AI read routes returns 405 consistently.
	for _, p := range []string{"/health", "/chats", "/chats/{chat}/messages", "/chats/{chat}/stats", "/search", "/messages/{id}/context", "/links"} {
		path := p
		r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
			_ = path
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is allowed")
		})
	}

	// 2. Streamable HTTP MCP Endpoint (/mcp)
	if cfg.MCPHandler != nil {
		r.Route("/mcp", func(mr chi.Router) {
			if authMW != nil {
				mr.Use(authMW)
			}
			mr.Use(s.pauseGuard)
			mr.Handle("/", cfg.MCPHandler)
			mr.Handle("/*", cfg.MCPHandler)
		})
	}

	// 3. Local Admin API for the shadcn/ui Web App (/api/admin/...)
	r.Route("/api/admin", func(ar chi.Router) {
		ar.Use(s.adminOriginGuard)

		ar.Get("/overview", s.handleAdminOverview)
		ar.Get("/events", s.handleAdminEvents)

		ar.Get("/wa/status", s.handleAdminWAStatus)
		ar.Post("/wa/connect", s.handleAdminWAConnect)
		ar.Post("/wa/logout", s.handleAdminWALogout)
		ar.Post("/wa/refresh-directory", s.handleAdminWARefreshDirectory)

		ar.Get("/directory", s.handleAdminDirectory)
		ar.Put("/whitelist", s.handleAdminUpdateWhitelist)
		ar.Post("/whitelist/group-members", s.handleAdminWhitelistGroupMembers)
		ar.Delete("/chats/{jid}/purge", s.handleAdminPurgeChat)

		ar.Post("/sync/chat", s.handleAdminSyncChat)
		ar.Post("/sync/all", s.handleAdminSyncAll)
		ar.Get("/sync/jobs", s.handleAdminListSyncJobs)
		ar.Post("/sync/jobs/{id}/cancel", s.handleAdminCancelSyncJob)

		ar.Post("/import", s.handleAdminImport)

		ar.Get("/messages", s.handleAdminGetMessages)
		ar.Get("/search", s.handleAdminSearch)
		ar.Get("/chats/{chat}/stats", s.handleAdminChatStats)
		ar.Get("/media/{chat}/{id}", s.handleAdminMedia)
		ar.Get("/export", s.handleAdminExport)

		ar.Get("/tokens", s.handleAdminListTokens)
		ar.Post("/tokens", s.handleAdminCreateToken)
		ar.Delete("/tokens/{name}", s.handleAdminRevokeToken)

		ar.Get("/settings", s.handleAdminGetSettings)
		ar.Put("/settings", s.handleAdminUpdateSettings)
		ar.Post("/pause", s.handleAdminSetPaused(true))
		ar.Post("/resume", s.handleAdminSetPaused(false))
		ar.Post("/redaction/test", s.handleAdminTestRedaction)

		ar.Get("/audit", s.handleAdminAudit)
		ar.Get("/logs", s.handleAdminLogs)
		ar.Post("/reset/session", s.handleAdminResetSession)
		ar.Post("/reset/account", s.handleAdminResetAccount)
		ar.Post("/reset/all", s.handleAdminResetAll)
	})

	// 4. Embedded SPA Web App (served on /, /ui/*, /assets/*)
	if cfg.WebFS != nil {
		spaHandler := s.handleEmbeddedSPA(cfg.WebFS)
		r.NotFound(spaHandler)
	}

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

func (s *Server) adminOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && !isLoopbackOrigin(origin) && !isSameOriginTailscale(origin, r.Host) {
			writeError(w, http.StatusForbidden, "forbidden_origin", "cross-origin admin requests are not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackOrigin(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isSameOriginTailscale(rawOrigin, reqHostHeader string) bool {
	u, err := url.Parse(rawOrigin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	originHost := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if !isTailscaleHost(originHost) {
		return false
	}
	originPort := u.Port()
	if originPort == "" {
		if u.Scheme == "https" {
			originPort = "443"
		} else {
			originPort = "80"
		}
	}

	reqHost, reqPort := splitHostPortDefault(reqHostHeader, u.Scheme)
	return originHost != "" && originHost == reqHost && originPort == reqPort
}

func splitHostPortDefault(hostport, scheme string) (string, string) {
	host, port, err := net.SplitHostPort(strings.TrimSpace(hostport))
	if err != nil {
		host = strings.TrimSpace(hostport)
		host = strings.TrimPrefix(host, "[")
		host = strings.TrimSuffix(host, "]")
		port = ""
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return host, port
}

func isTailscaleHost(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if h == "" {
		return false
	}
	if strings.HasSuffix(h, ".ts.net") {
		prefix := strings.TrimSuffix(h, ".ts.net")
		return prefix != "" && !strings.HasSuffix(prefix, ".")
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
	}
	ip16 := ip.To16()
	return ip16 != nil && ip16[0] == 0xfd && ip16[1] == 0x7a && ip16[2] == 0x11 && ip16[3] == 0x5c && ip16[4] == 0xa1 && ip16[5] == 0xe0
}

func (s *Server) isAuditEnabled() bool {
	if s.cfg.AuditChecker != nil {
		return s.cfg.AuditChecker()
	}
	return s.cfg.AuditEnabled
}

func (s *Server) auditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.isAuditEnabled() {
			next.ServeHTTP(w, r)
			return
		}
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
		if strings.HasPrefix(r.URL.Path, "/assets/") || r.URL.Path == "/api/admin/events" {
			next.ServeHTTP(w, r)
			return
		}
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
