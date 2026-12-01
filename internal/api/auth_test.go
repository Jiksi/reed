package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jiksi/reed/internal/config"
	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
)

func TestAuthScopeAuditAndPause(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jidA := "628111111111@s.whatsapp.net"
	jidB := "628222222222@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{
		{JID: jidA, Label: "Klien A"},
		{JID: jidB, Label: "Klien B"},
	}, 90); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "a1", ChatJID: jidA, Timestamp: now, Text: "halo A", MsgType: "text"})
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "b1", ChatJID: jidB, Timestamp: now, Text: "rahasia B", MsgType: "text"})

	rawToken := "super-secret-token-for-test"
	sum := sha256.Sum256([]byte(rawToken))
	paused := false

	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		Redactor: privacy.NewRedactor(true, true, nil, 1000),
		WAStatus: stubWAStatus{connected: true},
		AuthMiddleware: NewAuthMiddleware([]config.TokenConfig{
			{
				Name:       "ai-cloud",
				SHA256:     hex.EncodeToString(sum[:]),
				Chats:      []string{"Klien A"},
				MaxAgeDays: 30,
			},
		}),
		AuditEnabled: true,
		PauseChecker: func() bool { return paused },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// Missing token -> 401
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token = %d, want 401", rec.Code)
	}

	// Wrong token -> 401
	req := httptest.NewRequest(http.MethodGet, "/chats", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token = %d, want 401", rec.Code)
	}

	// Valid narrow token accessing Klien A -> 200
	req = httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Klien A with valid token = %d, want 200", rec.Code)
	}

	// Narrow token accessing Klien B -> 404
	req = httptest.NewRequest(http.MethodGet, "/chats/Klien%20B/messages", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("Klien B out of scope = %d, want 404", rec.Code)
	}

	// Verify audit_log recorded the 2 authenticated requests
	var auditCount int
	if err := st.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE token = 'ai-cloud'`).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 2 {
		t.Fatalf("audit_log count = %d, want 2", auditCount)
	}

	// Pause -> 503
	paused = true
	req = httptest.NewRequest(http.MethodGet, "/chats", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused = %d, want 503", rec.Code)
	}
}
