package store

import (
	"context"
	"testing"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
)

func TestStoreSchemaAndReadableMessagesView(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer st.Close()

	allowedJID := "628123456789@s.whatsapp.net"
	otherJID := "628999999999@s.whatsapp.net"

	if err := st.SyncConfig(ctx, []privacy.ChatEntry{
		{JID: allowedJID, Label: "Klien A"},
	}, 30); err != nil {
		t.Fatalf("SyncConfig failed: %v", err)
	}

	now := time.Now().Unix()
	oldTs := time.Now().AddDate(0, 0, -45).Unix()

	records := []MessageRecord{
		{ID: "m1", ChatJID: allowedJID, SenderJID: allowedJID, SenderName: "Klien A", Timestamp: now, Text: "alamat kantor di Jl Sudirman", MsgType: "text"},
		{ID: "m2", ChatJID: allowedJID, SenderJID: allowedJID, SenderName: "Klien A", Timestamp: oldTs, Text: "pesan lama sekali", MsgType: "text"},
		{ID: "m3", ChatJID: otherJID, SenderJID: otherJID, SenderName: "Lain", Timestamp: now, Text: "pesan rahasia", MsgType: "text"},
	}
	for _, r := range records {
		if err := st.SaveMessage(ctx, r); err != nil {
			t.Fatalf("SaveMessage(%s) failed: %v", r.ID, err)
		}
	}

	// Idempotent duplicate insert
	if err := st.SaveMessage(ctx, records[0]); err != nil {
		t.Fatalf("duplicate SaveMessage failed: %v", err)
	}

	// Only m1 should appear in readable_messages
	rows, err := st.DB().QueryContext(ctx, `SELECT id, text FROM readable_messages`)
	if err != nil {
		t.Fatalf("query readable_messages failed: %v", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id, text string
		if err := rows.Scan(&id, &text); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if len(ids) != 1 || ids[0] != "m1" {
		t.Fatalf("readable_messages ids = %v, want [m1]", ids)
	}

	// UpdateMessageText should update FTS5 via trigger
	if err := st.UpdateMessageText(ctx, allowedJID, "m1", "alamat baru di Balikpapan"); err != nil {
		t.Fatalf("UpdateMessageText failed: %v", err)
	}
	var count int
	if err := st.DB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM messages_fts
		JOIN readable_messages r ON r.rid = messages_fts.rowid
		WHERE messages_fts MATCH 'Balikpapan'
	`).Scan(&count); err != nil {
		t.Fatalf("FTS5 query failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("FTS5 match count after edit = %d, want 1", count)
	}
}
