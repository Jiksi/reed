package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/Jiksi/reed/apps/server/internal/wa"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type scopeContextKey struct{}

func WithScope(ctx context.Context, s store.Scope) context.Context {
	return context.WithValue(ctx, scopeContextKey{}, s)
}

func ScopeFromContext(ctx context.Context) store.Scope {
	if s, ok := ctx.Value(scopeContextKey{}).(store.Scope); ok {
		return s
	}
	return store.Scope{}
}

type WAStatusProvider interface {
	IsConnected() bool
}

type WAController interface {
	WAStatusProvider
	Status() wa.StatusSnapshot
	Reconnect(ctx context.Context) error
	Logout(ctx context.Context) error
	ResetSession(ctx context.Context) error
	RefreshDirectory(ctx context.Context, st *store.Store) (int, error)
	GetGroupMembers(ctx context.Context, groupJID string) ([]wa.GroupMemberInfo, error)
}

type AccountManager interface {
	WAController
	SessionDisplayPathFor(account store.Account) string
	AddAccount(ctx context.Context, name, color string) (store.Account, wa.StatusSnapshot, error)
	RemoveAccount(ctx context.Context, accountID string) error
	ReloadFilter(ctx context.Context, accountID string) error
	AccountStatus(accountID string) wa.StatusSnapshot
	AllStatuses() map[string]wa.StatusSnapshot
	ConnectedCounts() (connected int, total int)
	ReconnectAccount(ctx context.Context, accountID string) (wa.StatusSnapshot, error)
	LogoutAccount(ctx context.Context, accountID string) (wa.StatusSnapshot, error)
	ResetSessionAccount(ctx context.Context, accountID string) (wa.StatusSnapshot, error)
	RefreshDirectoryAccount(ctx context.Context, accountID string) (int, error)
	GetGroupMembersAccount(ctx context.Context, accountID, groupJID string) ([]wa.GroupMemberInfo, error)
	SetAccountPaused(ctx context.Context, accountID string, paused bool) error
	ResetAllSessions(ctx context.Context) error
}

type SyncController interface {
	StartChatSync(ctx context.Context, chatJID string, maxChunks int) (store.SyncJob, error)
	StartSyncAll(ctx context.Context, maxChunksPerChat int, onlyGaps bool) ([]store.SyncJob, error)
	CancelJob(ctx context.Context, jobID int64) bool
}

type MultiSyncController interface {
	SyncController
	StartChatSyncForAccount(ctx context.Context, accountID, chatJID string, maxChunks int) (store.SyncJob, error)
	StartSyncAllForAccount(ctx context.Context, accountID string, maxChunksPerChat int, onlyGaps bool) ([]store.SyncJob, error)
}

type MediaBackfiller interface {
	StartMediaBackfill(ctx context.Context, accountID string) (enabledChats int64, queued int, err error)
}

type ServerConfig struct {
	Listen           string
	PublicURL        string
	RequireAdminAuth bool
	SessionTTL       time.Duration
	Store            *store.Store
	Filter           *privacy.Filter
	Redactor         *privacy.Redactor
	WAStatus         WAStatusProvider
	WAControl        WAController
	AccountMgr       AccountManager
	SyncManager      SyncController
	EventHub         *wa.EventHub
	LogBuffer        *wa.LogBuffer
	Logger           *slog.Logger
	RateLimitPerMn   int
	AuthMiddleware   func(http.Handler) http.Handler
	DynamicAuth      *DynamicAuth
	MCPHandler       http.Handler
	MediaDir         string
	MediaStore       *mediastore.Manager
	MediaSigner      *mediastore.DownloadSigner
	PauseChecker     func() bool
	AuditEnabled     bool
	AuditChecker     func() bool
}

const auditEndpointDownloadMedia = "mcp:download_media"

type auditMeta struct {
	count     int
	tokenName string
	endpoint  string
	params    string
	hasParams bool
}

type auditMetaKey struct{}

func withAuditMeta(ctx context.Context, meta *auditMeta) context.Context {
	return context.WithValue(ctx, auditMetaKey{}, meta)
}

func setAuditCount(ctx context.Context, n int) {
	if meta, ok := ctx.Value(auditMetaKey{}).(*auditMeta); ok && meta != nil {
		meta.count = n
	}
}

func setAuditTokenName(ctx context.Context, name string) {
	if meta, ok := ctx.Value(auditMetaKey{}).(*auditMeta); ok && meta != nil && strings.TrimSpace(name) != "" {
		meta.tokenName = strings.TrimSpace(name)
	}
}

