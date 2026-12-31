package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mcp"
	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestSignedMediaDownloadsLocalAndCrate(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	var presignCalls atomic.Int32
	crateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer crt_test_tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/presign":
			presignCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"url": "http://127.0.0.1:3900/reed-media/should-not-use"})
		case r.URL.Path == "/api/v1/objects/reed-media/default/chat_a/sheet.xlsx" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			_, _ = w.Write([]byte("crate-xlsx-binary-content"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer crateSrv.Close()

	localDir := t.TempDir()
	pdfRelPath := "default/chat_a/report.pdf"
	pdfAbs := filepath.Join(localDir, filepath.FromSlash(pdfRelPath))
	if err := os.MkdirAll(filepath.Dir(pdfAbs), 0o700); err != nil {
		t.Fatal(err)
	}
	pdfBytes := []byte("%PDF-1.4 synthetic test pdf payload")
	if err := os.WriteFile(pdfAbs, pdfBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	jidAllowed := "628111111111@s.whatsapp.net"
	jidBlocked := "628999999999@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jidAllowed, Label: "Client A"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jidBlocked, Label: "Private Chat"}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	for _, msg := range []store.MessageRecord{
		{
			ID:             "PDF1",
			ChatJID:        jidAllowed,
			SenderName:     "Client A",
			Timestamp:      now - 30,
			MsgType:        "document",
			MediaFilename:  "quarterly-report.pdf",
			MediaMimetype:  "application/pdf",
			MediaSize:      int64(len(pdfBytes)),
			MediaLocalPath: pdfRelPath,
		},
		{
			ID:             "XLSX1",
			ChatJID:        jidAllowed,
			SenderName:     "Client A",
			Timestamp:      now - 20,
			MsgType:        "document",
			MediaFilename:  "budget.xlsx",
			MediaMimetype:  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			MediaSize:      25,
			MediaLocalPath: "crate://reed-media/default/chat_a/sheet.xlsx",
		},
		{
			ID:             "SECRET1",
			ChatJID:        jidBlocked,
			SenderName:     "Private",
			Timestamp:      now - 10,
			MsgType:        "document",
			MediaFilename:  "secret.pdf",
			MediaMimetype:  "application/pdf",
			MediaSize:      int64(len(pdfBytes)),
			MediaLocalPath: pdfRelPath,
		},
	} {
		if err := st.SaveMessage(ctx, msg); err != nil {
			t.Fatal(err)
		}
	}

	rawTok := "tok-client-a-only"
	sum := sha256.Sum256([]byte(rawTok))
	if _, err := st.CreateToken(ctx, "ai-client-a", hex.EncodeToString(sum[:]), []string{"Client A"}, 30); err != nil {
		t.Fatal(err)
	}
	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}

	mediaStore := mediastore.NewManager(localDir, store.CrateConnectorConfig{
		Enabled: true,
		BaseURL: crateSrv.URL,
		Bucket:  "reed-media",
		Token:   "crt_test_tok",
	})

	fakeNow := time.Unix(1_800_000_000, 0)
	signer, err := mediastore.NewDownloadSigner([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	signer.WithNowFunc(func() time.Time { return fakeNow })

	var paused atomic.Bool
	redactor := privacy.NewRedactor(true, true, nil, 1000)
	mcpHandler := mcp.NewStreamableHTTPHandler(st, redactor, true, func(rCtx context.Context) (string, store.Scope) {
		return TokenNameFromContext(rCtx), ScopeFromContext(rCtx)
	}, mcp.WithMediaStore(mediaStore))

	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		PublicURL:    "https://fallback.example.com",
		Store:        st,
		Redactor:     redactor,
		WAStatus:     stubWAStatus{connected: true},
		DynamicAuth:  dynAuth,
		MCPHandler:   mcpHandler,
		MediaStore:   mediaStore,
		MediaSigner:  signer,
		AuditEnabled: true,
		PauseChecker: func() bool { return paused.Load() },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Local PDF via REST ?meta=1 behind loopback reverse proxy gets X-Forwarded origin.
	req := httptest.NewRequest(http.MethodGet, "/chats/Client%20A/messages/PDF1/media?meta=1", nil)
	req.RemoteAddr = "127.0.0.1:45678"
	req.Header.Set("Authorization", "Bearer "+rawTok)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "reed.tailnet.ts.net")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET PDF1 meta = %d: %s", rec.Code, rec.Body.String())
	}
	var pdfMeta struct {
		Storage     string `json:"storage"`
		DownloadURL string `json:"download_url"`
		ExpiresSec  int    `json:"download_url_expires_seconds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pdfMeta); err != nil {
		t.Fatal(err)
	}
	if pdfMeta.Storage != "local" || pdfMeta.ExpiresSec != 900 || !strings.HasPrefix(pdfMeta.DownloadURL, "https://reed.tailnet.ts.net/mcp/media/dl/") {
		t.Fatalf("unexpected local PDF meta: %+v", pdfMeta)
	}

	parsedPDFURL, err := url.Parse(pdfMeta.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}
	pdfToken := strings.TrimPrefix(parsedPDFURL.Path, "/mcp/media/dl/")

	// 2. GET /mcp/media/dl/{token} (and legacy alias /media/dl/{token}) stream local PDF without Bearer auth, bypass gzip, set security headers.
	dlReq := httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil)
	dlReq.Header.Set("Accept-Encoding", "gzip")
	dlRec := httptest.NewRecorder()
	h.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("GET local signed media = %d: %s", dlRec.Code, dlRec.Body.String())
	}
	if !bytes.Equal(dlRec.Body.Bytes(), pdfBytes) {
		t.Fatalf("downloaded PDF bytes mismatch: got %q", dlRec.Body.String())
	}
	if dlRec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no gzip Content-Encoding on /mcp/media/dl/, got %q", dlRec.Header().Get("Content-Encoding"))
	}
	if dlRec.Header().Get("X-Reed-Media-Storage") != "local" ||
		dlRec.Header().Get("Cache-Control") != "private, no-store" ||
		dlRec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(dlRec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("unexpected headers: %+v", dlRec.Header())
	}

	aliasRec := httptest.NewRecorder()
	h.ServeHTTP(aliasRec, httptest.NewRequest(http.MethodGet, "/media/dl/"+pdfToken, nil))
	if aliasRec.Code != http.StatusOK || !bytes.Equal(aliasRec.Body.Bytes(), pdfBytes) {
		t.Fatalf("GET legacy /media/dl/{token} alias = %d %q", aliasRec.Code, aliasRec.Body.String())
	}

	// 3. Audit log recorded both /mcp/media/dl/{token} and /media/dl/{token} downloads under mcp:download_media with chat label params and without leaking the raw signed token.
	audits, _, err := st.ListAuditLogs(ctx, "", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	downloadAudits := 0
	for _, entry := range audits {
		if entry.Endpoint == "mcp:download_media" &&
			entry.Token == "ai-client-a" &&
			entry.Params == "chat=Client A&id=PDF1" &&
			entry.Status == http.StatusOK &&
			entry.NResults == 1 {
			downloadAudits++
		}
		if strings.Contains(entry.Endpoint, pdfToken) || strings.Contains(entry.Params, pdfToken) {
			t.Fatalf("raw signed token leaked into audit log entry: %+v", entry)
		}
	}
	if downloadAudits != 2 {
		t.Fatalf("expected 2 normalized mcp:download_media audit log entries for /mcp/media/dl/ and /media/dl/, got %d (%+v)", downloadAudits, audits)
	}

	// 4. Crate XLSX via Streamable HTTP MCP returns signed reed URL (never calling Crate /api/v1/presign).
	initPayload := `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`
	initReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(initPayload))
	initReq.RemoteAddr = "127.0.0.1:45678"
	initReq.Header.Set("Authorization", "Bearer "+rawTok)
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initRec := httptest.NewRecorder()
	h.ServeHTTP(initRec, initReq)
	if initRec.Code != http.StatusOK {
		t.Fatalf("MCP init = %d: %s", initRec.Code, initRec.Body.String())
	}
	sessionID := initRec.Header().Get("Mcp-Session-Id")

	callPayload := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_message_media","arguments":{"chat":"Client A","message_id":"XLSX1"}}}`
	callReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(callPayload))
	callReq.RemoteAddr = "127.0.0.1:45678"
	callReq.Header.Set("Authorization", "Bearer "+rawTok)
	callReq.Header.Set("X-Forwarded-Proto", "https")
	callReq.Header.Set("X-Forwarded-Host", "mcp.tailnet.ts.net")
	callReq.Header.Set("Content-Type", "application/json")
	callReq.Header.Set("Accept", "application/json, text/event-stream")
	if sessionID != "" {
		callReq.Header.Set("Mcp-Session-Id", sessionID)
	}
	callRec := httptest.NewRecorder()
	h.ServeHTTP(callRec, callReq)
	if callRec.Code != http.StatusOK {
		t.Fatalf("MCP get_message_media = %d: %s", callRec.Code, callRec.Body.String())
	}
	rawBody := strings.TrimSpace(callRec.Body.String())
	for _, line := range strings.Split(rawBody, "\n") {
		if strings.HasPrefix(line, "data:") {
			rawBody = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			break
		}
	}
	var rpcResp struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(rawBody), &rpcResp); err != nil {
		t.Fatalf("unmarshal MCP response: %v (%s)", err, rawBody)
	}
	var xlsxMeta struct {
		Storage     string `json:"storage"`
		DownloadURL string `json:"download_url"`
		ExpiresSec  int    `json:"download_url_expires_seconds"`
	}
	if err := json.Unmarshal([]byte(rpcResp.Result.Content[0].Text), &xlsxMeta); err != nil {
		t.Fatalf("unmarshal XLSX meta: %v", err)
	}
	if xlsxMeta.Storage != "crate" || xlsxMeta.ExpiresSec != 900 || !strings.HasPrefix(xlsxMeta.DownloadURL, "https://mcp.tailnet.ts.net/mcp/media/dl/") {
		t.Fatalf("unexpected MCP XLSX meta: %+v", xlsxMeta)
	}
	if presignCalls.Load() != 0 {
		t.Fatalf("expected 0 Crate presign calls, got %d", presignCalls.Load())
	}

	parsedXLSXURL, _ := url.Parse(xlsxMeta.DownloadURL)
	xlsxRec := httptest.NewRecorder()
	h.ServeHTTP(xlsxRec, httptest.NewRequest(http.MethodGet, parsedXLSXURL.Path, nil))
	if xlsxRec.Code != http.StatusOK || xlsxRec.Body.String() != "crate-xlsx-binary-content" {
		t.Fatalf("GET crate signed media = %d %q", xlsxRec.Code, xlsxRec.Body.String())
	}
	if xlsxRec.Header().Get("X-Reed-Media-Storage") != "crate" {
		t.Fatalf("expected crate storage header, got %q", xlsxRec.Header().Get("X-Reed-Media-Storage"))
	}

	// Verify mcp:get_message_media and mcp:download_media share identical chat-label params for XLSX1.
	xlsxAudits, _, err := st.ListAuditLogs(ctx, "ai-client-a", "", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	var gotMCPMetaParams, gotDownloadParams string
	for _, entry := range xlsxAudits {
		if entry.Endpoint == "mcp:get_message_media" && strings.Contains(entry.Params, "id=XLSX1") {
			gotMCPMetaParams = entry.Params
		}
		if entry.Endpoint == "mcp:download_media" && strings.Contains(entry.Params, "id=XLSX1") {
			gotDownloadParams = entry.Params
		}
	}
	if gotMCPMetaParams != "chat=Client A&id=XLSX1" || gotDownloadParams != gotMCPMetaParams {
		t.Fatalf("expected matching mcp:get_message_media and mcp:download_media params, got meta=%q download=%q", gotMCPMetaParams, gotDownloadParams)
	}

	// 5. Non-GET methods on /mcp/media/dl/{token} and /media/dl/{token} must return 405 (never hitting MCPHandler or authMW).
	for _, targetPath := range []string{parsedPDFURL.Path, "/media/dl/" + pdfToken} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead} {
			mRec := httptest.NewRecorder()
			h.ServeHTTP(mRec, httptest.NewRequest(method, targetPath, nil))
			if mRec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s = %d, want 405", method, targetPath, mRec.Code)
			}
		}
	}

	// Unauthenticated POST /mcp must still require Bearer auth (401).
	unauthMCP := httptest.NewRecorder()
	h.ServeHTTP(unauthMCP, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(initPayload)))
	if unauthMCP.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated POST /mcp = %d, want 401", unauthMCP.Code)
	}

	// 6. Tampered token rejected with 401.
	tamperedRec := httptest.NewRecorder()
	h.ServeHTTP(tamperedRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path+"tampered", nil))
	if tamperedRec.Code != http.StatusUnauthorized {
		t.Fatalf("tampered token = %d, want 401", tamperedRec.Code)
	}

	// 7. Pause guard rejects signed downloads with 503.
	paused.Store(true)
	pauseRec := httptest.NewRecorder()
	h.ServeHTTP(pauseRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil))
	if pauseRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused signed download = %d, want 503", pauseRec.Code)
	}
	paused.Store(false)

	// 8. Out-of-scope signed token (minted with scope restricted to Client A pointing at Private Chat) rejected with 404.
	outOfScopeTok, _, err := signer.Sign(mediastore.DownloadClaims{
		AccountID: store.DefaultAccountID,
		ChatJID:   jidBlocked,
		MessageID: "SECRET1",
		TokenName: "ai-client-a",
		Scope: store.Scope{
			AllowedChats: []string{"Client A"},
			EnforceScope: true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	oosRec := httptest.NewRecorder()
	h.ServeHTTP(oosRec, httptest.NewRequest(http.MethodGet, "/mcp/media/dl/"+outOfScopeTok, nil))
	if oosRec.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope signed download = %d, want 404", oosRec.Code)
	}

	// 9. Expired token rejected with 401.
	fakeNow = fakeNow.Add(16 * time.Minute)
	expRec := httptest.NewRecorder()
	h.ServeHTTP(expRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil))
	if expRec.Code != http.StatusUnauthorized || !strings.Contains(expRec.Body.String(), "expired_download_token") {
		t.Fatalf("expired signed download = %d: %s", expRec.Code, expRec.Body.String())
	}

	// Reset clock and test live scope narrowing, whitelist removal, and token revocation.
	fakeNow = time.Unix(1_800_000_000, 0)

	// 10. Narrowing the issuing bearer token's live scope blocks access to previously minted signed URLs.
	if _, err := st.UpdateTokenWithAccounts(ctx, "ai-client-a", []string{"Private Chat"}, nil, nil, 30); err != nil {
		t.Fatal(err)
	}
	if err := dynAuth.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	narrowedRec := httptest.NewRecorder()
	h.ServeHTTP(narrowedRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil))
	if narrowedRec.Code != http.StatusNotFound {
		t.Fatalf("narrowed bearer token signed download = %d, want 404", narrowedRec.Code)
	}

	// Restore scope, then pause the default account and verify signed download is rejected.
	if _, err := st.UpdateTokenWithAccounts(ctx, "ai-client-a", []string{"Client A"}, nil, nil, 30); err != nil {
		t.Fatal(err)
	}
	if err := dynAuth.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAccountPaused(ctx, store.DefaultAccountID, true); err != nil {
		t.Fatal(err)
	}
	accPausedRec := httptest.NewRecorder()
	h.ServeHTTP(accPausedRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil))
	if accPausedRec.Code != http.StatusNotFound {
		t.Fatalf("paused account signed download = %d, want 404", accPausedRec.Code)
	}
	if err := st.SetAccountPaused(ctx, store.DefaultAccountID, false); err != nil {
		t.Fatal(err)
	}

	// 11. Revoking the issuing bearer token invalidates its outstanding signed download URLs.
	if _, err := st.RevokeToken(ctx, "ai-client-a"); err != nil {
		t.Fatal(err)
	}
	if err := dynAuth.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	revokedRec := httptest.NewRecorder()
	h.ServeHTTP(revokedRec, httptest.NewRequest(http.MethodGet, parsedPDFURL.Path, nil))
	if revokedRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked bearer token signed download = %d, want 401", revokedRec.Code)
	}
}

