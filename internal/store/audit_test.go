package store

import (
	"context"
	"testing"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
)

func TestPurgePauseAndRetention(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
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

	now := time.Now().Unix()
	oldTs := time.Now().AddDate(0, 0, -100).Unix()

	_ = st.SaveMessage(ctx, MessageRecord{ID: "a1", ChatJID: jidA, Timestamp: now, Text: "alamat rahasia", MsgType: "text"})
	_ = st.SaveMessage(ctx, MessageRecord{ID: "b1", ChatJID: jidB, Timestamp: now, Text: "pesan B baru", MsgType: "text"})
	_ = st.SaveMessage(ctx, MessageRecord{ID: "b-old", ChatJID: jidB, Timestamp: oldTs, Text: "pesan B lama", MsgType: "text"})

	// Purge Klien A -> removes messages and FTS entries
	deleted, err := st.PurgeChat(ctx, "Klien A")
	if err != nil {
		t.Fatalf("PurgeChat failed: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("PurgeChat deleted = %d, want 1", deleted)
	}
	hits, err := st.Search(ctx, SearchOptions{Query: "alamat"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("expected 0 FTS hits after purge, got %d", len(hits))
	}

	// Pause/Resume
	if err := st.SetPaused(ctx, true); err != nil {
		t.Fatal(err)
	}
	paused, err := st.IsPaused(ctx)
	if err != nil || !paused {
		t.Fatalf("IsPaused = %v, err=%v; want true", paused, err)
	}
	if err := st.SetPaused(ctx, false); err != nil {
		t.Fatal(err)
	}

	// Retention removes b-old (>90 days)
	if err := st.RunRetention(ctx, 90, 180); err != nil {
		t.Fatal(err)
	}
	var totalMsgs int
	if err := st.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM messages`).Scan(&totalMsgs); err != nil {
		t.Fatal(err)
	}
	if totalMsgs != 1 {
		t.Fatalf("messages remaining after retention = %d, want 1", totalMsgs)
	}
}
