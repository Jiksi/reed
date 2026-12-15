package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Jiksi/reed/internal/mcp"
	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"github.com/Jiksi/reed/internal/wa"
	"go.mau.fi/whatsmeow/types"
)

func TestAdminAPIHotReloadExportAndStreamableMCP(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jidA := "628123456789@s.whatsapp.net"
	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:    jidA,
		Name:   "Klien A",
		Source: "contacts",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:         "m1",
		ChatJID:    jidA,
		SenderName: "Klien A",
		Timestamp:  time.Now().Unix() - 10,
		Text:       "OTP saya 654321 cek https://example.com/doc",
		MsgType:    "text",
		URLs:       `["https://example.com/doc"]`,
	}); err != nil {
		t.Fatal(err)
	}

	filter := privacy.NewFilter("allowlist", false, false, false, nil, nil)
	redactor := privacy.NewRedactor(true, true, []string{"password"}, 1000)
	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}

	mcpHandler := mcp.NewStreamableHTTPHandler(st, redactor, true, func(rCtx context.Context) (string, store.Scope) {
		return TokenNameFromContext(rCtx), ScopeFromContext(rCtx)
	})
	webFS := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><html><body>reed-ui</body></html>")},
	}

	logBuf := wa.NewLogBuffer(50)
	testLog := slog.New(wa.NewTeeHandler(slog.NewTextHandler(&bytes.Buffer{}, nil), logBuf))
	testLog.Info("boot test")

	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		Store:        st,
		Filter:       filter,
		Redactor:     redactor,
		WAStatus:     stubWAStatus{connected: true},
		DynamicAuth:  dynAuth,
		MCPHandler:   mcpHandler,
		LogBuffer:    logBuf,
		WebFS:        webFS,
		AuditEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Embedded SPA serves /
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "reed-ui") {
		t.Fatalf("GET / = %d %q", rec.Code, rec.Body.String())
	}

	// 2. AI GET-only guard still rejects POST /search
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/search?q=otp", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /search = %d, want 405", rec.Code)
	}

	// 3. Cross-origin Admin request blocked with 403
	req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil origin = %d, want 403", rec.Code)
	}

	// 4. Hot-reload whitelist via Admin API updates both SQLite and Filter
	parsedJID, _ := types.ParseJID(jidA)
	if filter.Allowed(ctx, parsedJID) {
		t.Fatal("expected jidA initially disallowed")
	}
	wlBody := `{"updates":[{"jid":"628123456789@s.whatsapp.net","whitelisted":true,"label":"Klien A","max_age_days":90,"download_media":false}]}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/whitelist", strings.NewReader(wlBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/admin/whitelist = %d: %s", rec.Code, rec.Body.String())
	}
	if !filter.Allowed(ctx, parsedJID) {
		t.Fatal("expected jidA allowed immediately after whitelist hot-reload")
	}

	// 5. Create token via Admin API and authenticate with it immediately
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/tokens", strings.NewReader(`{"name":"test-tok","chats":["*"],"max_age_days":90}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/admin/tokens = %d: %s", rec.Code, rec.Body.String())
	}
	var tokResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tokResp); err != nil || tokResp.Token == "" {
		t.Fatalf("invalid token response: %s", rec.Body.String())
	}

	// Verify /chats works with newly created token
	chatReq := httptest.NewRequest(http.MethodGet, "/chats", nil)
	chatReq.Header.Set("Authorization", "Bearer "+tokResp.Token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, chatReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Klien A") {
		t.Fatalf("GET /chats with new token = %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Export in MD & CSV with redaction
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/export?chat=Klien+A&format=md&redact=true", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[REDACTED-OTP]") {
		t.Fatalf("export md redacted = %d: %s", rec.Code, rec.Body.String())
	}

	// 7. Redaction tester
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/redaction/test", strings.NewReader(`{"sample":"OTP 123456"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[REDACTED-OTP]") {
		t.Fatalf("redaction test = %d: %s", rec.Code, rec.Body.String())
	}

	// 8. Streamable HTTP /mcp initialize + tools/list
	initPayload := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`
	mcpReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(initPayload))
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("Accept", "application/json, text/event-stream")
	mcpReq.Header.Set("Authorization", "Bearer "+tokResp.Token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, mcpReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"reed"`) {
		t.Fatalf("POST /mcp initialize = %d: %s", rec.Code, rec.Body.String())
	}

	// 9. Logs endpoint
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/logs", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "boot test") {
		t.Fatalf("GET /api/admin/logs = %d: %s", rec.Code, rec.Body.String())
	}

	// 10. Reset account wipes chats/messages but keeps tokens
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/reset/account", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/admin/reset/account = %d: %s", rec.Code, rec.Body.String())
	}
	if filter.Allowed(ctx, parsedJID) {
		t.Fatal("expected jidA disallowed after reset/account")
	}
	toks, _ := st.ListTokens(ctx)
	if len(toks) != 1 {
		t.Fatalf("expected token kept after reset/account, got %d", len(toks))
	}

	// 11. Reset all requires confirm=RESET, then clears tokens
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/reset/all", strings.NewReader(`{"confirm":"NOPE"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("reset/all bad confirm = %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/reset/all", strings.NewReader(`{"confirm":"RESET"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/admin/reset/all = %d: %s", rec.Code, rec.Body.String())
	}
	toks, _ = st.ListTokens(ctx)
	if len(toks) != 0 {
		t.Fatalf("expected 0 tokens after reset/all, got %d", len(toks))
	}

	// 12. Group auto-whitelist members via PUT /api/admin/whitelist and POST /api/admin/whitelist/group-members
	grpJID := "120363000111@g.us"
	member1 := "628555000111@s.whatsapp.net"
	member2 := "628555000222@s.whatsapp.net"
	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{JID: grpJID, Name: "Grup Tim", IsGroup: true, Source: "groups"})
	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{JID: member1, Name: "Anggota 1", Phone: "628555000111", LastMessageAt: time.Now().Unix(), Source: "contacts"})
	_ = st.ReplaceGroupMembers(ctx, grpJID, []string{member1, member2})

	wlGrp := `{"updates":[{"jid":"120363000111@g.us","whitelisted":true,"label":"Grup Tim","auto_whitelist_members":true}]}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/whitelist", strings.NewReader(wlGrp)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"added_members":2`) {
		t.Fatalf("PUT /api/admin/whitelist group auto members = %d: %s", rec.Code, rec.Body.String())
	}
	m1JID, _ := types.ParseJID(member1)
	m2JID, _ := types.ParseJID(member2)
	if !filter.Allowed(ctx, m1JID) || !filter.Allowed(ctx, m2JID) {
		t.Fatal("expected group members to be immediately allowed by Filter")
	}

	// Explicit group-members endpoint on already-whitelisted group is idempotent (0 newly added)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/whitelist/group-members", strings.NewReader(`{"group_jid":"120363000111@g.us"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total_members":2`) {
		t.Fatalf("POST /api/admin/whitelist/group-members = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminOriginGuardTailscale(t *testing.T) {
	srv, _ := setupTestServer(t, true)
	h := srv.Handler()

	cases := []struct {
		name   string
		origin string
		host   string
		want   int
	}{
		{
			name:   "loopback dev origin allowed",
			origin: "http://localhost:5173",
			host:   "127.0.0.1:8787",
			want:   http.StatusOK,
		},
		{
			name:   "same-origin tailscale ipv4 allowed",
			origin: "http://100.85.82.26:8787",
			host:   "100.85.82.26:8787",
			want:   http.StatusOK,
		},
		{
			name:   "same-origin tailscale magicdns http allowed",
			origin: "http://x01bd-server.tail9ded8b.ts.net:8787",
			host:   "x01bd-server.tail9ded8b.ts.net:8787",
			want:   http.StatusOK,
		},
		{
			name:   "same-origin tailscale magicdns https allowed",
			origin: "https://x01bd-server.tail9ded8b.ts.net",
			host:   "x01bd-server.tail9ded8b.ts.net",
			want:   http.StatusOK,
		},
		{
			name:   "cross-host tailscale origin rejected",
			origin: "http://100.99.99.99:8787",
			host:   "100.85.82.26:8787",
			want:   http.StatusForbidden,
		},
		{
			name:   "cross-port tailscale origin rejected",
			origin: "http://100.85.82.26:9999",
			host:   "100.85.82.26:8787",
			want:   http.StatusForbidden,
		},
		{
			name:   "lan ip origin rejected",
			origin: "http://192.168.1.10:8787",
			host:   "192.168.1.10:8787",
			want:   http.StatusForbidden,
		},
		{
			name:   "external origin rejected",
			origin: "https://evil.example",
			host:   "100.85.82.26:8787",
			want:   http.StatusForbidden,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
			req.Host = tc.host
			req.Header.Set("Origin", tc.origin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("Origin=%q Host=%q -> status %d, want %d (%s)", tc.origin, tc.host, rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
