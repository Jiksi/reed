package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
			_, _ = w.Write([]byte(`{"chat":"Klien A","message_id":"vid1","type":"video","media_mimetype":"video/mp4","media_size":1024,"storage":"crate","download_url":"http://127.0.0.1:3900/reed-media/vid1.mp4"}`))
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
