package mediastore

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

const (
	DefaultDownloadTTL   = 15 * time.Minute
	downloadTokenVersion = 1
	downloadTokenDomain  = "reed-media-dl-v1:"
	maxSignedTokenBytes  = 8192
)

var (
	ErrInvalidDownloadToken = errors.New("invalid media download token")
	ErrExpiredDownloadToken = errors.New("expired media download token")
)

type DownloadScope struct {
	AllowedChats    []string `json:"c,omitempty"`
	AllowedGroups   []string `json:"g,omitempty"`
	AllowedAccounts []string `json:"a,omitempty"`
	MaxAgeDays      int      `json:"m,omitempty"`
	EnforceScope    bool     `json:"e,omitempty"`
}

func downloadScopeFromStore(s store.Scope) DownloadScope {
	return DownloadScope{
		AllowedChats:    append([]string(nil), s.AllowedChats...),
		AllowedGroups:   append([]string(nil), s.AllowedGroups...),
		AllowedAccounts: append([]string(nil), s.AllowedAccounts...),
		MaxAgeDays:      s.MaxAgeDays,
		EnforceScope:    s.EnforceScope,
	}
}

func (d DownloadScope) toStoreScope() store.Scope {
	return store.Scope{
		AllowedChats:    append([]string(nil), d.AllowedChats...),
		AllowedGroups:   append([]string(nil), d.AllowedGroups...),
		AllowedAccounts: append([]string(nil), d.AllowedAccounts...),
		MaxAgeDays:      d.MaxAgeDays,
		EnforceScope:    d.EnforceScope,
		IncludePaused:   false,
	}
}

type DownloadClaims struct {
	AccountID string
	ChatJID   string
	MessageID string
	TokenName string
	Scope     store.Scope
	ExpiresAt time.Time
}

type downloadTokenPayload struct {
	Version   int           `json:"v"`
	AccountID string        `json:"aid"`
	ChatJID   string        `json:"cid"`
	MessageID string        `json:"mid"`
	TokenName string        `json:"tn,omitempty"`
	Scope     DownloadScope `json:"sc"`
	ExpiresAt int64         `json:"exp"`
}

type DownloadSigner struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewDownloadSigner(secret []byte, ttl time.Duration) (*DownloadSigner, error) {
	var key []byte
	if len(secret) == 0 {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("generate media signing key: %w", err)
		}
	} else {
		if len(secret) < 16 {
			return nil, errors.New("media signing secret must be at least 16 bytes")
		}
		key = append([]byte(nil), secret...)
	}
	if ttl <= 0 {
		ttl = DefaultDownloadTTL
	}
	return &DownloadSigner{
		secret: key,
		ttl:    ttl,
		now:    time.Now,
	}, nil
}

func (s *DownloadSigner) TTL() time.Duration {
	if s == nil || s.ttl <= 0 {
		return DefaultDownloadTTL
	}
	return s.ttl
}

func (s *DownloadSigner) WithNowFunc(fn func() time.Time) *DownloadSigner {
	if s != nil && fn != nil {
		s.now = fn
	}
	return s
}

func (s *DownloadSigner) Sign(claims DownloadClaims) (token string, expiresSeconds int, err error) {
	if s == nil || len(s.secret) < 16 {
		return "", 0, errors.New("download signer is not initialized")
	}
	chatJID := strings.TrimSpace(claims.ChatJID)
	msgID := strings.TrimSpace(claims.MessageID)
	if chatJID == "" || msgID == "" {
		return "", 0, errors.New("chat_jid and message_id are required to sign media download token")
	}

	now := s.now()
	exp := claims.ExpiresAt
	if exp.IsZero() {
		exp = now.Add(s.TTL())
		expiresSeconds = int(s.TTL().Seconds())
	} else {
		expiresSeconds = int(math.Ceil(exp.Sub(now).Seconds()))
		if expiresSeconds < 0 {
			expiresSeconds = 0
		}
	}

	payload := downloadTokenPayload{
		Version:   downloadTokenVersion,
		AccountID: store.NormalizeAccountID(claims.AccountID),
		ChatJID:   chatJID,
		MessageID: msgID,
		TokenName: strings.TrimSpace(claims.TokenName),
		Scope:     downloadScopeFromStore(claims.Scope),
		ExpiresAt: exp.Unix(),
	}
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return "", 0, fmt.Errorf("marshal download token payload: %w", err)
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(rawJSON)
	mac := s.computeMAC(payloadB64)
	sigB64 := base64.RawURLEncoding.EncodeToString(mac)
	return payloadB64 + "." + sigB64, expiresSeconds, nil
}

func (s *DownloadSigner) Verify(token string) (DownloadClaims, error) {
	if s == nil || len(s.secret) < 16 {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	if token == "" || len(token) > maxSignedTokenBytes {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	dot := strings.IndexByte(token, '.')
	if dot <= 0 || dot >= len(token)-1 || strings.IndexByte(token[dot+1:], '.') >= 0 {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	payloadB64 := token[:dot]
	sigB64 := token[dot+1:]

	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil || len(sig) != sha256.Size {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	expected := s.computeMAC(payloadB64)
	if !hmac.Equal(sig, expected) {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}

	rawJSON, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	var payload downloadTokenPayload
	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	if payload.Version != downloadTokenVersion ||
		strings.TrimSpace(payload.ChatJID) == "" ||
		strings.TrimSpace(payload.MessageID) == "" ||
		payload.ExpiresAt <= 0 {
		return DownloadClaims{}, ErrInvalidDownloadToken
	}
	if s.now().Unix() >= payload.ExpiresAt {
		return DownloadClaims{}, ErrExpiredDownloadToken
	}

	return DownloadClaims{
		AccountID: store.NormalizeAccountID(payload.AccountID),
		ChatJID:   strings.TrimSpace(payload.ChatJID),
		MessageID: strings.TrimSpace(payload.MessageID),
		TokenName: strings.TrimSpace(payload.TokenName),
		Scope:     payload.Scope.toStoreScope(),
		ExpiresAt: time.Unix(payload.ExpiresAt, 0),
	}, nil
}

func (s *DownloadSigner) computeMAC(payloadB64 string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(downloadTokenDomain))
	_, _ = mac.Write([]byte(payloadB64))
	return mac.Sum(nil)
}

func BuildDownloadURL(origin, token string) string {
	base := strings.TrimRight(strings.TrimSpace(origin), "/")
	if base == "" || strings.TrimSpace(token) == "" {
		return ""
	}
	return base + "/mcp/media/dl/" + token
}

type DownloadURLBuilder func(info store.MessageMediaInfo, tokenName string, scope store.Scope) (downloadURL string, expiresSeconds int, ok bool)

type downloadURLBuilderKey struct{}

func WithDownloadURLBuilder(ctx context.Context, fn DownloadURLBuilder) context.Context {
	return context.WithValue(ctx, downloadURLBuilderKey{}, fn)
}

func DownloadURLBuilderFromContext(ctx context.Context) DownloadURLBuilder {
	if ctx == nil {
		return nil
	}
	if fn, ok := ctx.Value(downloadURLBuilderKey{}).(DownloadURLBuilder); ok {
		return fn
	}
	return nil
}