func setAuditEndpoint(ctx context.Context, endpoint string) {
	if meta, ok := ctx.Value(auditMetaKey{}).(*auditMeta); ok && meta != nil && strings.TrimSpace(endpoint) != "" {
		meta.endpoint = strings.TrimSpace(endpoint)
	}
}

func setAuditParams(ctx context.Context, params string) {
	if meta, ok := ctx.Value(auditMetaKey{}).(*auditMeta); ok && meta != nil {
		meta.params = params
		meta.hasParams = true
	}
}

type Server struct {
	cfg         ServerConfig
	router      chi.Router
	limiter     *rateLimiter
	authLimiter *rateLimiter
	mcpLimiter  *rateLimiter
	challenges  *challengeStore
	mediaSigner *mediastore.DownloadSigner
}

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
	if cfg.WAControl == nil && cfg.AccountMgr != nil {
		cfg.WAControl = cfg.AccountMgr
	}
	if cfg.WAControl == nil && cfg.WAStatus != nil {
		if wc, ok := cfg.WAStatus.(WAController); ok {
			cfg.WAControl = wc
		}
	}
	if cfg.AccountMgr == nil && cfg.WAControl != nil {
		if am, ok := cfg.WAControl.(AccountManager); ok {
			cfg.AccountMgr = am
		}
	}
	if cfg.MediaStore == nil && strings.TrimSpace(cfg.MediaDir) != "" {
		cfg.MediaStore = mediastore.NewManager(cfg.MediaDir, store.CrateConnectorConfig{})
	}

	mediaSigner := cfg.MediaSigner
	if mediaSigner == nil {
		var secret []byte
		if cfg.Store != nil {
			if sBytes, err := cfg.Store.GetOrCreateMediaSigningSecret(context.Background()); err == nil {
				secret = sBytes
			} else {
				cfg.Logger.Warn("failed to load persisted media signing secret; using ephemeral key", "err", err)
			}
		}
		var err error
		mediaSigner, err = mediastore.NewDownloadSigner(secret, mediastore.DefaultDownloadTTL)
		if err != nil {
			return nil, fmt.Errorf("init media download signer: %w", err)
		}
	}

	s := &Server{
		cfg:         cfg,
		limiter:     newRateLimiter(cfg.RateLimitPerMn, time.Minute),
		authLimiter: newRateLimiter(20, time.Minute),
		mcpLimiter:  newRateLimiter(cfg.RateLimitPerMn, time.Minute),
		challenges:  newChallengeStore(),
		mediaSigner: mediaSigner,
	}

	authMW := cfg.AuthMiddleware
	if authMW == nil && cfg.DynamicAuth != nil {
		authMW = cfg.DynamicAuth.Middleware()
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(s.safeLogger)
	compressMW := middleware.Compress(5)
	r.Use(func(next http.Handler) http.Handler {
		compressed := compressMW(next)
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/api/admin/events" ||
				strings.HasPrefix(req.URL.Path, "/api/admin/media/") ||
				strings.HasPrefix(req.URL.Path, "/media/dl/") ||
				strings.HasPrefix(req.URL.Path, "/mcp/media/dl/") ||
				strings.HasSuffix(req.URL.Path, "/media") {
				next.ServeHTTP(w, req)
				return
			}
			compressed.ServeHTTP(w, req)
		})
	})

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
			pr.Get("/chats/{chat}/messages/{id}/media", s.handleGetMessageMedia)
			pr.Get("/chats/{chat}/stats", s.handleGetChatStats)
			pr.Get("/search", s.handleSearch)
			pr.Get("/messages/{id}/context", s.handleGetContext)
			pr.Get("/links", s.handleListLinks)
		})

		gr.Group(func(mr chi.Router) {
			if cfg.Store != nil && (cfg.AuditEnabled || cfg.AuditChecker != nil) {
				mr.Use(s.auditMiddleware)
			}
			mr.Use(s.auditEndpointMiddleware(auditEndpointDownloadMedia))
			mr.Use(s.pauseGuard)
			mr.Get("/media/dl/{token}", s.handleSignedMediaDownload)
		})
	}
	r.Group(aiGroup)

	for _, p := range []string{"/health", "/chats", "/chats/{chat}/messages", "/chats/{chat}/messages/{id}/media", "/chats/{chat}/stats", "/search", "/messages/{id}/context", "/links", "/media/dl/{token}", "/mcp/media/dl/{token}"} {
		path := p
		r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
			_ = path
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is allowed")
		})
	}

	r.Route("/mcp", func(mr chi.Router) {
		mr.Group(func(dlr chi.Router) {
			dlr.Use(s.methodGuard)
			dlr.Use(s.rateLimitMiddleware)
			if cfg.Store != nil && (cfg.AuditEnabled || cfg.AuditChecker != nil) {
				dlr.Use(s.auditMiddleware)
			}
			dlr.Use(s.auditEndpointMiddleware(auditEndpointDownloadMedia))
			dlr.Use(s.pauseGuard)
			dlr.Handle("/media/dl/{token}", http.HandlerFunc(s.handleSignedMediaDownload))
		})
		if cfg.MCPHandler != nil {
			mr.Group(func(mcpr chi.Router) {
				mcpr.Use(s.rateLimitByIP(s.mcpLimiter))
				if authMW != nil {
					mcpr.Use(authMW)
				}
				mcpr.Use(s.pauseGuard)
				mcpr.Use(s.mediaDownloadContextMiddleware)
				mcpr.Handle("/", cfg.MCPHandler)
				mcpr.Handle("/*", cfg.MCPHandler)
			})
		}
	})

	r.Route("/api/admin", func(ar chi.Router) {
		ar.Use(s.adminOriginGuard)

		ar.Route("/auth", func(aur chi.Router) {
			aur.Use(s.rateLimitByIP(s.authLimiter))
			aur.Get("/status", s.handleAuthStatus)
			aur.Post("/login/begin", s.handleAuthLoginBegin)
			aur.Post("/login/finish", s.handleAuthLoginFinish)
			aur.Post("/logout", s.handleAuthLogout)
			aur.Get("/invite/{token}", s.handleAuthInviteCheck)
			aur.Post("/invite/{token}/begin", s.handleAuthInviteBegin)
			aur.Post("/invite/{token}/finish", s.handleAuthInviteFinish)
		})

		ar.Group(func(pr chi.Router) {
			pr.Use(s.adminSessionGuard)

			pr.Get("/overview", s.handleAdminOverview)
			pr.Get("/events", s.handleAdminEvents)

			pr.Get("/passkeys", s.handleAdminListPasskeys)
			pr.Post("/passkeys/register/begin", s.handleAdminRegisterPasskeyBegin)
			pr.Post("/passkeys/register/finish", s.handleAdminRegisterPasskeyFinish)
			pr.Patch("/passkeys/{id}", s.handleAdminRenamePasskey)
			pr.Delete("/passkeys/{id}", s.handleAdminDeletePasskey)
			pr.Post("/passkeys/invite", s.handleAdminCreateInvite)

			pr.Get("/wa/status", s.handleAdminWAStatus)
			pr.Post("/wa/connect", s.handleAdminWAConnect)
			pr.Post("/wa/logout", s.handleAdminWALogout)
			pr.Post("/wa/refresh-directory", s.handleAdminWARefreshDirectory)

			pr.Get("/accounts", s.handleAdminListAccounts)
			pr.Post("/accounts", s.handleAdminCreateAccount)
			pr.Patch("/accounts/{id}", s.handleAdminUpdateAccount)
			pr.Delete("/accounts/{id}", s.handleAdminDeleteAccount)
			pr.Post("/accounts/{id}/connect", s.handleAdminAccountConnect)
			pr.Post("/accounts/{id}/logout", s.handleAdminAccountLogout)
			pr.Post("/accounts/{id}/reset-session", s.handleAdminAccountResetSession)
			pr.Post("/accounts/{id}/reset-data", s.handleAdminAccountResetData)
			pr.Post("/accounts/{id}/pause", s.handleAdminSetAccountPaused(true))
			pr.Post("/accounts/{id}/resume", s.handleAdminSetAccountPaused(false))
			pr.Post("/accounts/{id}/refresh-directory", s.handleAdminAccountRefreshDirectory)

			pr.Get("/directory", s.handleAdminDirectory)
			pr.Put("/whitelist", s.handleAdminUpdateWhitelist)
			pr.Post("/whitelist/group-members", s.handleAdminWhitelistGroupMembers)
			pr.Get("/groups", s.handleAdminListChatGroups)
			pr.Post("/groups", s.handleAdminCreateChatGroup)
			pr.Patch("/groups/{id}", s.handleAdminUpdateChatGroup)
			pr.Delete("/groups/{id}", s.handleAdminDeleteChatGroup)
			pr.Put("/chats/{jid}/groups", s.handleAdminSetChatGroups)
			pr.Delete("/chats/{jid}/purge", s.handleAdminPurgeChat)

			pr.Post("/sync/chat", s.handleAdminSyncChat)
			pr.Post("/sync/all", s.handleAdminSyncAll)
			pr.Get("/sync/jobs", s.handleAdminListSyncJobs)
			pr.Post("/sync/jobs/{id}/cancel", s.handleAdminCancelSyncJob)

			pr.Post("/import", s.handleAdminImport)

			pr.Get("/messages", s.handleAdminGetMessages)
			pr.Get("/messages/context", s.handleAdminGetMessageContext)
			pr.Get("/search", s.handleAdminSearch)
			pr.Get("/chats/{chat}/stats", s.handleAdminChatStats)
			pr.Get("/media/{chat}/{id}", s.handleAdminMedia)
			pr.Post("/media/backfill", s.handleAdminMediaBackfill)
			pr.Get("/export", s.handleAdminExport)

			pr.Get("/tokens", s.handleAdminListTokens)
			pr.Post("/tokens", s.handleAdminCreateToken)
			pr.Patch("/tokens/{name}", s.handleAdminUpdateToken)
			pr.Delete("/tokens/{name}", s.handleAdminRevokeToken)

			pr.Get("/settings", s.handleAdminGetSettings)
			pr.Put("/settings", s.handleAdminUpdateSettings)
			pr.Get("/connectors", s.handleAdminGetConnectors)
			pr.Put("/connectors/crate", s.handleAdminUpdateCrateConnector)
			pr.Post("/connectors/crate/test", s.handleAdminTestCrateConnector)
			pr.Post("/pause", s.handleAdminSetPaused(true))
			pr.Post("/resume", s.handleAdminSetPaused(false))
			pr.Post("/redaction/test", s.handleAdminTestRedaction)

			pr.Get("/audit", s.handleAdminAudit)
			pr.Get("/logs", s.handleAdminLogs)
			pr.Post("/reset/session", s.handleAdminResetSession)
			pr.Post("/reset/account", s.handleAdminResetAccount)
			pr.Post("/reset/all", s.handleAdminResetAll)
		})
	})

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "endpoint not found")
	})

	s.router = r
	return s, nil
}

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
		reqHost := effectiveRequestHost(r)
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" &&
			!isLoopbackOrigin(origin) &&
			!isSameOriginTailscale(origin, reqHost) &&
			!s.isSameOriginPublicURL(origin, reqHost) {
			writeError(w, http.StatusForbidden, "forbidden_origin", "cross-origin admin requests are not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) isSameOriginPublicURL(rawOrigin, reqHostHeader string) bool {
	pubRaw := strings.TrimSpace(s.cfg.PublicURL)
	if pubRaw == "" {
		return false
	}
	pubU, err := url.Parse(pubRaw)
	if err != nil || (pubU.Scheme != "http" && pubU.Scheme != "https") {
		return false
	}
	origU, err := url.Parse(rawOrigin)
	if err != nil || origU.Scheme != pubU.Scheme {
		return false
	}
	pubHost, pubPort := splitHostPortDefault(pubU.Host, pubU.Scheme)
	origHost, origPort := splitHostPortDefault(origU.Host, origU.Scheme)
	if pubHost == "" || pubHost != origHost || pubPort != origPort {
		return false
	}
	reqHost, reqPort := splitHostPortDefault(reqHostHeader, pubU.Scheme)
	return reqHost == pubHost && reqPort == pubPort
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

func sanitizeRequestPath(p string) string {
	if strings.HasPrefix(p, "/mcp/media/dl/") {
		return "/mcp/media/dl/[redacted]"
	}
	if strings.HasPrefix(p, "/media/dl/") {
		return "/media/dl/[redacted]"
	}
	return p
}

func isValidRequestHost(host string) bool {
	if host == "" || strings.ContainsAny(host, " \t\r\n/\\@?#") {
		return false
	}
	u, err := url.Parse("http://" + host)
	return err == nil && u.Host == host && u.Hostname() != ""
}

func (s *Server) requestOrigin(r *http.Request) string {
	pubOrigin := ""
	pubHost := ""
	pubScheme := ""
	if rawPub := strings.TrimRight(strings.TrimSpace(s.cfg.PublicURL), "/"); rawPub != "" {
		if u, err := url.Parse(rawPub); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
			pubOrigin = rawPub
			pubHost = strings.ToLower(u.Hostname())
			pubScheme = u.Scheme
		}
	}

	if r != nil {
		remoteHost, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
		if err != nil {
			remoteHost = strings.TrimSpace(r.RemoteAddr)
		}
		fromLoopback := isLoopbackHost(remoteHost)

		proto := ""
		if fromLoopback {
			if xfp := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); xfp != "" {
				first := strings.ToLower(strings.TrimSpace(strings.Split(xfp, ",")[0]))
				if first == "http" || first == "https" {
					proto = first
				}
			}
		}
		if proto == "" && r.TLS != nil {
			proto = "https"
		}

		resolveScheme := func(host string) string {
			if proto != "" {
				return proto
			}
			if pubScheme == "https" && pubHost != "" {
				h, _ := splitHostPortDefault(host, "https")
				if strings.EqualFold(h, pubHost) {
					return "https"
				}
			}
			return "http"
		}

		if fromLoopback {
			if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
				first := strings.TrimSpace(strings.Split(xfh, ",")[0])
				if isValidRequestHost(first) {
					return resolveScheme(first) + "://" + first
				}
			}
		}

		reqHost := strings.TrimSpace(r.Host)
		if isValidRequestHost(reqHost) {
			h, _ := splitHostPortDefault(reqHost, "http")
			if !isLoopbackHost(h) {
				return resolveScheme(reqHost) + "://" + reqHost
			}
			if pubOrigin != "" {
				return pubOrigin
			}
			return resolveScheme(reqHost) + "://" + reqHost
		}
	}

	if pubOrigin != "" {
		return pubOrigin
	}
	if listen := strings.TrimSpace(s.cfg.Listen); listen != "" {
		return "http://" + listen
	}
	return ""
}

