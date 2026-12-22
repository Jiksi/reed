package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/migrations"
	_ "modernc.org/sqlite"
)

func TestV1ToV2UpgradeAndPerChatRetention(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")

	rawDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath))
	if err != nil {
		t.Fatal(err)
	}
	initSQL, err := migrations.FS.ReadFile("001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rawDB.ExecContext(ctx, string(initSQL)); err != nil {
		t.Fatal(err)
	}
	jidPerm := "628111111111@s.whatsapp.net"
	jidShort := "628222222222@s.whatsapp.net"
	if _, err := rawDB.ExecContext(ctx, `
		INSERT INTO allowed_chats (jid, label) VALUES (?, 'Permanen'), (?, 'Sebentar')
	`, jidPerm, jidShort); err != nil {
		t.Fatal(err)
	}
	_ = rawDB.Close()

	st, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open(v1 db) failed: %v", err)
	}
	defer st.Close()

	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jidPerm, Label: "Permanen", MaxAgeDays: -1}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jidShort, Label: "Sebentar", MaxAgeDays: 7}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	twentyDaysAgo := time.Now().AddDate(0, 0, -20).Unix()

	msgs := []MessageRecord{
		{ID: "p1", ChatJID: jidPerm, SenderName: "A", Timestamp: twentyDaysAgo, Text: "Arsip lama permanen https://example.com/a", MsgType: "text", URLs: `["https://example.com/a"]`},
		{ID: "s1", ChatJID: jidShort, SenderName: "B", Timestamp: twentyDaysAgo, Text: "Sudah expired 7d", MsgType: "text"},
		{ID: "s2", ChatJID: jidShort, SenderName: "B", Timestamp: now - 60, Text: "Baru saja", MsgType: "text"},
	}
	for _, m := range msgs {
		inserted, err := st.SaveMessageCounted(ctx, m)
		if err != nil || !inserted {
			t.Fatalf("SaveMessageCounted(%s) = (%v, %v)", m.ID, inserted, err)
		}
	}

	permMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Permanen", Limit: 10})
	if err != nil || len(permMsgs) != 1 || permMsgs[0].ID != "p1" {
		t.Fatalf("expected p1 in Permanen, got %+v, err=%v", permMsgs, err)
	}

	shortMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Sebentar", Limit: 10})
	if err != nil || len(shortMsgs) != 1 || shortMsgs[0].ID != "s2" {
		t.Fatalf("expected only s2 in Sebentar, got %+v, err=%v", shortMsgs, err)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{JID: "628333333333@s.whatsapp.net", Name: "Kontak Baru", LastMessageAt: now, Source: "message"}); err != nil {
		t.Fatal(err)
	}
	dir, err := st.ListDirectory(ctx, "", "", "")
	if err != nil || len(dir) < 3 {
		t.Fatalf("ListDirectory = %d entries, err=%v", len(dir), err)
	}

	stats, err := st.GetChatStats(ctx, "Permanen", Scope{})
	if err != nil || stats.TotalMessages != 1 {
		t.Fatalf("GetChatStats = %+v, err=%v", stats, err)
	}

	links, err := st.ListSharedLinks(ctx, ListLinksOptions{Chat: "Permanen"})
	if err != nil || len(links) != 1 || links[0].URL != "https://example.com/a" {
		t.Fatalf("ListSharedLinks = %+v, err=%v", links, err)
	}

	exp, label, err := st.ExportMessages(ctx, "*", nil, nil)
	if err != nil || label != "all-whitelisted-chats" || len(exp) != 2 {
		t.Fatalf("ExportMessages = (%d, %q, %v)", len(exp), label, err)
	}
}

