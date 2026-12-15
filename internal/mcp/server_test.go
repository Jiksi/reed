package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

	// search_messages
	res, err := handleSearchMessages(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "search_messages",
			Arguments: map[string]any{"query": "alamat", "chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("search_messages failed: err=%v res=%+v", err, res)
	}

	// list_chats
	res, err = handleListChats(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{Name: "list_chats"},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_chats failed: err=%v res=%+v", err, res)
	}

	// get_chat_messages (allowed)
	res, err = handleGetChatMessages(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_messages",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_messages failed: err=%v res=%+v", err, res)
	}

	// get_chat_messages (404 -> neutral message)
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
	if !ok || !strings.Contains(textContent.Text, "Tidak ada hasil di chat yang diizinkan") {
		t.Fatalf("unexpected 404 response text: %+v", res.Content)
	}

	// get_message_context
	res, err = handleGetMessageContext(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_message_context",
			Arguments: map[string]any{"chat": "Klien A", "message_id": "m1"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_message_context failed: err=%v res=%+v", err, res)
	}

	// get_chat_stats
	res, err = handleGetChatStats(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "get_chat_stats",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_chat_stats failed: err=%v res=%+v", err, res)
	}

	// list_shared_links
	res, err = handleListSharedLinks(client)(ctx, mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      "list_shared_links",
			Arguments: map[string]any{"chat": "Klien A"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_shared_links failed: err=%v res=%+v", err, res)
	}
}
