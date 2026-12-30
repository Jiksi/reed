package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient("http://example.com:8787", "tok"); err == nil {
		t.Fatal("expected non-loopback/non-tailscale URL to be rejected")
	}
	if _, err := NewClient("http://192.168.1.10:8787", "tok"); err == nil {
		t.Fatal("expected LAN URL to be rejected")
	}
	if _, err := NewClient("http://127.0.0.1:8787", ""); err == nil {
		t.Fatal("expected empty token to be rejected")
	}
	if _, err := NewClient("http://127.0.0.1:8787", "tok"); err != nil {
		t.Fatalf("expected valid loopback client, got %v", err)
	}
	if _, err := NewClient("http://100.85.82.26:8787", "tok"); err != nil {
		t.Fatalf("expected valid tailscale IPv4 client, got %v", err)
	}
	if _, err := NewClient("https://x01bd-server.tail9ded8b.ts.net", "tok"); err != nil {
		t.Fatalf("expected valid tailscale MagicDNS client, got %v", err)
	}
}

func TestMCPToolHandlers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/search":
			_, _ = w.Write([]byte(`{"query":"alamat","count":1,"results":[{"id":"m1","text":"Jl Sudirman"}]}`))
		case "/chats":
			_, _ = w.Write([]byte(`{"count":1,"chats":[{"label":"Klien A"}]}`))
		case "/chats/Klien A/messages":
			_, _ = w.Write([]byte(`{"chat":"Klien A","count":1,"messages":[{"id":"m1"}]}`))
		case "/chats/Rahasia/messages":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"chat not found"}}`))
		case "/messages/m1/context":
			_, _ = w.Write([]byte(`{"chat":"Klien A","message_id":"m1","count":1,"messages":[{"id":"m1"}]}`))
		case "/chats/Klien A/stats":
			_, _ = w.Write([]byte(`{"chat":"Klien A","total_messages":5}`))
		case "/links":
			_, _ = w.Write([]byte(`{"count":1,"links":[{"url":"https://example.com","chat":"Klien A"}]}`))
		case "/chats/Klien A/messages/img1/media":
			if r.URL.Query().Get("meta") == "1" {
				_, _ = w.Write([]byte(`{"chat":"Klien A","message_id":"img1","type":"image","media_mimetype":"image/jpeg","media_size":7,"storage":"crate"}`))
			} else {
				w.Header().Set("Content-Type", "image/jpeg")
				_, _ = w.Write([]byte("imgdata"))
			}
		case "/chats/Klien A/messages/vid1/media":
			_, _ = w.Write([]byte(`{"chat":"Klien A","message_id":"vid1","type":"video","media_mimetype":"video/mp4","media_size":1024,"storage":"crate","download_url":"https://reed.example.ts.net/mcp/media/dl/signed.token","download_url_expires_seconds":900}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "test-tok")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	res, err := handleSearchMessages(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "search_messages",
			Arguments: map[string]any{"query": "alamat", "chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("search_messages failed: err=%v res=%+v", err, res)
	}

	res, err = handleListChats(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_chats"},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_chats failed: err=%v res=%+v", err, res)
	}

	res, err = handleGetChatMessages(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_messages",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_messages failed: err=%v res=%+v", err, res)
	}

	res, err = handleGetChatMessages(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_messages",
			Arguments: map[string]any{"chat": "Rahasia"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_messages 404 failed: err=%v res=%+v", err, res)
	}
	textContent, ok := res.Content[0].(mcplib.TextContent)
	if !ok || !strings.Contains(textContent.Text, "No results found in allowed chats") {
		t.Fatalf("unexpected 404 response text: %+v", res.Content)
	}

	res, err = handleGetMessageContext(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_message_context",
			Arguments: map[string]any{"chat": "Klien A", "message_id": "m1"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_message_context failed: err=%v res=%+v", err, res)
	}

	res, err = handleGetChatStats(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_stats",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_stats failed: err=%v res=%+v", err, res)
	}

	res, err = handleListSharedLinks(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "list_shared_links",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_shared_links failed: err=%v res=%+v", err, res)
	}

	res, err = handleGetMessageMedia(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_message_media",
			Arguments: map[string]any{"chat": "Klien A", "message_id": "img1"},
		},
	})
	if err != nil || res.IsError || len(res.Content) < 2 {
		t.Fatalf("get_message_media image failed: err=%v res=%+v", err, res)
	}
	if _, ok := res.Content[1].(mcplib.ImageContent); !ok {
		t.Fatalf("expected ImageContent in second content slot, got %T", res.Content[1])
	}

	res, err = handleGetMessageMedia(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_message_media",
			Arguments: map[string]any{"chat": "Klien A", "message_id": "vid1"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_message_media video failed: err=%v res=%+v", err, res)
	}
	vidTxt, ok := res.Content[0].(mcplib.TextContent)
	if !ok || !strings.Contains(vidTxt.Text, "download_url") {
		t.Fatalf("expected download_url in video response, got %+v", res.Content)
	}
}

