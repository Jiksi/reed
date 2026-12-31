package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mcp"
	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/Jiksi/reed/apps/server/internal/wa"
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
		AuditEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET / = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /app/ = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/search?q=otp", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /search = %d, want 405", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil origin = %d, want 403", rec.Code)
	}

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

	chatReq := httptest.NewRequest(http.MethodGet, "/chats", nil)
	chatReq.Header.Set("Authorization", "Bearer "+tokResp.Token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, chatReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Klien A") {
		t.Fatalf("GET /chats with new token = %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/export?chat=Klien+A&format=md&redact=true", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[REDACTED-OTP]") {
		t.Fatalf("export md redacted = %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/redaction/test", strings.NewReader(`{"sample":"OTP 123456"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[REDACTED-OTP]") {
		t.Fatalf("redaction test = %d: %s", rec.Code, rec.Body.String())
	}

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

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/logs", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "boot test") {
		t.Fatalf("GET /api/admin/logs = %d: %s", rec.Code, rec.Body.String())
	}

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

func TestConnectorsAdminAndMediaMCP(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	crateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "s3_connected": true, "buckets": 1})
			return
		}
		if r.Header.Get("Authorization") != "Bearer crt_secret_token_1234" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/buckets":
			_ = json.NewEncoder(w).Encode(map[string]any{"buckets": []map[string]any{{"name": "reed-media"}}})
		case r.URL.Path == "/api/v1/presign" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"url":             "http://127.0.0.1:3900/reed-media/chat_a/VID1.mp4?sig=ok",
				"method":          "GET",
				"expires_seconds": 900,
			})
		case r.URL.Path == "/api/v1/objects/reed-media/chat_a/IMG1.jpg" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("fake-jpeg-bytes"))
		case r.URL.Path == "/api/v1/objects/reed-media/chat_a/VID1.mp4" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("fake-mp4-bytes"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer crateSrv.Close()

	jidAllowed := "628111222333@s.whatsapp.net"
	jidBlocked := "628999888777@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jidAllowed, Label: "Klien A"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jidBlocked, Label: "Rahasia"}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "IMG1",
		ChatJID:        jidAllowed,
		SenderName:     "Klien A",
		Timestamp:      now - 20,
		Text:           "ini foto",
		MsgType:        "image",
		MediaMimetype:  "image/jpeg",
		MediaSize:      15,
		MediaLocalPath: "crate://reed-media/chat_a/IMG1.jpg",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "VID1",
		ChatJID:        jidAllowed,
		SenderName:     "Klien A",
		Timestamp:      now - 10,
		Text:           "ini video",
		MsgType:        "video",
		MediaFilename:  "clip.mp4",
		MediaMimetype:  "video/mp4",
		MediaSize:      14,
		MediaLocalPath: "crate://reed-media/chat_a/VID1.mp4",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "SECRET1",
		ChatJID:        jidBlocked,
		SenderName:     "Rahasia",
		Timestamp:      now - 5,
		MsgType:        "image",
		MediaMimetype:  "image/jpeg",
		MediaSize:      10,
		MediaLocalPath: "crate://reed-media/chat_b/SECRET1.jpg",
	}); err != nil {
		t.Fatal(err)
	}

	rawTok := "scoped-ai-token"
	sum := sha256.Sum256([]byte(rawTok))
	if _, err := st.CreateToken(ctx, "ai-scoped", hex.EncodeToString(sum[:]), []string{"Klien A"}, 30); err != nil {
		t.Fatal(err)
	}

	mediaStore := mediastore.NewManager(t.TempDir(), store.DefaultCrateConnectorConfig())
	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	redactor := privacy.NewRedactor(true, true, nil, 1000)
	mcpHandler := mcp.NewStreamableHTTPHandler(st, redactor, true, func(rCtx context.Context) (string, store.Scope) {
		return TokenNameFromContext(rCtx), ScopeFromContext(rCtx)
	}, mcp.WithMediaStore(mediaStore))

	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		Store:        st,
		Redactor:     redactor,
		WAStatus:     stubWAStatus{connected: true},
		DynamicAuth:  dynAuth,
		MCPHandler:   mcpHandler,
		MediaStore:   mediaStore,
		AuditEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	putBody := `{"enabled":true,"base_url":"` + crateSrv.URL + `","bucket":"reed-media","token":"crt_secret_token_1234","media_types":["image","video"]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/connectors/crate", strings.NewReader(putBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/admin/connectors/crate = %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "crt_secret_token_1234") {
		t.Fatalf("raw Crate token leaked in response: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"active_backend":"crate"`) || !strings.Contains(rec.Body.String(), `"has_token":true`) {
		t.Fatalf("unexpected connector response: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/connectors/crate/test", strings.NewReader(`{"base_url":"`+crateSrv.URL+`","bucket":"reed-media"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("POST /api/admin/connectors/crate/test = %d: %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages/IMG1/media", nil)
	req.Header.Set("Authorization", "Bearer "+rawTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "fake-jpeg-bytes" {
		t.Fatalf("GET media bytes = %d %q", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages/VID1/media?meta=1", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("Authorization", "Bearer "+rawTok)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "reed.example.ts.net")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET media meta = %d: %s", rec.Code, rec.Body.String())
	}
	var metaResp struct {
		DownloadURL string `json:"download_url"`
		ExpiresSec  int    `json:"download_url_expires_seconds"`
		StorageKey  string `json:"storage_key"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &metaResp); err != nil {
		t.Fatalf("decode media meta: %v", err)
	}
	if !strings.HasPrefix(metaResp.DownloadURL, "https://reed.example.ts.net/mcp/media/dl/") || metaResp.ExpiresSec != 900 || metaResp.StorageKey != "chat_a/VID1.mp4" {
		t.Fatalf("unexpected media meta payload: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "127.0.0.1:3900") {
		t.Fatalf("download_url must not expose internal S3 endpoint: %s", rec.Body.String())
	}

	dlPath := strings.TrimPrefix(metaResp.DownloadURL, "https://reed.example.ts.net")
	dlRec := httptest.NewRecorder()
	h.ServeHTTP(dlRec, httptest.NewRequest(http.MethodGet, dlPath, nil))
	if dlRec.Code != http.StatusOK || dlRec.Body.String() != "fake-mp4-bytes" {
		t.Fatalf("GET signed media download = %d %q", dlRec.Code, dlRec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/chats/Rahasia/messages/SECRET1/media", nil)
	req.Header.Set("Authorization", "Bearer "+rawTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for out-of-scope chat media, got %d", rec.Code)
	}

	initPayload := `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`
	initReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(initPayload))
	initReq.Header.Set("Authorization", "Bearer "+rawTok)
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initRec := httptest.NewRecorder()
	h.ServeHTTP(initRec, initReq)
	if initRec.Code != http.StatusOK {
		t.Fatalf("MCP initialize HTTP %d: %s", initRec.Code, initRec.Body.String())
	}
	sessionID := initRec.Header().Get("Mcp-Session-Id")

	callMCP := func(id int, tool string, args map[string]any) map[string]any {
		payload, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      tool,
				"arguments": args,
			},
		})
		r := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(payload))
		r.RemoteAddr = "127.0.0.1:54321"
		r.Header.Set("Authorization", "Bearer "+rawTok)
		r.Header.Set("X-Forwarded-Proto", "https")
		r.Header.Set("X-Forwarded-Host", "reed.example.ts.net")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		if sessionID != "" {
			r.Header.Set("Mcp-Session-Id", sessionID)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("MCP %s HTTP %d: %s", tool, w.Code, w.Body.String())
		}
		raw := strings.TrimSpace(w.Body.String())
		for _, line := range strings.Split(raw, "\n") {
			if strings.HasPrefix(line, "data:") {
				raw = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				break
			}
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal MCP response: %v (%s)", err, w.Body.String())
		}
		return out
	}

	imgRes := callMCP(1, "get_message_media", map[string]any{"chat": "Klien A", "message_id": "IMG1"})
	imgResult := imgRes["result"].(map[string]any)
	imgContent := imgResult["content"].([]any)
	foundImage := false
	for _, item := range imgContent {
		m := item.(map[string]any)
		if m["type"] == "image" && m["mimeType"] == "image/jpeg" {
			foundImage = true
		}
	}
	if !foundImage {
		t.Fatalf("expected MCP image content for IMG1, got %+v", imgResult)
	}

	vidRes := callMCP(2, "get_message_media", map[string]any{"chat": "Klien A", "message_id": "VID1"})
	vidResult := vidRes["result"].(map[string]any)
	vidText := vidResult["content"].([]any)[0].(map[string]any)["text"].(string)
	var mcpVidMeta struct {
		DownloadURL string `json:"download_url"`
		StorageKey  string `json:"storage_key"`
	}
	if err := json.Unmarshal([]byte(vidText), &mcpVidMeta); err != nil {
		t.Fatalf("decode MCP VID1 metadata: %v (%s)", err, vidText)
	}
	if !strings.HasPrefix(mcpVidMeta.DownloadURL, "https://reed.example.ts.net/mcp/media/dl/") || mcpVidMeta.StorageKey != "chat_a/VID1.mp4" {
		t.Fatalf("expected signed reed URL & crate key for VID1, got %s", vidText)
	}
	if strings.Contains(vidText, "127.0.0.1:3900") {
		t.Fatalf("MCP VID1 metadata must not leak loopback S3 URL: %s", vidText)
	}
	mcpDLPath := strings.TrimPrefix(mcpVidMeta.DownloadURL, "https://reed.example.ts.net")
	mcpDLRec := httptest.NewRecorder()
	h.ServeHTTP(mcpDLRec, httptest.NewRequest(http.MethodGet, mcpDLPath, nil))
	if mcpDLRec.Code != http.StatusOK || mcpDLRec.Body.String() != "fake-mp4-bytes" {
		t.Fatalf("GET MCP signed download = %d %q", mcpDLRec.Code, mcpDLRec.Body.String())
	}
}

func TestAdminGzipAndSSEBypass(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:    "628111111111@s.whatsapp.net",
		Name:   "Gzip Test",
		Source: "contacts",
	}); err != nil {
		t.Fatal(err)
	}

	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		WAStatus: stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/admin/directory", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/directory = %d", rec.Code)
	}
	if ce := rec.Header().Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("expected Content-Encoding: gzip, got %q", ce)
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gr.Close()
	raw, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("read gzipped body: %v", err)
	}
	if !strings.Contains(string(raw), `"entries"`) {
		t.Fatalf("unexpected decompressed JSON: %s", string(raw))
	}

	// SSE must NOT be gzip-compressed so events flush immediately
	sseCtx, cancel := context.WithCancel(ctx)
	cancel()
	sseReq := httptest.NewRequest(http.MethodGet, "/api/admin/events", nil).WithContext(sseCtx)
	sseReq.Header.Set("Accept-Encoding", "gzip")
	sseRec := httptest.NewRecorder()
	h.ServeHTTP(sseRec, sseReq)
	if sseRec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/events = %d", sseRec.Code)
	}
	if ce := sseRec.Header().Get("Content-Encoding"); ce == "gzip" {
		t.Fatalf("SSE endpoint must not be gzipped, got Content-Encoding=%q", ce)
	}
	if !strings.Contains(sseRec.Body.String(), "event: wa_status") {
		t.Fatalf("expected immediate wa_status SSE event, got %q", sseRec.Body.String())
	}
}

