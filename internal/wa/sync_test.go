package wa

import (
	"context"
	"testing"

	"github.com/Jiksi/reed/internal/store"
)

func TestResolveGapStateAllStates(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	mgr := NewSyncManager(nil, st, nil, nil)

	// Case A: zero-message chat -> inGap=false (handled by resolveAnchorInfo dir fallback).
	zeroJID := "628111111111@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: zeroJID, Label: "Zero Chat"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:             zeroJID,
		Name:            "Zero Chat",
		LastMessageAt:   5000,
		AnchorMsgID:     "ZERO_ANCHOR",
		AnchorSenderJID: zeroJID,
		AnchorTS:        5000,
		Source:          "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, inGap, err := mgr.resolveGapState(ctx, zeroJID); err != nil || inGap {
		t.Fatalf("zero-message chat: resolveGapState = (inGap=%v, err=%v), want (false, nil)", inGap, err)
	}

	// Case B: no gap when NewestMessageAt is within 60s of AnchorTS.
	noGapJID := "628222222222@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: noGapJID, Label: "Up To Date"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:        "MSG_4970",
		ChatJID:   noGapJID,
		SenderJID: noGapJID,
		Timestamp: 4970,
		Text:      "terbaru",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:           noGapJID,
		Name:          "Up To Date",
		LastMessageAt: 5000,
		AnchorMsgID:   "ANCHOR_5000",
		AnchorTS:      5000,
		Source:        "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, inGap, err := mgr.resolveGapState(ctx, noGapJID); err != nil || inGap {
		t.Fatalf("no-gap chat: resolveGapState = (inGap=%v, err=%v), want (false, nil)", inGap, err)
	}

	// Case C: fresh top gap when stored NewestMessageAt is >60s behind AnchorTS.
	gapJID := "120363000001@g.us"
	if err := st.UpsertAllowedChat(ctx, store.AllowedChatEntry{JID: gapJID, Label: "Gap Group"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:        "MSG_1000",
		ChatJID:   gapJID,
		SenderJID: zeroJID,
		Timestamp: 1000,
		Text:      "lama",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:             gapJID,
		Name:            "Gap Group",
		IsGroup:         true,
		LastMessageAt:   5000,
		AnchorMsgID:     "ANCHOR_5000",
		AnchorSenderJID: zeroJID,
		AnchorTS:        5000,
		AnchorFromMe:    true,
		Source:          "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	cursor, targetTS, anchorID, inGap, err := mgr.resolveGapState(ctx, gapJID)
	if err != nil || !inGap || cursor == nil {
		t.Fatalf("fresh top gap: got cursor=%v, targetTS=%d, anchorID=%q, inGap=%v, err=%v", cursor, targetTS, anchorID, inGap, err)
	}
	if cursor.ID != "ANCHOR_5000" || targetTS != 1000 || anchorID != "ANCHOR_5000" || !cursor.IsFromMe || !cursor.IsGroup {
		t.Fatalf("unexpected fresh top gap cursor: %+v targetTS=%d anchorID=%q", cursor, targetTS, anchorID)
	}

	// Case D: resumable intermediate gap cursor takes priority even after NewestMessageAt advances to 5000.
	if err := st.SaveGapCursor(ctx, gapJID, "CURSOR_3200", zeroJID, 3200, false, 1000); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:        "MSG_5000",
		ChatJID:   gapJID,
		SenderJID: zeroJID,
		Timestamp: 5000,
		Text:      "terbaru chunk 1",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	cursor, targetTS, anchorID, inGap, err = mgr.resolveGapState(ctx, gapJID)
	if err != nil || !inGap || cursor == nil {
		t.Fatalf("resumable gap cursor: got cursor=%v, inGap=%v, err=%v", cursor, inGap, err)
	}
	if cursor.ID != "CURSOR_3200" || cursor.Timestamp.Unix() != 3200 || targetTS != 1000 || anchorID != "ANCHOR_5000" {
		t.Fatalf("unexpected resumable cursor: %+v targetTS=%d anchorID=%q", cursor, targetTS, anchorID)
	}
}

func TestSelectChatsForSyncAll(t *testing.T) {
	entries := []store.DirectoryEntry{
		{JID: "unlisted@s.whatsapp.net", Whitelisted: false, AnchorMsgID: "A1", LastMessageAt: 9000},
		{JID: "unsyncable@s.whatsapp.net", Whitelisted: true, AnchorMsgID: "", MessageCount: 0, LastMessageAt: 8000},
		{JID: "active@s.whatsapp.net", Whitelisted: true, AnchorMsgID: "A2", HasRecentGap: true, LastMessageAt: 7000},
		{JID: "nogap_older@s.whatsapp.net", Whitelisted: true, MessageCount: 5, HasRecentGap: false, LastMessageAt: 4000},
		{JID: "nogap_newer@s.whatsapp.net", Whitelisted: true, AnchorMsgID: "A3", HasRecentGap: false, LastMessageAt: 6000},
		{JID: "gap_lower_ts@g.us", Whitelisted: true, AnchorMsgID: "A4", HasRecentGap: true, LastMessageAt: 3000},
		{JID: "gap_higher_ts@g.us", Whitelisted: true, AnchorMsgID: "A5", HasRecentGap: true, LastMessageAt: 5000},
	}
	activeJobs := []store.SyncJob{
		{ID: 1, ChatJID: "active@s.whatsapp.net", Status: "running"},
		{ID: 2, ChatJID: "gap_lower_ts@g.us", Status: "completed"},
	}

	// All syncable chats: gaps prioritized first (sorted by LastMessageAt DESC), then non-gaps (DESC).
	all := selectChatsForSyncAll(entries, activeJobs, false)
	if len(all) != 4 {
		t.Fatalf("selectChatsForSyncAll(onlyGaps=false) len = %d, want 4: %+v", len(all), all)
	}
	wantAll := []string{
		"gap_higher_ts@g.us",
		"gap_lower_ts@g.us",
		"nogap_newer@s.whatsapp.net",
		"nogap_older@s.whatsapp.net",
	}
	for i, w := range wantAll {
		if all[i].JID != w {
			t.Fatalf("all[%d] = %s, want %s", i, all[i].JID, w)
		}
	}

	// onlyGaps=true should include only HasRecentGap chats not currently running/queued.
	gaps := selectChatsForSyncAll(entries, activeJobs, true)
	if len(gaps) != 2 || gaps[0].JID != "gap_higher_ts@g.us" || gaps[1].JID != "gap_lower_ts@g.us" {
		t.Fatalf("selectChatsForSyncAll(onlyGaps=true) = %+v", gaps)
	}
}
