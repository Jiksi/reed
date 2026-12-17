package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const (
	sessionCookieName = "reed_session"
	challengeTTL      = 5 * time.Minute
	maxChallenges     = 256
)

type sessionContextKey struct{}

func contextWithSession(ctx context.Context, sess store.AdminSession) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, sess)
}

func adminSessionFromContext(ctx context.Context) (store.AdminSession, bool) {
	sess, ok := ctx.Value(sessionContextKey{}).(store.AdminSession)
	return sess, ok
}

func withAdminSessionCtx(r *http.Request, sess store.AdminSession) *http.Request {
	return r.WithContext(contextWithSession(r.Context(), sess))
}

type reedOwnerUser struct {
	credentials []webauthn.Credential
}

func (u *reedOwnerUser) WebAuthnID() []byte {
	return []byte("reed-owner-v1")
}

func (u *reedOwnerUser) WebAuthnName() string {
	return "owner"
}

func (u *reedOwnerUser) WebAuthnDisplayName() string {
	return "reed Owner"
}

func (u *reedOwnerUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

type pendingChallenge struct {
	kind      string
	session   webauthn.SessionData
	expiresAt time.Time
}

type challengeStore struct {
	mu    sync.Mutex
	items map[string]pendingChallenge
}

func newChallengeStore() *challengeStore {
	return &challengeStore{
		items: make(map[string]pendingChallenge),
	}
}

func (cs *challengeStore) put(kind string, data *webauthn.SessionData) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	id := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()

	cs.mu.Lock()
	defer cs.mu.Unlock()

	for k, v := range cs.items {
		if now.After(v.expiresAt) {
			delete(cs.items, k)
		}
	}
	if len(cs.items) >= maxChallenges {
		for k := range cs.items {
			delete(cs.items, k)
			if len(cs.items) < maxChallenges {
				break
			}
		}
	}
	cs.items[id] = pendingChallenge{
		kind:      kind,
		session:   *data,
		expiresAt: now.Add(challengeTTL),
	}
	return id, nil
}

func (cs *challengeStore) pop(id, expectedKind string) (webauthn.SessionData, bool) {
	now := time.Now()
	cs.mu.Lock()
	defer cs.mu.Unlock()

	item, ok := cs.items[id]
	if !ok {
		return webauthn.SessionData{}, false
	}
	delete(cs.items, id)
	if item.kind != expectedKind || now.After(item.expiresAt) {
		return webauthn.SessionData{}, false
	}
	return item.session, true
}

func hashSecretToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateSecretToken() (raw string, hashHex string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashSecretToken(raw), nil
}

func isHTTPSRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := strings.TrimSpace(strings.ToLower(r.Header.Get("X-Forwarded-Proto")))
	return proto == "https"
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, rawSession string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	if maxAge <= 0 {
		maxAge = int((7 * 24 * time.Hour).Seconds())
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    rawSession,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   isHTTPSRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isHTTPSRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) loadOwnerUser(r *http.Request) (*reedOwnerUser, []store.PasskeyRecord, error) {
	if s.cfg.Store == nil {
		return &reedOwnerUser{}, nil, nil
	}
	recs, err := s.cfg.Store.ListPasskeys(r.Context())
	if err != nil {
		return nil, nil, err
	}
	creds := make([]webauthn.Credential, 0, len(recs))
	for _, rec := range recs {
		var cred webauthn.Credential
		if err := json.Unmarshal([]byte(rec.CredentialJSON), &cred); err != nil {
			continue
		}
		creds = append(creds, cred)
	}
	return &reedOwnerUser{credentials: creds}, recs, nil
}

func (s *Server) webAuthnForRequest(r *http.Request) (*webauthn.WebAuthn, error) {
	scheme := "http"
	if isHTTPSRequest(r) {
		scheme = "https"
	}

	var rpID string
	var origins []string
	seen := map[string]struct{}{}
	addOrigin := func(o string) {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o == "" {
			return
		}
		if _, ok := seen[o]; !ok {
			seen[o] = struct{}{}
			origins = append(origins, o)
		}
	}

	effectiveHost := effectiveRequestHost(r)

	if pub := strings.TrimSpace(s.cfg.PublicURL); pub != "" {
		if u, err := url.Parse(pub); err == nil && u.Hostname() != "" {
			reqHost, _ := splitHostPortDefault(effectiveHost, u.Scheme)
			if strings.EqualFold(reqHost, u.Hostname()) {
				rpID = u.Hostname()
				addOrigin(u.Scheme + "://" + u.Host)
			}
		}
	}

	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if u, err := url.Parse(origin); err == nil && u.Hostname() != "" {
			if rpID == "" {
				rpID = u.Hostname()
			}
			addOrigin(u.Scheme + "://" + u.Host)
		}
	}

	if host, _ := splitHostPortDefault(effectiveHost, scheme); host != "" {
		if rpID == "" {
			rpID = host
		}
		addOrigin(scheme + "://" + effectiveHost)
	}

	if rpID == "" {
		rpID = "localhost"
	}
	if len(origins) == 0 {
		origins = []string{"http://localhost:8787"}
	}

	return webauthn.New(&webauthn.Config{
		RPDisplayName: "reed",
		RPID:          rpID,
		RPOrigins:     origins,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		},
	})
}

