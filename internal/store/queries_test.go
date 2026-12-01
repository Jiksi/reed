package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
)

func TestParseTimeParam(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()

	tests := []struct {
		raw     string
		want    int64
		wantErr bool
	}{
		{"1700000000", 1700000000, false},
		{"7d", now.Add(-7 * 24 * time.Hour).Unix(), false},
		{"24h", now.Add(-24 * time.Hour).Unix(), false},
		{"30m", now.Add(-30 * time.Minute).Unix(), false},
		{"2026-11-27T14:03:11Z", 1795788191, false},
		{"", 0, true},
		{"-5d", 0, true},
		{"-10", 0, true},
		{"abc", 0, true},
	}

	for _, tc := range tests {
		got, err := ParseTimeParam(tc.raw, now)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseTimeParam(%q) err=%v, wantErr=%v", tc.raw, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("ParseTimeParam(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestSanitizeFTSQuery(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"alamat kantor", `"alamat" "kantor"`},
		{`OR "drop" * : (test)`, `"OR" """drop""" "*" ":" "(test)"`},
	}
	for _, tc := range tests {
		if got := SanitizeFTSQuery(tc.in); got != tc.want {
			t.Errorf("SanitizeFTSQuery(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestQueriesAndScope(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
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

	base := time.Now().Add(-10 * time.Minute).Unix()
	msgs := []MessageRecord{
		{ID: "a1", ChatJID: jidA, SenderName: "Klien A", Timestamp: base + 1, Text: "Halo pak", MsgType: "text"},
		{ID: "a2", ChatJID: jidA, SenderName: "Klien A", Timestamp: base + 2, Text: "Alamat kantor di Jl Sudirman No 12", MsgType: "text"},
		{ID: "a3", ChatJID: jidA, SenderName: "Saya", Timestamp: base + 3, Text: "Baik terima kasih", MsgType: "text", IsFromMe: true},
		{ID: "a4", ChatJID: jidA, SenderName: "Klien A", Timestamp: base + 4, Text: "Jangan lupa besok jam 10", MsgType: "text"},
		{ID: "b1", ChatJID: jidB, SenderName: "Klien B", Timestamp: base + 5, Text: "Alamat gudang di Balikpapan", MsgType: "text"},
	}
	for _, m := range msgs {
		if err := st.SaveMessage(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	// ListChats with full scope
	chats, err := st.ListChats(ctx, "", 20, Scope{})
	if err != nil || len(chats) != 2 {
		t.Fatalf("ListChats = %+v, err=%v", chats, err)
	}

	// Narrow scope only allows Klien A
	narrow := Scope{AllowedChats: []string{"Klien A"}, MaxAgeDays: 30}
	narrowChats, err := st.ListChats(ctx, "", 20, narrow)
	if err != nil || len(narrowChats) != 1 || narrowChats[0].Label != "Klien A" {
		t.Fatalf("narrow ListChats = %+v, err=%v", narrowChats, err)
	}

	// Accessing Klien B with narrow scope -> ErrNotFound
	if _, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Klien B", Scope: narrow}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for out-of-scope chat, got %v", err)
	}

	// Search with weird FTS characters should not error
	if _, err := st.Search(ctx, SearchOptions{Query: `alamat "OR" * (sudirman) : -`, Scope: narrow}); err != nil {
		t.Fatalf("Search with weird FTS chars failed: %v", err)
	}

	// Search for "alamat" with narrow scope only finds Klien A's message
	hits, err := st.Search(ctx, SearchOptions{Query: "alamat", Scope: narrow})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != "a2" || hits[0].Chat != "Klien A" {
		t.Fatalf("Search hits = %+v, want [a2 in Klien A]", hits)
	}

	// GetContext around a2 (before=1, after=1) -> a1, a2, a3
	ctxMsgs, err := st.GetContext(ctx, GetContextOptions{Chat: "Klien A", MessageID: "a2", Before: 1, After: 1, Scope: narrow})
	if err != nil {
		t.Fatalf("GetContext failed: %v", err)
	}
	if len(ctxMsgs) != 3 || ctxMsgs[0].ID != "a1" || ctxMsgs[1].ID != "a2" || ctxMsgs[2].ID != "a3" {
		t.Fatalf("GetContext = %+v, want [a1, a2, a3]", ctxMsgs)
	}
}

func BenchmarkSearch500k(b *testing.B) {
	ctx := context.Background()
	dbPath := filepath.Join(b.TempDir(), "bench.db")
	st, err := Open(ctx, dbPath)
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Klien A"}}, 365); err != nil {
		b.Fatal(err)
	}

	const total = 500000
	baseTS := time.Now().Add(-24 * time.Hour).Unix()

	tx, err := st.DB().BeginTx(ctx, nil)
	if err != nil {
		b.Fatal(err)
	}
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO messages (id, chat_jid, sender_jid, sender_name, ts, text, msg_type, is_from_me)
		VALUES (?, ?, ?, 'Klien A', ?, ?, 'text', 0)
	`)
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < total; i++ {
		text := fmt.Sprintf("pesan rutin nomor %d tentang laporan harian proyek", i)
		if i%10000 == 0 {
			text = fmt.Sprintf("alamat kantor cabang ke %d di Balikpapan", i)
		}
		if _, err := stmt.ExecContext(ctx, fmt.Sprintf("id-%d", i), jid, jid, baseTS+int64(i), text); err != nil {
			b.Fatal(err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := st.Search(ctx, SearchOptions{Query: "alamat Balikpapan", Limit: 20})
		if err != nil {
			b.Fatal(err)
		}
		if len(res) == 0 {
			b.Fatal("expected results")
		}
	}
}