func (s *Server) buildSignedMediaURL(origin string, info store.MessageMediaInfo, tokenName string, scope store.Scope) (string, int, bool) {
	if s.mediaSigner == nil || strings.TrimSpace(origin) == "" {
		return "", 0, false
	}
	token, expiresSec, err := s.mediaSigner.Sign(mediastore.DownloadClaims{
		AccountID: info.AccountID,
		ChatJID:   info.ChatJID,
		MessageID: info.MessageID,
		TokenName: tokenName,
		Scope:     scope,
	})
	if err != nil {
		return "", 0, false
	}
	dlURL := mediastore.BuildDownloadURL(origin, token)
	if dlURL == "" {
		return "", 0, false
	}
	return dlURL, expiresSec, true
}

func (s *Server) mediaDownloadContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := s.requestOrigin(r)
		ctx := mediastore.WithDownloadURLBuilder(r.Context(), func(info store.MessageMediaInfo, tokenName string, scope store.Scope) (string, int, bool) {
			return s.buildSignedMediaURL(origin, info, tokenName, scope)
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) auditEndpointMiddleware(endpoint string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			setAuditEndpoint(r.Context(), endpoint)
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) auditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.isAuditEnabled() {
			next.ServeHTTP(w, r)
			return
		}
		meta := &auditMeta{
			tokenName: TokenNameFromContext(r.Context()),
		}
		ctx := withAuditMeta(r.Context(), meta)
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r.WithContext(ctx))

		endpoint := meta.endpoint
		if endpoint == "" {
			endpoint = sanitizeRequestPath(r.URL.Path)
		}
		params := r.URL.RawQuery
		if meta.hasParams {
			params = meta.params
		}
		if err := s.cfg.Store.RecordAudit(
			r.Context(),
			meta.tokenName,
			endpoint,
			params,
			meta.count,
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
		if strings.HasPrefix(r.URL.Path, "/assets/") ||
			strings.HasPrefix(r.URL.Path, "/app/assets/") ||
			r.URL.Path == "/api/admin/events" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.cfg.Logger.Info("http_request",
			"method", r.Method,
			"path", sanitizeRequestPath(r.URL.Path),
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		if key == "" {
			key = clientIP(r)
		}
		if !s.limiter.allow(key) {
			writeError(w, http.StatusTooManyRequests, "rate_limited", "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimitByIP(limiter *rateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limiter != nil && !limiter.allow(clientIP(r)) {
				writeError(w, http.StatusTooManyRequests, "rate_limited", "rate limit exceeded")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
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