func TestEmbeddedMCPMetadataFields(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Klien A"}}, 90); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:              "m1",
		ChatJID:         jid,
		SenderJID:       jid,
		Timestamp:       now - 30,
		Text:            "pesan awal",
		MsgType:         "text",
		IsForwarded:     true,
		ForwardingScore: 5,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateMessageEdit(ctx, jid, "m1", "pesan sesudah edit", "", now-5); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetMessagePinned(ctx, jid, "m1", true); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageReaction(ctx, jid, "m1", jid, "Klien A", "👍"); err != nil {
		t.Fatal(err)
	}

	srv := NewEmbeddedMCPServer(st, nil, false, nil)
	tool := srv.GetTool("get_chat_messages")
	if tool == nil {
		t.Fatal("get_chat_messages tool missing")
	}
	res, err := tool.Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_messages",
			Arguments: map[string]any{"chat": "Klien A", "limit": 5},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_messages failed: err=%v res=%+v", err, res)
	}
	txt, ok := res.Content[0].(mcplib.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	var payload struct {
		Messages []map[string]any `json:"messages"`
	}
	if err := json.Unmarshal([]byte(txt.Text), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Messages) != 1 {
		t.Fatalf("got %d messages, want 1", len(payload.Messages))
	}
	m := payload.Messages[0]
	if m["text"] != "pesan sesudah edit" || m["edited"] != true || m["pinned"] != true || m["edited_at"] == nil || m["reactions"] == nil || m["forwarded"] != true || m["forwarding_score"] != float64(5) {
		t.Fatalf("unexpected MCP message payload: %+v", m)
	}
}