func TestTokensAndSyncJobs(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if _, err := st.CreateToken(ctx, "cli", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", []string{"*"}, 30); err != nil {
		t.Fatal(err)
	}
	list, err := st.ListTokens(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "cli" {
		t.Fatalf("ListTokens = %+v, err=%v", list, err)
	}
	removed, err := st.RevokeToken(ctx, "cli")
	if err != nil || !removed {
		t.Fatalf("RevokeToken = (%v, %v)", removed, err)
	}

	job, err := st.CreateSyncJob(ctx, "123@g.us", 5, "running")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishSyncJob(ctx, job.ID, "completed", 5, 120, time.Now().Unix(), ""); err != nil {
		t.Fatal(err)
	}
	jobs, err := st.ListSyncJobs(ctx, 10)
	if err != nil || len(jobs) != 1 || jobs[0].MessagesAdded != 120 {
		t.Fatalf("ListSyncJobs = %+v, err=%v", jobs, err)
	}
}

func TestResetAccountAndAllData(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jid := "628123456789@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jid, Label: "Klien"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{JID: jid, Name: "Klien", Source: "contacts"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{ID: "m1", ChatJID: jid, Timestamp: time.Now().Unix(), Text: "halo", MsgType: "text"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateToken(ctx, "ai", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", []string{"*"}, 90); err != nil {
		t.Fatal(err)
	}

	if err := st.ResetAccountData(ctx); err != nil {
		t.Fatalf("ResetAccountData failed: %v", err)
	}
	stats, err := st.GetStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.AllowedChats != 0 || stats.DiscoveredChats != 0 || stats.TotalMessages != 0 {
		t.Fatalf("expected account data cleared, got %+v", stats)
	}
	if stats.ActiveTokens != 1 {
		t.Fatalf("expected token preserved after ResetAccountData, got %d", stats.ActiveTokens)
	}

	if err := st.ResetAllData(ctx); err != nil {
		t.Fatalf("ResetAllData failed: %v", err)
	}
	stats2, err := st.GetStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats2.ActiveTokens != 0 {
		t.Fatalf("expected tokens cleared after ResetAllData, got %d", stats2.ActiveTokens)
	}
}

func TestContactNamePriorityAndBackfill(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jid := "628123456789@s.whatsapp.net"
	if !IsPlaceholderName("+62∙∙∙∙∙∙∙∙89", jid, "628123456789") {
		t.Fatal("expected masked phone to be placeholder")
	}
	if !IsPlaceholderName("628123456789", jid, "628123456789") {
		t.Fatal("expected raw phone to be placeholder")
	}
	if IsPlaceholderName("Budi Santoso", jid, "628123456789") {
		t.Fatal("expected real name not to be placeholder")
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:    jid,
		Name:   "+62∙∙∙∙∙∙∙∙89",
		Phone:  "628123456789",
		Source: "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "m1",
		ChatJID:   jid,
		SenderJID: jid,
		Timestamp: time.Now().Unix(),
		Text:      "Halo",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:    jid,
		Name:   "Budi Santoso",
		Phone:  "628123456789",
		Source: "contacts",
	}); err != nil {
		t.Fatal(err)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:    jid,
		Name:   "budi_99",
		Phone:  "628123456789",
		Source: "pushname",
	}); err != nil {
		t.Fatal(err)
	}

	entry, ok, err := st.GetDirectoryEntry(ctx, jid)
	if err != nil || !ok {
		t.Fatalf("GetDirectoryEntry = (%+v, %v, %v)", entry, ok, err)
	}
	if entry.Name != "Budi Santoso" {
		t.Fatalf("expected Budi Santoso preserved over pushname, got %q", entry.Name)
	}

	updated, err := st.BackfillSenderNames(ctx, map[string]string{jid: "Budi Santoso"})
	if err != nil || updated != 1 {
		t.Fatalf("BackfillSenderNames = (%d, %v), want (1, nil)", updated, err)
	}

	var gotSender string
	if err := st.DB().QueryRowContext(ctx, `SELECT sender_name FROM messages WHERE id = 'm1'`).Scan(&gotSender); err != nil {
		t.Fatal(err)
	}
	if gotSender != "Budi Santoso" {
		t.Fatalf("expected backfilled sender_name 'Budi Santoso', got %q", gotSender)
	}
}