func (s *Server) sessionFromRequest(r *http.Request) (store.AdminSession, bool) {
	if s.cfg.Store == nil {
		return store.AdminSession{}, false
	}
	c, err := r.Cookie(sessionCookieName)
	if err != nil || strings.TrimSpace(c.Value) == "" {
		return store.AdminSession{}, false
	}
	sess, ok, err := s.cfg.Store.GetAdminSession(r.Context(), hashSecretToken(strings.TrimSpace(c.Value)))
	if err != nil || !ok {
		return store.AdminSession{}, false
	}
	return sess, true
}

func (s *Server) isAdminAuthRequired(r *http.Request) bool {
	if s.cfg.RequireAdminAuth {
		return true
	}
	if s.cfg.Store != nil {
		if n, err := s.cfg.Store.CountPasskeys(r.Context()); err == nil && n > 0 {
			return true
		}
	}
	if s.cfg.PublicURL != "" && r != nil {
		host, _ := splitHostPortDefault(effectiveRequestHost(r), "https")
		if host != "" && !isLoopbackHost(host) {
			return true
		}
	}
	return false
}

func (s *Server) adminSessionGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.isAdminAuthRequired(r) {
			next.ServeHTTP(w, r)
			return
		}
		sess, ok := s.sessionFromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "passkey login required")
			return
		}
		if s.cfg.Store != nil && time.Now().Unix()-sess.LastSeenAt >= 300 {
			go func(hash string) {
				_ = s.cfg.Store.TouchAdminSession(context.Background(), hash)
			}(sess.TokenHash)
		}
		next.ServeHTTP(w, withAdminSessionCtx(r, sess))
	})
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	authRequired := s.isAdminAuthRequired(r)
	passkeyCount := 0
	if s.cfg.Store != nil {
		if n, err := s.cfg.Store.CountPasskeys(r.Context()); err == nil {
			passkeyCount = n
		}
	}
	authenticated := !authRequired
	if authRequired {
		_, authenticated = s.sessionFromRequest(r)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"auth_required":  authRequired,
		"authenticated":  authenticated,
		"passkey_count":  passkeyCount,
		"public_url":     s.cfg.PublicURL,
		"invite_command": "reed owner invite",
	})
}

func (s *Server) handleAuthLoginBegin(w http.ResponseWriter, r *http.Request) {
	user, recs, err := s.loadOwnerUser(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load passkeys")
		return
	}
	if len(recs) == 0 || len(user.WebAuthnCredentials()) == 0 {
		writeError(w, http.StatusBadRequest, "no_passkeys", "no passkeys registered yet; run 'reed owner invite' on the server")
		return
	}
	wa, err := s.webAuthnForRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "webauthn_config_error", err.Error())
		return
	}
	assertion, sessData, err := wa.BeginLogin(user, webauthn.WithUserVerification(protocol.VerificationPreferred))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "webauthn_error", "failed to begin passkey login")
		return
	}
	challengeID, err := s.challenges.put("login", sessData)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create challenge")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"challenge_id": challengeID,
		"options":      assertion,
	})
}

