package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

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

// NewAuthMiddleware validates Authorization: Bearer <token> against SHA-256 hashes
// using constant-time comparison and attaches the token's Scope and Name to context.
func NewAuthMiddleware(tokens []config.TokenConfig) func(http.Handler) http.Handler {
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

			sum := sha256.Sum256([]byte(rawToken))
			var matched *hashedToken
			for i := range parsed {
				if subtle.ConstantTimeCompare(sum[:], parsed[i].hash) == 1 {
					matched = &parsed[i]
				}
			}
			if matched == nil {
				writeError(w, http.StatusUnauthorized, "unauthorized", "invalid bearer token")
				return
			}

			ctx := WithScope(r.Context(), matched.scope)
			ctx = WithTokenName(ctx, matched.name)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