func TestPruneUnchattedContactsAndGroupMembers(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{JID: "628100000001@s.whatsapp.net", Name: "Stranger Phonebook", Source: "contacts"}); err != nil {
		t.Fatal(err)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{JID: "628100000002@s.whatsapp.net", Phone: "628100000002", LastMessageAt: time.Now().Unix(), Source: "history_sync"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateDirectoryContactName(ctx, "628100000002@s.whatsapp.net", "Teman Chat", "628100000002", "contacts"); err != nil {
		t.Fatal(err)
	}

	if err := st.UpdateDirectoryContactName(ctx, "628100000003@s.whatsapp.net", "Tidak Pernah Chat", "628100000003", "contacts"); err != nil {
		t.Fatal(err)
	}

	dir, err := st.ListDirectory(ctx, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(dir) != 1 || dir[0].JID != "628100000002@s.whatsapp.net" || dir[0].Name != "Teman Chat" {
		t.Fatalf("unexpected ListDirectory = %+v", dir)
	}

	pruned, err := st.PruneUnchattedContacts(ctx)
	if err != nil || pruned != 1 {
		t.Fatalf("PruneUnchattedContacts = (%d, %v), want (1, nil)", pruned, err)
	}

	grp := "120363000000@g.us"
	if err := st.ReplaceGroupMembers(ctx, grp, []string{"628100000002@s.whatsapp.net", "628100000003@s.whatsapp.net"}); err != nil {
		t.Fatal(err)
	}
	members, err := st.GetGroupMembers(ctx, grp)
	if err != nil || len(members) != 2 {
		t.Fatalf("GetGroupMembers = (%+v, %v)", members, err)
	}

	chatJID := "628100000002@s.whatsapp.net"
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:           chatJID,
		AnchorMsgID:   "NEW_MSG",
		AnchorTS:      2000,
		LastMessageAt: 2000,
		Source:        "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:           chatJID,
		AnchorMsgID:   "OLD_MSG",
		AnchorTS:      1000,
		LastMessageAt: 1000,
		Source:        "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	entry, ok, err := st.GetDirectoryEntry(ctx, chatJID)
	if err != nil || !ok {
		t.Fatal(err)
	}
	if entry.AnchorMsgID != "NEW_MSG" || entry.AnchorTS != 2000 {
		t.Fatalf("expected newest anchor NEW_MSG@2000 preserved, got %s@%d", entry.AnchorMsgID, entry.AnchorTS)
	}
}

func TestGapCursorLifecycleAndPurge(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	chatJID := "120363000000000001@g.us"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: chatJID, Label: "Grup Uji"}); err != nil {
		t.Fatal(err)
	}

	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "M_OLD_1",
		ChatJID:   chatJID,
		SenderJID: "628111@s.whatsapp.net",
		Timestamp: 1000,
		Text:      "pesan lama",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:             chatJID,
		Name:            "Grup Uji",
		IsGroup:         true,
		LastMessageAt:   5000,
		AnchorMsgID:     "ANCHOR_5000",
		AnchorSenderJID: "628222@s.whatsapp.net",
		AnchorTS:        5000,
		Source:          "history_sync",
	}); err != nil {
		t.Fatal(err)
	}

	entry, ok, err := st.GetDirectoryEntry(ctx, chatJID)
	if err != nil || !ok {
		t.Fatalf("GetDirectoryEntry = (%+v, %v, %v)", entry, ok, err)
	}
	if !entry.HasRecentGap {
		t.Fatalf("expected HasRecentGap=true for AnchorTS=%d vs NewestMessageAt=%d", entry.AnchorTS, entry.NewestMessageAt)
	}

	if err := st.SaveGapCursor(ctx, chatJID, "CURSOR_4000", "628222@s.whatsapp.net", 4000, false, 1000); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "M_NEW_5000",
		ChatJID:   chatJID,
		SenderJID: "628222@s.whatsapp.net",
		Timestamp: 5000,
		Text:      "pesan terbaru chunk 1",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	entry, ok, err = st.GetDirectoryEntry(ctx, chatJID)
	if err != nil || !ok {
		t.Fatal(err)
	}
	if !entry.HasRecentGap || entry.GapCursorMsgID != "CURSOR_4000" || entry.GapTargetTS != 1000 {
		t.Fatalf("expected active resumable gap cursor, got HasRecentGap=%v, cursor=%q, target=%d",
			entry.HasRecentGap, entry.GapCursorMsgID, entry.GapTargetTS)
	}

	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "M_GAP_4800",
		ChatJID:   chatJID + "_quiet",
		SenderJID: "628222@s.whatsapp.net",
		Timestamp: 4800,
		Text:      "quiet anchor neighbor",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}
	quietJID := chatJID + "_quiet"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: quietJID, Label: "Quiet Chat"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:           quietJID,
		Name:          "Quiet Chat",
		IsGroup:       true,
		LastMessageAt: 5000,
		AnchorMsgID:   "ANCHOR_5000",
		AnchorTS:      5000,
		Source:        "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CompleteGapSync(ctx, quietJID, "ANCHOR_5000"); err != nil {
		t.Fatal(err)
	}
	quietEntry, ok, err := st.GetDirectoryEntry(ctx, quietJID)
	if err != nil || !ok {
		t.Fatal(err)
	}
	if quietEntry.HasRecentGap {
		t.Fatalf("expected HasRecentGap=false after CompleteGapSync on quiet chat, got %+v", quietEntry)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:           quietJID,
		LastMessageAt: 7000,
		AnchorMsgID:   "ANCHOR_7000",
		AnchorTS:      7000,
		Source:        "history_sync",
	}); err != nil {
		t.Fatal(err)
	}
	quietEntry, ok, err = st.GetDirectoryEntry(ctx, quietJID)
	if err != nil || !ok || !quietEntry.HasRecentGap {
		t.Fatalf("expected HasRecentGap=true after newer anchor ANCHOR_7000, got %+v (ok=%v, err=%v)", quietEntry, ok, err)
	}

	if err := st.CompleteGapSync(ctx, chatJID, "ANCHOR_5000"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PurgeChat(ctx, chatJID); err != nil {
		t.Fatal(err)
	}
	purgedEntry, ok, err := st.GetDirectoryEntry(ctx, chatJID)
	if err != nil || !ok {
		t.Fatal(err)
	}
	if purgedEntry.GapSyncedAnchorID != "" || purgedEntry.GapCursorMsgID != "" || !purgedEntry.HasRecentGap {
		t.Fatalf("expected gap state cleared after PurgeChat (and HasRecentGap=true because NewestMessageAt=0), got %+v", purgedEntry)
	}
}

