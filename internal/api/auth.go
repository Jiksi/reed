package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"

	"github.com/Jiksi/reed/internal/config"
	"github.com/Jiksi/reed/internal/store"
)

type tokenNameContextKey struct{}

// WithTokenName attaches the authenticated token's name to the request context.
func WithTokenName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, tokenNameContextKey{}, name)
}

// TokenNameFromContext returns the authenticated token name, or "anonymous" if unset.
func TokenNameFromContext(ctx context.Context) string {
	if name, ok := ctx.Value(tokenNameContextKey{}).(string); ok && name != "" {
		return name
	}
	return "anonymous"
}

type hashedToken struct {
	name  string
	hash  []byte
	scope store.Scope
}

func parseConfigTokens(tokens []config.TokenConfig) []hashedToken {
	parsed := make([]hashedToken, 0, len(tokens))
	for _, t := range tokens {
		rawHex := strings.TrimSpace(strings.ToLower(t.SHA256))
		decoded, err := hex.DecodeString(rawHex)
		if err != nil || len(decoded) != sha256.Size {
			continue
		}
		parsed = append(parsed, hashedToken{
			name: t.Name,
			hash: decoded,
			scope: store.Scope{
				AllowedChats: t.Chats,
				MaxAgeDays:   t.MaxAgeDays,
			},
		})
	}
	return parsed
}

func parseStoreTokens(tokens []store.TokenRecord) []hashedToken {
	parsed := make([]hashedToken, 0, len(tokens))
	for _, t := range tokens {
		rawHex := strings.TrimSpace(strings.ToLower(t.SHA256))
		decoded, err := hex.DecodeString(rawHex)
		if err != nil || len(decoded) != sha256.Size {
			continue
		}
		parsed = append(parsed, hashedToken{
			name: t.Name,
			hash: decoded,
			scope: store.Scope{
				AllowedChats: t.Chats,
				MaxAgeDays:   t.MaxAgeDays,
			},
		})
	}
	return parsed
}

func matchToken(parsed []hashedToken, rawToken string) (string, store.Scope, bool) {
	sum := sha256.Sum256([]byte(rawToken))
	var matched *hashedToken
	for i := range parsed {
		if subtle.ConstantTimeCompare(sum[:], parsed[i].hash) == 1 {
			matched = &parsed[i]
		}
	}
	if matched == nil {
		return "", store.Scope{}, false
	}
	return matched.name, matched.scope, true
}

// NewAuthMiddleware validates Authorization: Bearer <token> against SHA-256 hashes
// using constant-time comparison and attaches the token's Scope and Name to context.
func NewAuthMiddleware(tokens []config.TokenConfig) func(http.Handler) http.Handler {
	parsed := parseConfigTokens(tokens)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") {
				writeError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
				return
			}
			rawToken := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
			if rawToken == "" {
				writeError(w, http.StatusUnauthorized, "unauthorized", "empty bearer token")
				return
			}

			name, scope, ok := matchToken(parsed, rawToken)
			if !ok {
				writeError(w, http.StatusUnauthorized, "unauthorized", "invalid bearer token")
				return
			}

			ctx := WithScope(r.Context(), scope)
			ctx = WithTokenName(ctx, name)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// DynamicAuth provides hot-reloadable bearer token verification backed by SQLite api_tokens.
type DynamicAuth struct {
	mu     sync.RWMutex
	store  *store.Store
	tokens []hashedToken
}

// NewDynamicAuth creates a DynamicAuth and loads initial tokens from SQLite.
func NewDynamicAuth(ctx context.Context, st *store.Store) (*DynamicAuth, error) {
	da := &DynamicAuth{store: st}
	if err := da.Reload(ctx); err != nil {
		return nil, err
	}
	return da, nil
}

// Reload refreshes the in-memory hashed token cache from SQLite.
func (da *DynamicAuth) Reload(ctx context.Context) error {
	recs, err := da.store.ListTokens(ctx)
	if err != nil {
		return err
	}
	parsed := parseStoreTokens(recs)
	da.mu.Lock()
	da.tokens = parsed
	da.mu.Unlock()
	return nil
}

// Authenticate verifies a raw bearer token and returns its name and scope.
func (da *DynamicAuth) Authenticate(rawToken string) (string, store.Scope, bool) {
	da.mu.RLock()
	tokens := da.tokens
	da.mu.RUnlock()

	name, scope, ok := matchToken(tokens, rawToken)
	if ok && da.store != nil {
		go func(tokName string) {
			_ = da.store.TouchTokenLastUsed(context.Background(), tokName)
		}(name)
	}
	return name, scope, ok
}

// Middleware returns an HTTP middleware authenticating requests against DynamicAuth.
func (da *DynamicAuth) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") {
				writeError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
				return
			}
			rawToken := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
			if rawToken == "" {
				writeError(w, http.StatusUnauthorized, "unauthorized", "empty bearer token")
				return
			}

			name, scope, ok := da.Authenticate(rawToken)
			if !ok {
				writeError(w, http.StatusUnauthorized, "unauthorized", "invalid bearer token")
				return
			}

			ctx := WithScope(r.Context(), scope)
			ctx = WithTokenName(ctx, name)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