func TestAdminDirectoryPagination(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	now := time.Now().Unix()
	entries := []store.DirectoryEntry{
		{JID: "120363001@g.us", Name: "Alpha Group", IsGroup: true, LastMessageAt: now - 10, AnchorMsgID: "a1", AnchorTS: now, Source: "groups"},
		{JID: "120363002@g.us", Name: "Beta Group", IsGroup: true, LastMessageAt: now - 20, Source: "groups"},
		{JID: "628111111111@s.whatsapp.net", Name: "Charlie DM", IsGroup: false, LastMessageAt: now - 30, Source: "history_sync"},
		{JID: "628222222222@s.whatsapp.net", Name: "Delta DM", IsGroup: false, LastMessageAt: now - 40, Source: "history_sync"},
	}
	for _, e := range entries {
		if err := st.UpsertDirectoryChat(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.BatchUpdateWhitelist(ctx, []store.WhitelistUpdate{
		{JID: "120363001@g.us", Whitelisted: true, Label: "Alpha Group"},
		{JID: "628111111111@s.whatsapp.net", Whitelisted: true, Label: "Charlie DM"},
	}); err != nil {
		t.Fatal(err)
	}

	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		WAStatus: stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	type dirResp struct {
		Count   int                    `json:"count"`
		Total   int                    `json:"total"`
		Limit   int                    `json:"limit"`
		Offset  int                    `json:"offset"`
		Counts  store.DirectoryCounts  `json:"counts"`
		Entries []store.DirectoryEntry `json:"entries"`
	}

	// Page 1 (limit=2, offset=0) -> 2 whitelisted entries sorted first
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?limit=2&offset=0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET page 1 = %d: %s", rec.Code, rec.Body.String())
	}
	var p1 dirResp
	if err := json.Unmarshal(rec.Body.Bytes(), &p1); err != nil {
		t.Fatal(err)
	}
	if p1.Count != 2 || p1.Total != 4 || p1.Counts.All != 4 || p1.Counts.Whitelisted != 2 || p1.Counts.Group != 2 || p1.Counts.DM != 2 || p1.Counts.Gap != 1 || p1.Counts.Syncable != 1 {
		t.Fatalf("unexpected page 1 metadata: %+v", p1)
	}
	if !p1.Entries[0].Whitelisted || !p1.Entries[1].Whitelisted {
		t.Fatalf("expected whitelisted entries first on page 1, got %+v", p1.Entries)
	}

	// Page 2 (limit=2, offset=2) -> remaining 2 unlisted entries, no overlap
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?limit=2&offset=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET page 2 = %d: %s", rec.Code, rec.Body.String())
	}
	var p2 dirResp
	if err := json.Unmarshal(rec.Body.Bytes(), &p2); err != nil {
		t.Fatal(err)
	}
	if p2.Count != 2 || p2.Total != 4 {
		t.Fatalf("unexpected page 2 metadata: %+v", p2)
	}
	if p2.Entries[0].JID == p1.Entries[0].JID || p2.Entries[0].JID == p1.Entries[1].JID {
		t.Fatalf("duplicate entry across pages: %s", p2.Entries[0].JID)
	}

	// Filter by type=group & q=beta while preserving global tab counts
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?type=group&q=beta&limit=10&offset=0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtered page = %d: %s", rec.Code, rec.Body.String())
	}
	var pFiltered dirResp
	if err := json.Unmarshal(rec.Body.Bytes(), &pFiltered); err != nil {
		t.Fatal(err)
	}
	if pFiltered.Count != 1 || pFiltered.Total != 1 || pFiltered.Entries[0].JID != "120363002@g.us" {
		t.Fatalf("unexpected filtered result: %+v", pFiltered)
	}
	if pFiltered.Counts.All != 4 || pFiltered.Counts.Group != 2 || pFiltered.Counts.DM != 2 {
		t.Fatalf("expected global counts preserved on filtered query, got %+v", pFiltered.Counts)
	}

	// Unpaginated request still works as before
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET unpaginated = %d: %s", rec.Code, rec.Body.String())
	}
	var pAll dirResp
	if err := json.Unmarshal(rec.Body.Bytes(), &pAll); err != nil {
		t.Fatal(err)
	}
	if pAll.Count != 4 || len(pAll.Entries) != 4 {
		t.Fatalf("expected 4 unpaginated entries, got %+v", pAll)
	}
}