func (s *Server) handleAuthLoginFinish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChallengeID string          `json:"challenge_id"`
		Response    json.RawMessage `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	sessData, ok := s.challenges.pop(strings.TrimSpace(req.ChallengeID), "login")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_challenge", "login challenge expired or invalid")
		return
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(req.Response)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_credential", fmt.Sprintf("invalid passkey response: %v", err))
		return
	}
	user, _, err := s.loadOwnerUser(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load passkeys")
		return
	}
	wa, err := s.webAuthnForRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "webauthn_config_error", err.Error())
		return
	}
	cred, err := wa.ValidateLogin(user, sessData, parsed)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "passkey verification failed")
		return
	}

	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	if credBytes, err := json.Marshal(cred); err == nil {
		_ = s.cfg.Store.UpdatePasskeyCredential(r.Context(), credID, string(credBytes))
	}

	rawSession, sessionHash, err := generateSecretToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate session")
		return
	}
	if _, err := s.cfg.Store.CreateAdminSession(
		r.Context(),
		sessionHash,
		credID,
		truncateString(r.UserAgent(), 200),
		clientIP(r),
		s.sessionTTL(),
	); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to save session")
		return
	}

	s.setSessionCookie(w, r, rawSession, s.sessionTTL())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"passkey_id": credID,
	})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Store != nil {
		if c, err := r.Cookie(sessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
			_ = s.cfg.Store.DeleteAdminSession(r.Context(), hashSecretToken(strings.TrimSpace(c.Value)))
		}
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAuthInviteCheck(w http.ResponseWriter, r *http.Request) {
	rawToken := strings.TrimSpace(chi.URLParam(r, "token"))
	if rawToken == "" || s.cfg.Store == nil {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid or expired")
		return
	}
	inv, ok, err := s.cfg.Store.GetValidAdminInvite(r.Context(), hashSecretToken(rawToken))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to validate invite")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid, expired, or already used")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":      true,
		"note":       inv.Note,
		"expires_at": inv.ExpiresAt,
	})
}

func (s *Server) handleAuthInviteBegin(w http.ResponseWriter, r *http.Request) {
	rawToken := strings.TrimSpace(chi.URLParam(r, "token"))
	if rawToken == "" || s.cfg.Store == nil {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid or expired")
		return
	}
	if _, ok, err := s.cfg.Store.GetValidAdminInvite(r.Context(), hashSecretToken(rawToken)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to validate invite")
		return
	} else if !ok {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid, expired, or already used")
		return
	}

	s.beginPasskeyCreation(w, r, "invite")
}

func (s *Server) handleAuthInviteFinish(w http.ResponseWriter, r *http.Request) {
	rawToken := strings.TrimSpace(chi.URLParam(r, "token"))
	if rawToken == "" || s.cfg.Store == nil {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid or expired")
		return
	}
	tokenHash := hashSecretToken(rawToken)
	if _, ok, err := s.cfg.Store.GetValidAdminInvite(r.Context(), tokenHash); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to validate invite")
		return
	} else if !ok {
		writeError(w, http.StatusNotFound, "invalid_invite", "invite link is invalid, expired, or already used")
		return
	}

	var req struct {
		ChallengeID string          `json:"challenge_id"`
		Label       string          `json:"label"`
		Response    json.RawMessage `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	cred, err := s.verifyPasskeyCreation(r, "invite", req.ChallengeID, req.Response)
	if err != nil {
		writeError(w, http.StatusBadRequest, "registration_failed", err.Error())
		return
	}

	consumed, err := s.cfg.Store.ConsumeAdminInvite(r.Context(), tokenHash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to consume invite")
		return
	}
	if !consumed {
		writeError(w, http.StatusConflict, "invalid_invite", "invite link was already used or expired")
		return
	}

	rec, err := s.savePasskeyAndStartSession(w, r, cred, req.Label)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":      true,
		"passkey": rec,
	})
}

func (s *Server) handleAdminListPasskeys(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Store == nil {
		writeJSON(w, http.StatusOK, map[string]any{"count": 0, "passkeys": []any{}})
		return
	}
	recs, err := s.cfg.Store.ListPasskeys(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list passkeys")
		return
	}
	currentSess, hasSess := adminSessionFromContext(r.Context())
	type passkeyItem struct {
		store.PasskeyRecord
		IsCurrent bool `json:"is_current"`
	}
	items := make([]passkeyItem, 0, len(recs))
	for _, rec := range recs {
		items = append(items, passkeyItem{
			PasskeyRecord: rec,
			IsCurrent:     hasSess && currentSess.PasskeyID == rec.ID,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":    len(items),
		"passkeys": items,
	})
}

func (s *Server) handleAdminRegisterPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	s.beginPasskeyCreation(w, r, "register")
}

func (s *Server) handleAdminRegisterPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChallengeID string          `json:"challenge_id"`
		Label       string          `json:"label"`
		Response    json.RawMessage `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	cred, err := s.verifyPasskeyCreation(r, "register", req.ChallengeID, req.Response)
	if err != nil {
		writeError(w, http.StatusBadRequest, "registration_failed", err.Error())
		return
	}
	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	credBytes, err := json.Marshal(cred)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to encode passkey")
		return
	}
	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = "Passkey"
	}
	rec, err := s.cfg.Store.CreatePasskey(r.Context(), credID, label, string(credBytes))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to save passkey")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":      true,
		"passkey": rec,
	})
}

func (s *Server) handleAdminRenamePasskey(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	var req struct {
		Label string `json:"label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	ok, err := s.cfg.Store.RenamePasskey(r.Context(), id, req.Label)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "passkey not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminDeletePasskey(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if s.cfg.Store == nil || id == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid passkey id")
		return
	}
	count, err := s.cfg.Store.CountPasskeys(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to check passkey count")
		return
	}
	if count <= 1 {
		writeError(w, http.StatusBadRequest, "last_passkey", "cannot delete the last remaining passkey")
		return
	}
	deleted, err := s.cfg.Store.DeletePasskey(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to delete passkey")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "not_found", "passkey not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) handleAdminCreateInvite(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Store == nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "store unavailable")
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	rawToken, tokenHash, err := generateSecretToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate invite")
		return
	}
	inv, err := s.cfg.Store.CreateAdminInvite(r.Context(), tokenHash, req.Note, 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to save invite")
		return
	}
	baseURL := s.cfg.PublicURL
	if baseURL == "" {
		scheme := "http"
		if isHTTPSRequest(r) {
			scheme = "https"
		}
		if r.Host != "" {
			baseURL = scheme + "://" + r.Host
		}
	}
	invitePath := "/app/invite/" + rawToken
	inviteURL := invitePath
	if baseURL != "" {
		inviteURL = strings.TrimRight(baseURL, "/") + invitePath
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":      rawToken,
		"invite_url": inviteURL,
		"expires_at": inv.ExpiresAt,
	})
}