func TestMentionReplacementBackfillAndFTS(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	nameMap := map[string]string{
		"100000000000001": "Andi",
		"6281234567890":   "Budi Santoso",
		"999999999999":    "+62∙∙∙∙∙∙99",
	}
	got, changed := ReplaceMentionsInText("@100000000000001 tolong kabari @6281234567890 dan @999999999999 ya, email user@1234567890 jangan ubah", nameMap)
	if !changed {
		t.Fatal("expected ReplaceMentionsInText to report changed=true")
	}
	want := "@Andi tolong kabari @Budi Santoso dan @999999999999 ya, email user@1234567890 jangan ubah"
	if got != want {
		t.Fatalf("ReplaceMentionsInText = %q, want %q", got, want)
	}

	groupJID := "120363000000000001@g.us"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: groupJID, Label: "Grup Proyek"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:         "M_MENTION_1",
		ChatJID:    groupJID,
		SenderJID:  "628111111111@s.whatsapp.net",
		SenderName: "Rudi",
		Timestamp:  time.Now().Unix(),
		Text:       "mas @100000000000001 piye kabare",
		MsgType:    "text",
	}); err != nil {
		t.Fatal(err)
	}

	updated, err := st.BackfillMentions(ctx, map[string]string{
		"100000000000001": "Andi",
	})
	if err != nil || updated != 1 {
		t.Fatalf("BackfillMentions = (%d, %v), want (1, nil)", updated, err)
	}

	hits, err := st.Search(ctx, SearchOptions{Query: "Andi", Limit: 10})
	if err != nil || len(hits) != 1 {
		t.Fatalf("Search('Andi') after BackfillMentions = (%+v, %v), want 1 hit", hits, err)
	}
	if hits[0].Text != "mas @Andi piye kabare" {
		t.Fatalf("expected backfilled mention text, got %q", hits[0].Text)
	}

	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:    "6281200000001@s.whatsapp.net",
		Name:   "Andi",
		Phone:  "6281200000001",
		Source: "contacts",
	}); err != nil {
		t.Fatal(err)
	}
	if resolved := st.LookupNameByUserID(ctx, "6281200000001"); resolved != "Andi" {
		t.Fatalf("LookupNameByUserID = %q, want Andi", resolved)
	}
}