func TestSignedMediaOriginResolutionAndSecretPersistence(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jid, Label: "Origin Chat"}); err != nil {
		t.Fatal(err)
	}
	localDir := t.TempDir()
	rel := "default/origin/file.pdf"
	abs := filepath.Join(localDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte("origin-pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "M1",
		ChatJID:        jid,
		SenderName:     "Origin Chat",
		Timestamp:      time.Now().Unix(),
		MsgType:        "document",
		MediaFilename:  "file.pdf",
		MediaMimetype:  "application/pdf",
		MediaSize:      10,
		MediaLocalPath: rel,
	}); err != nil {
		t.Fatal(err)
	}

	srv1, err := NewServer(ServerConfig{
		Listen:    "127.0.0.1:8787",
		PublicURL: "https://public.reed.example",
		Store:     st,
		MediaDir:  localDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Loopback with Host=127.0.0.1:8787 and no X-Forwarded-Host falls back to PublicURL.
	r1 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8787/chats/Origin%20Chat/messages/M1/media?meta=1", nil)
	r1.RemoteAddr = "127.0.0.1:12345"
	w1 := httptest.NewRecorder()
	srv1.Handler().ServeHTTP(w1, r1)
	if w1.Code != http.StatusOK || !strings.Contains(w1.Body.String(), `"download_url":"https://public.reed.example/mcp/media/dl/`) {
		t.Fatalf("expected PublicURL fallback, got %d: %s", w1.Code, w1.Body.String())
	}

	// Untrusted non-loopback X-Forwarded-Host must be ignored in favor of Host.
	r2 := httptest.NewRequest(http.MethodGet, "http://legit.example/chats/Origin%20Chat/messages/M1/media?meta=1", nil)
	r2.RemoteAddr = "203.0.113.10:12345"
	r2.Header.Set("X-Forwarded-Proto", "https")
	r2.Header.Set("X-Forwarded-Host", "evil.example")
	w2 := httptest.NewRecorder()
	srv1.Handler().ServeHTTP(w2, r2)
	if w2.Code != http.StatusOK || !strings.Contains(w2.Body.String(), `"download_url":"http://legit.example/mcp/media/dl/`) {
		t.Fatalf("expected untrusted X-Forwarded-Host to be ignored, got %d: %s", w2.Code, w2.Body.String())
	}

	// Second Server initialized against the same Store loads the persisted HMAC secret and accepts srv1's token.
	var meta struct {
		DownloadURL string `json:"download_url"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(meta.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}

	srv2, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		MediaDir: localDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	w3 := httptest.NewRecorder()
	srv2.Handler().ServeHTTP(w3, httptest.NewRequest(http.MethodGet, parsed.Path, nil))
	if w3.Code != http.StatusOK || w3.Body.String() != "origin-pdf" {
		t.Fatalf("expected persisted signing secret across restarts, got %d %q", w3.Code, w3.Body.String())
	}
}

func TestSignedMediaAuditNormalizationAndSafeLogger(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	workAcc, err := st.CreateAccount(ctx, "Work", "blue")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	localDir := t.TempDir()
	for _, rel := range []string{"default/a/def.pdf", "work/b/work.pdf", "default/sec/sec.pdf"} {
		abs := filepath.Join(localDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("synthetic-pdf-"+rel), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	jidDefault := "628111111111@s.whatsapp.net"
	jidWork := "628222222222@s.whatsapp.net"
	jidSecret := "628999999999@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: store.DefaultAccountID, JID: jidDefault, Label: "Client A"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: workAcc.ID, JID: jidWork, Label: "Client B"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: store.DefaultAccountID, JID: jidSecret, Label: "Private Chat"}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	for _, msg := range []store.MessageRecord{
		{
			AccountID:      store.DefaultAccountID,
			ID:             "DEF1",
			ChatJID:        jidDefault,
			SenderName:     "Client A",
			Timestamp:      now - 30,
			MsgType:        "document",
			MediaFilename:  "def.pdf",
			MediaMimetype:  "application/pdf",
			MediaLocalPath: "default/a/def.pdf",
		},
		{
			AccountID:      workAcc.ID,
			ID:             "WORK1",
			ChatJID:        jidWork,
			SenderName:     "Client B",
			Timestamp:      now - 20,
			MsgType:        "document",
			MediaFilename:  "work.pdf",
			MediaMimetype:  "application/pdf",
			MediaLocalPath: "work/b/work.pdf",
		},
		{
			AccountID:      store.DefaultAccountID,
			ID:             "SEC1",
			ChatJID:        jidSecret,
			SenderName:     "Private",
			Timestamp:      now - 10,
			MsgType:        "document",
			MediaFilename:  "sec.pdf",
			MediaMimetype:  "application/pdf",
			MediaLocalPath: "default/sec/sec.pdf",
		},
	} {
		if err := st.SaveMessage(ctx, msg); err != nil {
			t.Fatal(err)
		}
	}

	fakeNow := time.Unix(1_800_000_000, 0)
	signer, err := mediastore.NewDownloadSigner([]byte("abcdef0123456789abcdef0123456789"), 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	signer.WithNowFunc(func() time.Time { return fakeNow })

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	var paused atomic.Bool
	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		Store:        st,
		MediaDir:     localDir,
		MediaSigner:  signer,
		Logger:       logger,
		AuditEnabled: true,
		PauseChecker: func() bool { return paused.Load() },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	defTok, _, err := signer.Sign(mediastore.DownloadClaims{
		AccountID: store.DefaultAccountID,
		ChatJID:   jidDefault,
		MessageID: "DEF1",
		TokenName: "ai-audit",
		Scope:     store.Scope{AllowedChats: []string{"Client A"}, EnforceScope: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	workTok, _, err := signer.Sign(mediastore.DownloadClaims{
		AccountID: workAcc.ID,
		ChatJID:   jidWork,
		MessageID: "WORK1",
		TokenName: "ai-audit",
		Scope:     store.Scope{AllowedChats: []string{"Client B"}, AllowedAccounts: []string{workAcc.ID}, EnforceScope: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	oosTok, _, err := signer.Sign(mediastore.DownloadClaims{
		AccountID: store.DefaultAccountID,
		ChatJID:   jidSecret,
		MessageID: "SEC1",
		TokenName: "ai-audit",
		Scope:     store.Scope{AllowedChats: []string{"Client A"}, EnforceScope: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	badTok := "bad-signed-token-secret-12345"

	latestAudit := func() store.AuditEntry {
		t.Helper()
		entries, _, err := st.ListAuditLogs(ctx, "", "", 1, 0)
		if err != nil || len(entries) == 0 {
			t.Fatalf("ListAuditLogs err=%v len=%d", err, len(entries))
		}
		return entries[0]
	}

	// 1. Default account via /mcp/media/dl/{token} omits &account=.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp/media/dl/"+defTok, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /mcp/media/dl/ default = %d: %s", rec.Code, rec.Body.String())
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Params != "chat=Client A&id=DEF1" || e.Token != "ai-audit" || e.Status != http.StatusOK || e.NResults != 1 {
		t.Fatalf("unexpected default /mcp/media/dl/ audit entry: %+v", e)
	}

	// 2. Default account via legacy alias /media/dl/{token} records identical normalized audit entry.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/dl/"+defTok, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /media/dl/ default = %d: %s", rec.Code, rec.Body.String())
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Params != "chat=Client A&id=DEF1" || e.Token != "ai-audit" || e.Status != http.StatusOK || e.NResults != 1 {
		t.Fatalf("unexpected default /media/dl/ audit entry: %+v", e)
	}

	// 3. Non-default account appends &account=<Account> on both /mcp/media/dl/{token} and /media/dl/{token}.
	for _, path := range []string{"/mcp/media/dl/" + workTok, "/media/dl/" + workTok} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", path, rec.Code, rec.Body.String())
		}
		if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Params != "chat=Client B&id=WORK1&account=Work" || e.Token != "ai-audit" || e.Status != http.StatusOK || e.NResults != 1 {
			t.Fatalf("unexpected non-default audit entry for %s: %+v", path, e)
		}
	}

	// 4. Invalid token fails before resolution: records mcp:download_media with empty params and no raw token.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp/media/dl/"+badTok+"?probe=1", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token = %d, want 401", rec.Code)
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Params != "" || e.Status != http.StatusUnauthorized || e.NResults != 0 {
		t.Fatalf("unexpected invalid token audit entry: %+v", e)
	}

	// 5. Out-of-scope chat fails before resolution: safe fallback without raw token or unauthorized chat label.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp/media/dl/"+oosTok, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope token = %d, want 404", rec.Code)
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Token != "ai-audit" || e.Params != "chat="+jidSecret+"&id=SEC1" || e.Status != http.StatusNotFound || strings.Contains(e.Params, "Private Chat") {
		t.Fatalf("unexpected out-of-scope audit entry: %+v", e)
	}

	// 6. Expired token fails before resolution on legacy alias too.
	fakeNow = fakeNow.Add(16 * time.Minute)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/dl/"+defTok, nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token = %d, want 401", rec.Code)
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Params != "" || e.Status != http.StatusUnauthorized {
		t.Fatalf("unexpected expired token audit entry: %+v", e)
	}
	fakeNow = time.Unix(1_800_000_000, 0)

	// 7. Paused service still normalizes audit endpoint to mcp:download_media.
	paused.Store(true)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp/media/dl/"+defTok, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused download = %d, want 503", rec.Code)
	}
	if e := latestAudit(); e.Endpoint != "mcp:download_media" || e.Status != http.StatusServiceUnavailable {
		t.Fatalf("unexpected paused audit entry: %+v", e)
	}
	paused.Store(false)

	// 8. Verify no audit log entry or HTTP safeLogger output ever leaks any raw signed token.
	allAudits, _, err := st.ListAuditLogs(ctx, "", "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	allTokens := []string{defTok, workTok, oosTok, badTok}
	for _, entry := range allAudits {
		for _, tok := range allTokens {
			if strings.Contains(entry.Endpoint, tok) || strings.Contains(entry.Params, tok) {
				t.Fatalf("raw signed token %q leaked into audit log entry: %+v", tok, entry)
			}
		}
	}

	httpLogs := logBuf.String()
	if !strings.Contains(httpLogs, "path=/mcp/media/dl/[redacted]") || !strings.Contains(httpLogs, "path=/media/dl/[redacted]") {
		t.Fatalf("expected safeLogger to redact signed media paths, got logs:\n%s", httpLogs)
	}
	for _, tok := range allTokens {
		if strings.Contains(httpLogs, tok) {
			t.Fatalf("raw signed token %q leaked into safeLogger output:\n%s", tok, httpLogs)
		}
	}
}
