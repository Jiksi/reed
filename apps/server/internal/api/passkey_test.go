package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mcp"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestAdminPasskeyAuthSessionAndOriginGuard(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	srv, err := NewServer(ServerConfig{
		Listen:           "127.0.0.1:8787",
		PublicURL:        "https://reed.jiksi.xyz",
		RequireAdminAuth: true,
		SessionTTL:       24 * time.Hour,
		Store:            st,
		WAStatus:         stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Unauthenticated /api/admin/overview -> 401
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth GET /api/admin/overview = %d, want 401", rec.Code)
	}

	// 2. /api/admin/auth/status -> auth_required: true, authenticated: false
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/auth/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/auth/status = %d, want 200", rec.Code)
	}
	var statusResp struct {
		AuthRequired  bool `json:"auth_required"`
		Authenticated bool `json:"authenticated"`
		PasskeyCount  int  `json:"passkey_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &statusResp); err != nil {
		t.Fatal(err)
	}
	if !statusResp.AuthRequired || statusResp.Authenticated || statusResp.PasskeyCount != 0 {
		t.Fatalf("unexpected auth status: %+v", statusResp)
	}

	// 3. Invite lifecycle: valid check, atomic single-use consume, expired invite rejected
	rawInvite, inviteHash, err := generateSecretToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAdminInvite(ctx, inviteHash, "laptop", 15*time.Minute); err != nil {
		t.Fatal(err)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/auth/invite/"+rawInvite, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET valid invite = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}

	ok, err := st.ConsumeAdminInvite(ctx, inviteHash)
	if err != nil || !ok {
		t.Fatalf("first ConsumeAdminInvite = (%v, %v), want (true, nil)", ok, err)
	}
	ok2, err := st.ConsumeAdminInvite(ctx, inviteHash)
	if err != nil || ok2 {
		t.Fatalf("second ConsumeAdminInvite = (%v, %v), want (false, nil)", ok2, err)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/auth/invite/"+rawInvite, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET consumed invite = %d, want 404", rec.Code)
	}

	_, expiredHash, _ := generateSecretToken()
	if _, err := st.CreateAdminInvite(ctx, expiredHash, "expired", -1*time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, validExpired, err := st.GetValidAdminInvite(ctx, expiredHash); err != nil || validExpired {
		t.Fatalf("expired invite valid=%v err=%v, want false", validExpired, err)
	}

	// 4. Passkey seeding + session cookie auth + last passkey protection + logout
	if _, err := st.CreatePasskey(ctx, "pk-1", "Laptop", `{"id":"cGstMQ=="}`); err != nil {
		t.Fatal(err)
	}
	rawSess, sessHash, err := generateSecretToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateAdminSession(ctx, sessHash, "pk-1", "test-ua", "127.0.0.1", time.Hour); err != nil {
		t.Fatal(err)
	}
	sessCookie := &http.Cookie{Name: sessionCookieName, Value: rawSess}

	// PublicURL Origin allowed when Host matches reed.jiksi.xyz
	req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.Host = "reed.jiksi.xyz"
	req.Header.Set("Origin", "https://reed.jiksi.xyz")
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated GET /api/admin/overview with PublicURL = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}

	// Proxied from loopback with X-Forwarded-Host: reed.jiksi.xyz -> allowed
	req = httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Host = "127.0.0.1:8787"
	req.Header.Set("X-Forwarded-Host", "reed.jiksi.xyz")
	req.Header.Set("Origin", "https://reed.jiksi.xyz")
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("proxied loopback GET /api/admin/overview with X-Forwarded-Host = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}

	// Untrusted non-loopback X-Forwarded-Host -> rejected
	req = httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.RemoteAddr = "198.51.100.10:54321"
	req.Host = "127.0.0.1:8787"
	req.Header.Set("X-Forwarded-Host", "reed.jiksi.xyz")
	req.Header.Set("Origin", "https://reed.jiksi.xyz")
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("untrusted non-loopback X-Forwarded-Host = %d, want 403 (%s)", rec.Code, rec.Body.String())
	}

	// Evil origin rejected even with valid cookie
	req = httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.Host = "reed.jiksi.xyz"
	req.Header.Set("Origin", "https://evil.example")
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil origin = %d, want 403", rec.Code)
	}

	// List passkeys shows current passkey
	req = httptest.NewRequest(http.MethodGet, "/api/admin/passkeys", nil)
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"is_current":true`)) {
		t.Fatalf("GET /api/admin/passkeys = %d: %s", rec.Code, rec.Body.String())
	}

	// Cannot delete last remaining passkey
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/passkeys/pk-1", nil)
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE last passkey = %d, want 400", rec.Code)
	}

	// Add second passkey -> can delete pk-1
	if _, err := st.CreatePasskey(ctx, "pk-2", "Phone", `{"id":"cGstMg=="}`); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/admin/passkeys/pk-1", nil)
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE pk-1 with 2 passkeys = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}

	// Logout invalidates session
	req = httptest.NewRequest(http.MethodPost, "/api/admin/auth/logout", nil)
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/admin/auth/logout = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.AddCookie(sessCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/admin/overview after logout = %d, want 401", rec.Code)
	}
}

func TestMCPEndpointAuthAndIPRateLimit(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	rawTok := "mcp-secret-token"
	sum := sha256.Sum256([]byte(rawTok))
	if _, err := st.CreateToken(ctx, "remote-ai", hex.EncodeToString(sum[:]), []string{"*"}, 30); err != nil {
		t.Fatal(err)
	}
	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	redactor := privacy.NewRedactor(true, true, nil, 1000)
	mcpHandler := mcp.NewStreamableHTTPHandler(st, redactor, true, func(rCtx context.Context) (string, store.Scope) {
		return TokenNameFromContext(rCtx), ScopeFromContext(rCtx)
	})

	srv, err := NewServer(ServerConfig{
		Listen:         "127.0.0.1:8787",
		PublicURL:      "https://reed.jiksi.xyz",
		RateLimitPerMn: 2,
		Store:          st,
		DynamicAuth:    dynAuth,
		MCPHandler:     mcpHandler,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	initPayload := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`

	// Request 1: missing Bearer token -> 401
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(initPayload))
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth POST /mcp = %d, want 401", rec.Code)
	}

	// Request 2: invalid Bearer token -> 401
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(initPayload))
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer wrong-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token POST /mcp = %d, want 401", rec.Code)
	}

	// Request 3 from same IP (even with different header) -> 429 rate limited
	req = httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(initPayload))
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+rawTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd POST /mcp from same IP = %d, want 429", rec.Code)
	}
}