func TestEmbeddedMCPGroupFilterAndScopeIsolation(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	jidA := "628111111111@s.whatsapp.net"
	jidB := "628222222222@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{
		{JID: jidA, Label: "Work Chat"},
		{JID: jidB, Label: "Personal Chat"},
	}, 90); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "m1", ChatJID: jidA, SenderName: "Alice", Timestamp: now - 20, Text: "sprint plan https://work.example/doc", URLs: `["https://work.example/doc"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "m2", ChatJID: jidB, SenderName: "Bob", Timestamp: now - 10, Text: "sprint plan https://home.example/doc", URLs: `["https://home.example/doc"]`, MsgType: "text"})

	workGrp, err := st.CreateChatGroup(ctx, "work", "blue")
	if err != nil {
		t.Fatal(err)
	}
	secretGrp, err := st.CreateChatGroup(ctx, "secret", "rose")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetChatGroups(ctx, jidA, []string{workGrp.ID, secretGrp.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetChatGroups(ctx, jidB, []string{secretGrp.ID}); err != nil {
		t.Fatal(err)
	}

	workScope := store.Scope{AllowedGroups: []string{workGrp.ID}, EnforceScope: true}
	srv := NewEmbeddedMCPServer(st, nil, false, func(context.Context) (string, store.Scope) {
		return "work-token", workScope
	})

	// 1. list_chats returns only Work Chat and authorized group ["work"], never "secret".
	res, err := srv.GetTool("list_chats").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_chats", Arguments: map[string]any{"group": "work"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_chats(work) failed: err=%v res=%+v", err, res)
	}
	txt := res.Content[0].(mcplib.TextContent).Text
	if strings.Contains(txt, "secret") || strings.Contains(txt, "Personal Chat") || !strings.Contains(txt, "Work Chat") {
		t.Fatalf("unexpected list_chats payload: %s", txt)
	}

	// 2. Probing out-of-scope group returns "No results found in allowed chats."
	res, err = srv.GetTool("list_chats").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_chats", Arguments: map[string]any{"group": "secret"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_chats(secret) failed: err=%v res=%+v", err, res)
	}
	if !strings.Contains(res.Content[0].(mcplib.TextContent).Text, "No results found") {
		t.Fatalf("expected empty result for out-of-scope group, got %s", res.Content[0].(mcplib.TextContent).Text)
	}

	// 3. search_messages and list_shared_links honor group filter and never leak "secret".
	res, err = srv.GetTool("search_messages").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "search_messages", Arguments: map[string]any{"query": "sprint", "group": "work"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("search_messages(work) failed: err=%v res=%+v", err, res)
	}
	txt = res.Content[0].(mcplib.TextContent).Text
	if strings.Contains(txt, "secret") || !strings.Contains(txt, "Work Chat") {
		t.Fatalf("unexpected search_messages payload: %s", txt)
	}

	res, err = srv.GetTool("list_shared_links").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_shared_links", Arguments: map[string]any{"group": "work"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_shared_links(work) failed: err=%v res=%+v", err, res)
	}
	txt = res.Content[0].(mcplib.TextContent).Text
	if strings.Contains(txt, "secret") || !strings.Contains(txt, "https://work.example/doc") {
		t.Fatalf("unexpected list_shared_links payload: %s", txt)
	}
}

func TestEmbeddedMCPMultiAccountFilteringAndDisambiguation(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	workAcc, err := st.CreateAccount(ctx, "Work", "blue")
	if err != nil {
		t.Fatal(err)
	}

	sharedJID := "628111111111@s.whatsapp.net"
	_ = st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: store.DefaultAccountID, JID: sharedJID, Label: "Boss"})
	_ = st.UpsertAllowedChat(ctx, store.AllowedChatEntry{AccountID: workAcc.ID, JID: sharedJID, Label: "Boss"})

	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, store.MessageRecord{
		AccountID: store.DefaultAccountID, ID: "m1", ChatJID: sharedJID,
		SenderName: "Boss", Timestamp: now - 20, Text: "personal review https://personal.review",
		URLs: `["https://personal.review"]`, MsgType: "text",
	})
	_ = st.SaveMessage(ctx, store.MessageRecord{
		AccountID: workAcc.ID, ID: "m1", ChatJID: sharedJID,
		SenderName: "Boss", Timestamp: now - 10, Text: "work review https://work.review",
		URLs: `["https://work.review"]`, MsgType: "text",
	})

	// Unrestricted MCP server: disambiguation required when account is omitted.
	allSrv := NewEmbeddedMCPServer(st, nil, false, nil)
	ambigRes, err := allSrv.GetTool("get_chat_messages").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "get_chat_messages", Arguments: map[string]any{"chat": "Boss"}},
	})
	if err != nil || !ambigRes.IsError {
		t.Fatalf("expected ambiguous chat error when account omitted, got err=%v res=%+v", err, ambigRes)
	}

	// Specifying account="Work" returns the Work message cleanly.
	disambigRes, err := allSrv.GetTool("get_chat_messages").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "get_chat_messages", Arguments: map[string]any{"chat": "Boss", "account": "Work"}},
	})
	if err != nil || disambigRes.IsError {
		t.Fatalf("get_chat_messages(Boss, Work) failed: err=%v res=%+v", err, disambigRes)
	}
	if txt := disambigRes.Content[0].(mcplib.TextContent).Text; !strings.Contains(txt, "work review") || !strings.Contains(txt, `"account":"Work"`) {
		t.Fatalf("unexpected disambiguated payload: %s", txt)
	}

	// Account-scoped token strictly limits list_chats & accounts metadata to Work.
	workScope := store.Scope{AllowedAccounts: []string{workAcc.ID}, EnforceScope: true}
	workSrv := NewEmbeddedMCPServer(st, nil, false, func(context.Context) (string, store.Scope) {
		return "work-tok", workScope
	})
	listRes, err := workSrv.GetTool("list_chats").Handler(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_chats", Arguments: map[string]any{}},
	})
	if err != nil || listRes.IsError {
		t.Fatalf("workSrv list_chats failed: err=%v res=%+v", err, listRes)
	}
	listTxt := listRes.Content[0].(mcplib.TextContent).Text
	if strings.Contains(listTxt, "Default") || !strings.Contains(listTxt, `"accounts":["Work"]`) {
		t.Fatalf("unexpected workSrv list_chats payload: %s", listTxt)
	}
}

func TestEmbeddedMCPGetMessageMediaSignedURLs(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: jid, Label: "Docs Chat"}); err != nil {
		t.Fatal(err)
	}

	localDir := t.TempDir()
	pdfRel := "default/docs/report.pdf"
	pdfAbs := filepath.Join(localDir, filepath.FromSlash(pdfRel))
	if err := os.MkdirAll(filepath.Dir(pdfAbs), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pdfAbs, []byte("%PDF-1.4 sample"), 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "PDF1",
		ChatJID:        jid,
		SenderName:     "Alice",
		Timestamp:      now - 20,
		MsgType:        "document",
		MediaFilename:  "report.pdf",
		MediaMimetype:  "application/pdf",
		MediaSize:      15,
		MediaLocalPath: pdfRel,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:             "VID1",
		ChatJID:        jid,
		SenderName:     "Alice",
		Timestamp:      now - 10,
		MsgType:        "video",
		MediaFilename:  "demo.mp4",
		MediaMimetype:  "video/mp4",
		MediaSize:      1024,
		MediaLocalPath: "crate://reed-media/default/docs/demo.mp4",
	}); err != nil {
		t.Fatal(err)
	}

	mediaStore := mediastore.NewManager(localDir, store.DefaultCrateConnectorConfig())
	signer, err := mediastore.NewDownloadSigner([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tokScope := store.Scope{AllowedChats: []string{"Docs Chat"}, MaxAgeDays: 30, EnforceScope: true}
	srv := NewEmbeddedMCPServer(
		st,
		nil,
		false,
		func(context.Context) (string, store.Scope) { return "mcp-docs", tokScope },
		WithMediaStore(mediaStore),
		WithMediaSigner(signer, "https://reed.example.ts.net"),
	)
	tool := srv.GetTool("get_message_media")
	if tool == nil {
		t.Fatal("get_message_media tool missing")
	}

	for _, tc := range []struct {
		msgID   string
		storage string
	}{
		{msgID: "PDF1", storage: "local"},
		{msgID: "VID1", storage: "crate"},
	} {
		res, err := tool.Handler(ctx, mcplib.CallToolRequest{
			Params: mcplib.CallToolParams{
				Name:      "get_message_media",
				Arguments: map[string]any{"chat": "Docs Chat", "message_id": tc.msgID},
			},
		})
		if err != nil || res.IsError {
			t.Fatalf("get_message_media(%s) failed: err=%v res=%+v", tc.msgID, err, res)
		}
		txt := res.Content[0].(mcplib.TextContent).Text
		var meta struct {
			Storage     string `json:"storage"`
			DownloadURL string `json:"download_url"`
			ExpiresSec  int    `json:"download_url_expires_seconds"`
		}
		if err := json.Unmarshal([]byte(txt), &meta); err != nil {
			t.Fatalf("decode %s metadata: %v (%s)", tc.msgID, err, txt)
		}
		if meta.Storage != tc.storage || meta.ExpiresSec != 900 || !strings.HasPrefix(meta.DownloadURL, "https://reed.example.ts.net/mcp/media/dl/") {
			t.Fatalf("unexpected %s metadata: %s", tc.msgID, txt)
		}
		signedTok := strings.TrimPrefix(meta.DownloadURL, "https://reed.example.ts.net/mcp/media/dl/")
		claims, err := signer.Verify(signedTok)
		if err != nil {
			t.Fatalf("Verify(%s) failed: %v", tc.msgID, err)
		}
		if claims.ChatJID != jid || claims.MessageID != tc.msgID || claims.TokenName != "mcp-docs" || !claims.Scope.EnforceScope {
			t.Fatalf("unexpected verified claims for %s: %+v", tc.msgID, claims)
		}
	}
}
