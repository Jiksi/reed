package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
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

	chats, err := st.ListChats(ctx, "", 20, Scope{})
	if err != nil || len(chats) != 2 {
		t.Fatalf("ListChats = %+v, err=%v", chats, err)
	}

	narrow := Scope{AllowedChats: []string{"Klien A"}, MaxAgeDays: 30}
	narrowChats, err := st.ListChats(ctx, "", 20, narrow)
	if err != nil || len(narrowChats) != 1 || narrowChats[0].Label != "Klien A" {
		t.Fatalf("narrow ListChats = %+v, err=%v", narrowChats, err)
	}

	if _, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Klien B", Scope: narrow}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for out-of-scope chat, got %v", err)
	}

	if _, err := st.Search(ctx, SearchOptions{Query: `alamat "OR" * (sudirman) : -`, Scope: narrow}); err != nil {
		t.Fatalf("Search with weird FTS chars failed: %v", err)
	}

	hits, err := st.Search(ctx, SearchOptions{Query: "alamat", Scope: narrow})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != "a2" || hits[0].Chat != "Klien A" {
		t.Fatalf("Search hits = %+v, want [a2 in Klien A]", hits)
	}

	ctxMsgs, err := st.GetContext(ctx, GetContextOptions{Chat: "Klien A", MessageID: "a2", Before: 1, After: 1, Scope: narrow})
	if err != nil {
		t.Fatalf("GetContext failed: %v", err)
	}
	if len(ctxMsgs) != 3 || ctxMsgs[0].ID != "a1" || ctxMsgs[1].ID != "a2" || ctxMsgs[2].ID != "a3" {
		t.Fatalf("GetContext = %+v, want [a1, a2, a3]", ctxMsgs)
	}
}

func TestMessageEditPinAndReactions(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Klien A"}}, 90); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "m1",
		ChatJID:   jid,
		SenderJID: jid,
		Timestamp: now - 60,
		Text:      "teks lama",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}

	updated, err := st.UpdateMessageEdit(ctx, jid, "m1", "teks baru https://reed.local", `["https://reed.local"]`, now-10)
	if err != nil || !updated {
		t.Fatalf("UpdateMessageEdit = (%v, %v), want (true, nil)", updated, err)
	}

	pinned, err := st.SetMessagePinned(ctx, jid, "m1", true)
	if err != nil || !pinned {
		t.Fatalf("SetMessagePinned = (%v, %v), want (true, nil)", pinned, err)
	}

	if preview := st.GetMessagePreview(ctx, jid, "m1"); preview != "teks baru https://reed.local" {
		t.Fatalf("GetMessagePreview = %q", preview)
	}

	if err := st.UpdateMessageReaction(ctx, jid, "m1", "628222@s.whatsapp.net", "Andi", "🔥"); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageReaction(ctx, jid, "m1", "628222@s.whatsapp.net", "Andi", "👍"); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageReaction(ctx, jid, "m1", "628333@s.whatsapp.net", "Siti", "❤️"); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageReaction(ctx, jid, "m1", "628333@s.whatsapp.net", "Siti", ""); err != nil {
		t.Fatal(err)
	}

	msgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Klien A", Limit: 10})
	if err != nil || len(msgs) != 1 {
		t.Fatalf("GetMessages = %+v, err=%v", msgs, err)
	}
	m := msgs[0]
	if !m.IsEdited || m.EditedAt != now-10 || m.Text != "teks baru https://reed.local" {
		t.Fatalf("unexpected edit fields: %+v", m)
	}
	if !m.IsPinned {
		t.Fatalf("expected IsPinned=true: %+v", m)
	}
	if len(m.Reactions) != 1 || m.Reactions[0].Emoji != "👍" || m.Reactions[0].Sender != "Andi" {
		t.Fatalf("unexpected reactions: %+v", m.Reactions)
	}

	hits, err := st.Search(ctx, SearchOptions{Query: "baru", Chat: "Klien A"})
	if err != nil || len(hits) != 1 || !hits[0].IsEdited || !hits[0].IsPinned {
		t.Fatalf("expected FTS5 search to find edited text with edit/pin flags, got %+v (err=%v)", hits, err)
	}
}

func TestMessageForwardedRoundTrip(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Klien A"}}, 90); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:              "mfwd",
		ChatJID:         jid,
		SenderJID:       jid,
		Timestamp:       now - 10,
		Text:            "pesan diteruskan berkali-kali",
		MsgType:         "text",
		IsForwarded:     true,
		ForwardingScore: 7,
	}); err != nil {
		t.Fatal(err)
	}

	msgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Klien A", Limit: 10})
	if err != nil || len(msgs) != 1 {
		t.Fatalf("GetMessages = %+v, err=%v", msgs, err)
	}
	if !msgs[0].IsForwarded || msgs[0].ForwardingScore != 7 {
		t.Fatalf("GetMessages forward mismatch: %+v", msgs[0])
	}

	hits, err := st.Search(ctx, SearchOptions{Query: "diteruskan", Chat: "Klien A"})
	if err != nil || len(hits) != 1 || !hits[0].IsForwarded || hits[0].ForwardingScore != 7 {
		t.Fatalf("Search forward mismatch: %+v (err=%v)", hits, err)
	}

	ctxMsgs, err := st.GetContext(ctx, GetContextOptions{Chat: "Klien A", MessageID: "mfwd", Before: 1, After: 1})
	if err != nil || len(ctxMsgs) != 1 || !ctxMsgs[0].IsForwarded || ctxMsgs[0].ForwardingScore != 7 {
		t.Fatalf("GetContext forward mismatch: %+v (err=%v)", ctxMsgs, err)
	}

	expMsgs, _, err := st.ExportMessages(ctx, "Klien A", nil, nil)
	if err != nil || len(expMsgs) != 1 || !expMsgs[0].IsForwarded || expMsgs[0].ForwardingScore != 7 {
		t.Fatalf("ExportMessages forward mismatch: %+v (err=%v)", expMsgs, err)
	}
}