func TestChatMsgStatsLifecycleAndFastPaths(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "stats.db")
	st, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}

	jidWL := "628111111111@s.whatsapp.net"
	jidOther := "628222222222@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jidWL, Label: "WL Chat", MaxAgeDays: 10}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertDirectoryChat(ctx, DirectoryEntry{
		JID:         jidWL,
		Name:        "WL Chat",
		AnchorMsgID: "ANCHOR_NEW",
		AnchorTS:    time.Now().Unix() + 600,
		Source:      "history_sync",
	}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	oldTS := now - 20*86400
	recentTS := now - 120
	for _, m := range []MessageRecord{
		{ID: "w1", ChatJID: jidWL, SenderName: "A", Timestamp: oldTS, Text: "old", MsgType: "text"},
		{ID: "w2", ChatJID: jidWL, SenderName: "A", Timestamp: recentTS, Text: "recent", MsgType: "text"},
		{ID: "o1", ChatJID: jidOther, SenderName: "B", Timestamp: recentTS, Text: "other", MsgType: "text"},
	} {
		if err := st.SaveMessage(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	wlEntries, err := st.ListDirectory(ctx, "", "", "true")
	if err != nil || len(wlEntries) != 1 {
		t.Fatalf("ListDirectory(whitelisted=true) = (%d, %v), want 1", len(wlEntries), err)
	}
	e := wlEntries[0]
	if e.MessageCount != 2 || e.OldestMessageAt != oldTS || e.NewestMessageAt != recentTS || !e.HasRecentGap {
		t.Fatalf("unexpected whitelisted entry stats: %+v", e)
	}

	single, ok, err := st.GetDirectoryEntry(ctx, jidWL)
	if err != nil || !ok || single.MessageCount != 2 || single.Label != "WL Chat" {
		t.Fatalf("GetDirectoryEntry = (%+v, %v, %v)", single, ok, err)
	}

	if err := st.RunRetention(ctx, 90, 180); err != nil {
		t.Fatal(err)
	}
	single, ok, err = st.GetDirectoryEntry(ctx, jidWL)
	if err != nil || !ok || single.MessageCount != 1 || single.OldestMessageAt != recentTS {
		t.Fatalf("after RunRetention GetDirectoryEntry = (%+v, %v, %v)", single, ok, err)
	}

	// Verify startup backfill repairs missing chat_msg_stats
	if _, err := st.DB().ExecContext(ctx, `DELETE FROM chat_msg_stats`); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	st2, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()

	repaired, ok, err := st2.GetDirectoryEntry(ctx, jidWL)
	if err != nil || !ok || repaired.MessageCount != 1 || repaired.NewestMessageAt != recentTS {
		t.Fatalf("after reopen backfill GetDirectoryEntry = (%+v, %v, %v)", repaired, ok, err)
	}

	if _, err := st2.PurgeChat(ctx, jidWL); err != nil {
		t.Fatal(err)
	}
	purged, ok, err := st2.GetDirectoryEntry(ctx, jidWL)
	if err != nil || !ok || purged.MessageCount != 0 {
		t.Fatalf("after PurgeChat GetDirectoryEntry = (%+v, %v, %v)", purged, ok, err)
	}

	if err := st2.ResetAccountData(ctx); err != nil {
		t.Fatal(err)
	}
	var statsRows int
	if err := st2.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM chat_msg_stats`).Scan(&statsRows); err != nil || statsRows != 0 {
		t.Fatalf("expected 0 chat_msg_stats rows after ResetAccountData, got %d (err=%v)", statsRows, err)
	}
}

func TestGetMessagesDirectQueryAndPlan(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jidPerm := "628100000001@s.whatsapp.net"
	jidGlobal := "628100000002@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jidPerm, Label: "Perm", MaxAgeDays: -1}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: jidGlobal, Label: "Glob", MaxAgeDays: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().ExecContext(ctx, `UPDATE settings SET value = '5' WHERE key = 'max_age_days'`); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	tenDaysAgo := now - 10*86400
	recent := now - 60
	for _, m := range []MessageRecord{
		{ID: "p1", ChatJID: jidPerm, SenderName: "A", Timestamp: tenDaysAgo, Text: "perm old", MsgType: "text"},
		{ID: "p2", ChatJID: jidPerm, SenderName: "A", Timestamp: recent, Text: "perm new", MsgType: "text"},
		{ID: "g1", ChatJID: jidGlobal, SenderName: "B", Timestamp: tenDaysAgo, Text: "glob expired", MsgType: "text"},
		{ID: "g2", ChatJID: jidGlobal, SenderName: "B", Timestamp: recent, Text: "glob recent", MsgType: "text"},
	} {
		if err := st.SaveMessage(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	// Perm allows 10d old message when unrestricted, but Scope{MaxAgeDays: 3} clamps it
	permAll, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Perm", Limit: 10})
	if err != nil || len(permAll) != 2 {
		t.Fatalf("Perm unrestricted = %d, err=%v", len(permAll), err)
	}
	permScoped, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Perm", Limit: 10, Scope: Scope{MaxAgeDays: 3}})
	if err != nil || len(permScoped) != 1 || permScoped[0].ID != "p2" {
		t.Fatalf("Perm scoped 3d = %+v, err=%v", permScoped, err)
	}

	// Global 5d excludes 10d old message
	globMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Glob", Limit: 10})
	if err != nil || len(globMsgs) != 1 || globMsgs[0].ID != "g2" {
		t.Fatalf("Glob = %+v, err=%v", globMsgs, err)
	}

	// Verify EXPLAIN QUERY PLAN uses idx_msg_chat_ts with no temp B-tree sort
	rows, err := st.DB().QueryContext(ctx, `
		EXPLAIN QUERY PLAN
		SELECT r.id FROM messages r
		WHERE r.account_id = ? AND r.chat_jid = ? AND r.ts >= ?
		ORDER BY r.ts DESC
		LIMIT 50
	`, DefaultAccountID, jidPerm, tenDaysAgo)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var details []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		details = append(details, detail)
	}
	joined := ""
	for _, d := range details {
		joined += d + "\n"
	}
	if !containsSubstr(joined, "idx_msg_chat_ts") || containsSubstr(joined, "TEMP B-TREE") {
		t.Fatalf("unexpected query plan for GetMessages: %s", joined)
	}
}

func containsSubstr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && func() bool {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	}())
}

func TestDirectoryExcludesUnchattedGroupMembersAndEmptyHistorySync(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	now := time.Now().Unix()
	groupJID := "120363999000@g.us"
	unchattedGroupMember := "628200000001@s.whatsapp.net"
	emptyHistDM := "628200000002@s.whatsapp.net"
	whitelistedGroupMember := "628200000003@s.whatsapp.net"
	chattedDM := "628200000004@s.whatsapp.net"
	storedMsgDM := "628200000005@s.whatsapp.net"

	seed := []DirectoryEntry{
		{JID: groupJID, Name: "Grup Tanpa Pesan", IsGroup: true, Source: "groups"},
		{JID: unchattedGroupMember, Name: "Member Grup Saja", Phone: "628200000001", Source: "group_member"},
		{JID: emptyHistDM, Name: "Sync Kosong", Phone: "628200000002", Source: "history_sync"},
		{JID: whitelistedGroupMember, Name: "Member Whitelisted", Phone: "628200000003", Source: "group_member"},
		{JID: chattedDM, Name: "DM Aktif", Phone: "628200000004", LastMessageAt: now, Source: "history_sync"},
		{JID: storedMsgDM, Name: "DM Ada Pesan", Phone: "628200000005", Source: "group_member"},
	}
	for _, e := range seed {
		if err := st.UpsertDirectoryChat(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: whitelistedGroupMember, Label: "Member Whitelisted"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "msg-stored-1",
		ChatJID:   storedMsgDM,
		SenderJID: storedMsgDM,
		Timestamp: now - 60,
		Text:      "halo dm",
		MsgType:   "text",
	}); err != nil {
		t.Fatal(err)
	}

	dir, err := st.ListDirectory(ctx, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool, len(dir))
	for _, e := range dir {
		seen[e.JID] = true
	}
	if len(dir) != 4 {
		t.Fatalf("ListDirectory len = %d, want 4: %+v", len(dir), dir)
	}
	for _, want := range []string{groupJID, whitelistedGroupMember, chattedDM, storedMsgDM} {
		if !seen[want] {
			t.Fatalf("expected %s visible in ListDirectory, got %+v", want, dir)
		}
	}
	for _, hidden := range []string{unchattedGroupMember, emptyHistDM} {
		if seen[hidden] {
			t.Fatalf("expected %s hidden from ListDirectory, got %+v", hidden, dir)
		}
	}

	counts, err := st.GetDirectoryCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts.All != 4 || counts.Group != 1 || counts.DM != 3 || counts.Whitelisted != 1 {
		t.Fatalf("unexpected DirectoryCounts: %+v", counts)
	}

	stats, err := st.GetStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.DiscoveredChats != 4 {
		t.Fatalf("GetStats().DiscoveredChats = %d, want 4", stats.DiscoveredChats)
	}

	pruned, err := st.PruneUnchattedContacts(ctx)
	if err != nil || pruned != 2 {
		t.Fatalf("PruneUnchattedContacts = (%d, %v), want (2, nil)", pruned, err)
	}
	for _, kept := range []string{groupJID, whitelistedGroupMember, chattedDM, storedMsgDM} {
		if _, ok, err := st.GetDirectoryEntry(ctx, kept); err != nil || !ok {
			t.Fatalf("expected %s preserved after prune, got (ok=%v, err=%v)", kept, ok, err)
		}
	}
	for _, removed := range []string{unchattedGroupMember, emptyHistDM} {
		if _, ok, err := st.GetDirectoryEntry(ctx, removed); err != nil || ok {
			t.Fatalf("expected %s deleted by prune, got (ok=%v, err=%v)", removed, ok, err)
		}
	}
}

func TestMediaBackfillStore(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, t.TempDir()+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	chatA := "6281110001@s.whatsapp.net"
	chatB := "6281110002@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: chatA, Label: "Chat A", DownloadMedia: false}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{JID: chatB, Label: "Chat B", DownloadMedia: true}); err != nil {
		t.Fatal(err)
	}

	if err := st.SaveMessage(ctx, MessageRecord{
		ID:        "img-missing",
		ChatJID:   chatA,
		Timestamp: 1700000100,
		MsgType:   "image",
		MediaMeta: `{"direct_path":"/v/t62/1","media_key":"AAAA","media_type":"image"}`,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		ID:             "img-present",
		ChatJID:        chatB,
		Timestamp:      1700000200,
		MsgType:        "image",
		MediaLocalPath: "default/chatB/img-present.jpg",
		MediaMeta:      `{"direct_path":"/v/t62/2","media_key":"BBBB","media_type":"image"}`,
	}); err != nil {
		t.Fatal(err)
	}

	enabled, err := st.EnableDownloadMediaForAllWhitelisted(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("EnableDownloadMediaForAllWhitelisted = %d, want 1", enabled)
	}

	pending, err := st.ListMissingMediaMessages(ctx, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].ID != "img-missing" {
		t.Fatalf("ListMissingMediaMessages = %+v, want [img-missing]", pending)
	}
}