func (s *Server) beginPasskeyCreation(w http.ResponseWriter, r *http.Request, kind string) {
	user, _, err := s.loadOwnerUser(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load existing passkeys")
		return
	}
	wa, err := s.webAuthnForRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "webauthn_config_error", err.Error())
		return
	}
	exclusions := make([]protocol.CredentialDescriptor, 0, len(user.WebAuthnCredentials()))
	for _, c := range user.WebAuthnCredentials() {
		exclusions = append(exclusions, c.Descriptor())
	}
	creation, sessData, err := wa.BeginRegistration(
		user,
		webauthn.WithExclusions(exclusions),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		}),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "webauthn_error", "failed to begin passkey registration")
		return
	}
	challengeID, err := s.challenges.put(kind, sessData)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to store challenge")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"challenge_id": challengeID,
		"options":      creation,
	})
}

func (s *Server) verifyPasskeyCreation(r *http.Request, kind, challengeID string, rawResp json.RawMessage) (*webauthn.Credential, error) {
	sessData, ok := s.challenges.pop(strings.TrimSpace(challengeID), kind)
	if !ok {
		return nil, errors.New("registration challenge expired or invalid")
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(rawResp)
	if err != nil {
		return nil, fmt.Errorf("invalid passkey response: %w", err)
	}
	user, _, err := s.loadOwnerUser(r)
	if err != nil {
		return nil, errors.New("failed to load passkeys")
	}
	wa, err := s.webAuthnForRequest(r)
	if err != nil {
		return nil, err
	}
	cred, err := wa.CreateCredential(user, sessData, parsed)
	if err != nil {
		return nil, fmt.Errorf("passkey verification failed: %w", err)
	}
	return cred, nil
}

func (s *Server) savePasskeyAndStartSession(w http.ResponseWriter, r *http.Request, cred *webauthn.Credential, label string) (store.PasskeyRecord, error) {
	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	credBytes, err := json.Marshal(cred)
	if err != nil {
		return store.PasskeyRecord{}, errors.New("failed to encode passkey")
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = "Passkey"
	}
	rec, err := s.cfg.Store.CreatePasskey(r.Context(), credID, label, string(credBytes))
	if err != nil {
		return store.PasskeyRecord{}, errors.New("failed to save passkey")
	}
	rawSession, sessionHash, err := generateSecretToken()
	if err != nil {
		return store.PasskeyRecord{}, errors.New("failed to create session")
	}
	if _, err := s.cfg.Store.CreateAdminSession(
		r.Context(),
		sessionHash,
		credID,
		truncateString(r.UserAgent(), 200),
		clientIP(r),
		s.sessionTTL(),
	); err != nil {
		return store.PasskeyRecord{}, errors.New("failed to persist session")
	}
	s.setSessionCookie(w, r, rawSession, s.sessionTTL())
	return rec, nil
}

func (s *Server) sessionTTL() time.Duration {
	if s.cfg.SessionTTL > 0 {
		return s.cfg.SessionTTL
	}
	return 7 * 24 * time.Hour
}

func truncateString(v string, maxLen int) string {
	v = strings.TrimSpace(v)
	if len(v) <= maxLen {
		return v
	}
	return v[:maxLen]
}

func clientIP(r *http.Request) string {
	remoteHost, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		remoteHost = strings.TrimSpace(r.RemoteAddr)
	}
	if isLoopbackHost(remoteHost) {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
				return first
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
	}
	return remoteHost
}

func effectiveRequestHost(r *http.Request) string {
	if r == nil {
		return ""
	}
	remoteHost, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		remoteHost = strings.TrimSpace(r.RemoteAddr)
	}
	if isLoopbackHost(remoteHost) {
		if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
			if first := strings.TrimSpace(strings.Split(xfh, ",")[0]); first != "" {
				return first
			}
		}
	}
	return strings.TrimSpace(r.Host)
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}