func TestAdminDirectoryExcludesUnchattedGroupMembers(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	filter := privacy.NewFilter("allowlist", false, false, false, nil, nil)
	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		Filter:   filter,
		WAStatus: stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	now := time.Now().Unix()
	grpJID := "120363777000@g.us"
	unchattedMember := "628777000111@s.whatsapp.net"
	chattedMember := "628777000222@s.whatsapp.net"
	emptyHistDM := "628777000333@s.whatsapp.net"

	for _, e := range []store.DirectoryEntry{
		{JID: grpJID, Name: "Grup Proyek", IsGroup: true, Source: "groups"},
		{JID: unchattedMember, Name: "Tanpa DM", Phone: "628777000111", Source: "group_member"},
		{JID: chattedMember, Name: "Pernah DM", Phone: "628777000222", LastMessageAt: now, Source: "group_member"},
		{JID: emptyHistDM, Name: "History Kosong", Phone: "628777000333", Source: "history_sync"},
	} {
		if err := st.UpsertDirectoryChat(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.ReplaceGroupMembers(ctx, grpJID, []string{unchattedMember, chattedMember}); err != nil {
		t.Fatal(err)
	}

	type dirResp struct {
		Count   int                    `json:"count"`
		Total   int                    `json:"total"`
		Counts  store.DirectoryCounts  `json:"counts"`
		Entries []store.DirectoryEntry `json:"entries"`
	}
	fetchDMs := func() dirResp {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?type=dm&limit=20&offset=0", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET dm directory = %d: %s", rec.Code, rec.Body.String())
		}
		var out dirResp
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Before whitelisting: only chattedMember appears in DMs
	before := fetchDMs()
	if before.Total != 1 || before.Entries[0].JID != chattedMember || before.Counts.DM != 1 {
		t.Fatalf("before whitelist: expected only %s, got %+v", chattedMember, before)
	}

	// Whitelist group members: unchattedMember becomes visible because it is explicitly whitelisted
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/whitelist/group-members", strings.NewReader(`{"group_jid":"`+grpJID+`"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST whitelist/group-members = %d: %s", rec.Code, rec.Body.String())
	}
	afterWL := fetchDMs()
	if afterWL.Total != 2 || afterWL.Counts.DM != 2 {
		t.Fatalf("after whitelist/group-members: expected 2 DMs, got %+v", afterWL)
	}

	// Un-whitelist unchattedMember: it disappears again while chattedMember remains
	unwlBody := `{"updates":[{"jid":"` + unchattedMember + `","whitelisted":false}]}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/whitelist", strings.NewReader(unwlBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT unwhitelist = %d: %s", rec.Code, rec.Body.String())
	}
	afterUnWL := fetchDMs()
	if afterUnWL.Total != 1 || afterUnWL.Entries[0].JID != chattedMember || afterUnWL.Counts.DM != 1 {
		t.Fatalf("after unwhitelist: expected only %s, got %+v", chattedMember, afterUnWL)
	}
}

func TestAdminMessageContextEndpoint(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	acc2, err := st.CreateAccount(ctx, "Work", "blue")
	if err != nil {
		t.Fatal(err)
	}
	jid := "628111222333@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: store.DefaultAccountID, JID: jid, Label: "Project Chat", MaxAgeDays: 90}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: acc2.ID, JID: jid, Label: "Project Chat", MaxAgeDays: 90}); err != nil {
		t.Fatal(err)
	}

	base := time.Now().Add(-5 * time.Minute).Unix()
	for i := 1; i <= 7; i++ {
		text := "regular message"
		if i == 4 {
			text = "OTP code 123456 for invoice"
		}
		if err := st.SaveMessage(ctx, store.MessageRecord{
			AccountID:  store.DefaultAccountID,
			ID:         "m" + string(rune('0'+i)),
			ChatJID:    jid,
			SenderName: "Alice",
			Timestamp:  base + int64(i),
			Text:       text,
			MsgType:    "text",
		}); err != nil {
			t.Fatal(err)
		}
	}

	redactor := privacy.NewRedactor(true, true, nil, 1000)
	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		Redactor: redactor,
		WAStatus: stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// Missing required params -> 400
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing message_id = %d, want 400", rec.Code)
	}

	// Negative before -> 400
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat&account=default&message_id=m4&before=-1", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("negative before = %d, want 400", rec.Code)
	}

	// Ambiguous chat across two accounts without account param -> 409
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat&message_id=m4", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("ambiguous chat = %d, want 409: %s", rec.Code, rec.Body.String())
	}

	// Missing message -> 404
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat&account=default&message_id=nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing message = %d, want 404", rec.Code)
	}

	// Valid context window -> 200 with has_older, has_newer, chronological messages, and redaction
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat&account=default&message_id=m4&before=2&after=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid context = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Chat      string         `json:"chat"`
		MessageID string         `json:"message_id"`
		Count     int            `json:"count"`
		HasOlder  bool           `json:"has_older"`
		HasNewer  bool           `json:"has_newer"`
		Messages  []adminMessage `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.MessageID != "m4" || resp.Count != 5 || !resp.HasOlder || !resp.HasNewer {
		t.Fatalf("unexpected metadata: %+v", resp)
	}
	wantIDs := []string{"m2", "m3", "m4", "m5", "m6"}
	for i, id := range wantIDs {
		if resp.Messages[i].ID != id {
			t.Fatalf("messages[%d].ID = %q, want %q", i, resp.Messages[i].ID, id)
		}
	}
	if !resp.Messages[2].IsRedacted || !strings.Contains(resp.Messages[2].RedactedText, "[REDACTED-OTP]") {
		t.Fatalf("expected target message to include redacted_text, got %+v", resp.Messages[2])
	}

	// Admin auth required -> 401 when unauthenticated
	authSrv, err := NewServer(ServerConfig{
		Listen:           "127.0.0.1:8787",
		RequireAdminAuth: true,
		Store:            st,
		Redactor:         redactor,
		WAStatus:         stubWAStatus{connected: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	authSrv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages/context?chat=Project+Chat&account=default&message_id=m4", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated context = %d, want 401", rec.Code)
	}
}