func TestGetContextWindow(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer st.Close()

	jid := "628111111111@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jid, Label: "Chat Window"}}, 90); err != nil {
		t.Fatal(err)
	}

	base := time.Now().Add(-10 * time.Minute).Unix()
	// Include identical timestamps on m4 and m5 to verify rid tie-breaking.
	records := []MessageRecord{
		{ID: "m1", ChatJID: jid, SenderName: "Alice", Timestamp: base + 1, Text: "msg 1", MsgType: "text"},
		{ID: "m2", ChatJID: jid, SenderName: "Alice", Timestamp: base + 2, Text: "msg 2", MsgType: "text"},
		{ID: "m3", ChatJID: jid, SenderName: "Alice", Timestamp: base + 3, Text: "msg 3", MsgType: "text"},
		{ID: "m4", ChatJID: jid, SenderName: "Alice", Timestamp: base + 4, Text: "msg 4", MsgType: "text"},
		{ID: "m5", ChatJID: jid, SenderName: "Alice", Timestamp: base + 4, Text: "msg 5", MsgType: "text"},
		{ID: "m6", ChatJID: jid, SenderName: "Alice", Timestamp: base + 6, Text: "msg 6", MsgType: "text"},
		{ID: "m7", ChatJID: jid, SenderName: "Alice", Timestamp: base + 7, Text: "msg 7", MsgType: "text"},
	}
	for _, r := range records {
		if err := st.SaveMessage(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	win, err := st.GetContextWindow(ctx, GetContextOptions{
		Chat:      "Chat Window",
		MessageID: "m4",
		Before:    2,
		After:     2,
	})
	if err != nil {
		t.Fatalf("GetContextWindow middle failed: %v", err)
	}
	if !win.HasOlder || !win.HasNewer {
		t.Fatalf("middle window flags = (older=%v, newer=%v), want (true, true)", win.HasOlder, win.HasNewer)
	}
	wantIDs := []string{"m2", "m3", "m4", "m5", "m6"}
	if len(win.Messages) != len(wantIDs) {
		t.Fatalf("middle window len = %d, want %d", len(win.Messages), len(wantIDs))
	}
	for i, want := range wantIDs {
		if win.Messages[i].ID != want {
			t.Fatalf("middle window[%d] = %q, want %q", i, win.Messages[i].ID, want)
		}
	}

	// Forward pagination anchored on m4 with Before: 0, After: 3 -> [m4, m5, m6, m7], HasOlder=true, HasNewer=false
	fwd, err := st.GetContextWindow(ctx, GetContextOptions{
		Chat:      jid,
		MessageID: "m4",
		Before:    0,
		After:     3,
	})
	if err != nil {
		t.Fatalf("GetContextWindow forward failed: %v", err)
	}
	if !fwd.HasOlder || fwd.HasNewer {
		t.Fatalf("forward flags = (older=%v, newer=%v), want (true, false)", fwd.HasOlder, fwd.HasNewer)
	}
	wantFwd := []string{"m4", "m5", "m6", "m7"}
	if len(fwd.Messages) != len(wantFwd) {
		t.Fatalf("forward len = %d, want %d", len(fwd.Messages), len(wantFwd))
	}
	for i, want := range wantFwd {
		if fwd.Messages[i].ID != want {
			t.Fatalf("forward[%d] = %q, want %q", i, fwd.Messages[i].ID, want)
		}
	}

	// Backward pagination anchored on m3 with Before: 5, After: 0 -> [m1, m2, m3], HasOlder=false, HasNewer=true
	bwd, err := st.GetContextWindow(ctx, GetContextOptions{
		Chat:      "Chat Window",
		MessageID: "m3",
		Before:    5,
		After:     0,
	})
	if err != nil {
		t.Fatalf("GetContextWindow backward failed: %v", err)
	}
	if bwd.HasOlder || !bwd.HasNewer {
		t.Fatalf("backward flags = (older=%v, newer=%v), want (false, true)", bwd.HasOlder, bwd.HasNewer)
	}
	wantBwd := []string{"m1", "m2", "m3"}
	if len(bwd.Messages) != len(wantBwd) {
		t.Fatalf("backward len = %d, want %d", len(bwd.Messages), len(wantBwd))
	}
	for i, want := range wantBwd {
		if bwd.Messages[i].ID != want {
			t.Fatalf("backward[%d] = %q, want %q", i, bwd.Messages[i].ID, want)
		}
	}

	if _, err := st.GetContextWindow(ctx, GetContextOptions{Chat: "Chat Window", MessageID: "missing", Before: 2, After: 2}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing message, got %v", err)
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
