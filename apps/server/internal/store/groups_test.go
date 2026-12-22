package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
)

func TestChatGroupsCRUDAndDynamicScopes(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	jidA := "628111111111@s.whatsapp.net"
	jidB := "628222222222@s.whatsapp.net"
	jidC := "628333333333@s.whatsapp.net"
	jidD := "628444444444@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{
		{JID: jidA, Label: "Chat Alpha"},
		{JID: jidB, Label: "Chat Beta"},
		{JID: jidC, Label: "Chat Gamma"},
		{JID: jidD, Label: "Chat Delta"},
	}, 90); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, MessageRecord{ID: "m1", ChatJID: jidA, SenderName: "Alice", Timestamp: now - 40, Text: "roadmap https://work.example/a", URLs: `["https://work.example/a"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, MessageRecord{ID: "m2", ChatJID: jidB, SenderName: "Bob", Timestamp: now - 30, Text: "roadmap https://work.example/b", URLs: `["https://work.example/b"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, MessageRecord{ID: "m3", ChatJID: jidC, SenderName: "Carol", Timestamp: now - 20, Text: "roadmap https://personal.example/c", URLs: `["https://personal.example/c"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, MessageRecord{ID: "m4", ChatJID: jidD, SenderName: "Dave", Timestamp: now - 10, Text: "roadmap https://secret.example/d", URLs: `["https://secret.example/d"]`, MsgType: "text"})

	// Create groups + validation checks.
	work, err := st.CreateChatGroup(ctx, "work", "blue")
	if err != nil {
		t.Fatalf("CreateChatGroup(work): %v", err)
	}
	if work.ID == "" || work.Name != "work" || work.Color != "blue" {
		t.Fatalf("unexpected work group: %+v", work)
	}
	if _, err := st.CreateChatGroup(ctx, "WORK", "emerald"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate case-insensitive group = %v, want ErrConflict", err)
	}
	if _, err := st.CreateChatGroup(ctx, "*", ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("reserved group '*' = %v, want ErrInvalidInput", err)
	}
	if _, err := st.CreateChatGroup(ctx, "ungrouped", ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("reserved group 'ungrouped' = %v, want ErrInvalidInput", err)
	}

	secret, err := st.CreateChatGroup(ctx, "secret-project", "rose")
	if err != nil {
		t.Fatalf("CreateChatGroup(secret-project): %v", err)
	}
	personal, err := st.CreateChatGroup(ctx, "personal", "emerald")
	if err != nil {
		t.Fatalf("CreateChatGroup(personal): %v", err)
	}

	// Many-to-many assignment: Chat Alpha belongs to BOTH work and secret-project.
	refs, err := st.SetChatGroups(ctx, jidA, []string{work.ID, secret.Name})
	if err != nil {
		t.Fatalf("SetChatGroups(jidA): %v", err)
	}
	if len(refs) != 2 || refs[0].Name != "secret-project" || refs[1].Name != "work" {
		t.Fatalf("unexpected jidA group refs: %+v", refs)
	}
	if err := st.AddChatToGroup(ctx, secret.ID, jidD); err != nil {
		t.Fatalf("AddChatToGroup(secret, jidD): %v", err)
	}
	if err := st.AddChatToGroup(ctx, personal.ID, jidC); err != nil {
		t.Fatalf("AddChatToGroup(personal, jidC): %v", err)
	}

	// Group-only scope: bound to work.ID.
	workScope := Scope{AllowedGroups: []string{work.ID}, EnforceScope: true}

	// 1. Initially only Chat Alpha is in work.
	chats, err := st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: workScope})
	if err != nil {
		t.Fatalf("ListChatsFiltered(workScope): %v", err)
	}
	if len(chats) != 1 || chats[0].Label != "Chat Alpha" {
		t.Fatalf("workScope chats = %+v, want [Chat Alpha]", chats)
	}
	// Privacy invariant: Chat Alpha is also in secret-project, but workScope must NEVER see "secret-project".
	if !reflect.DeepEqual(chats[0].Groups, []string{"work"}) {
		t.Fatalf("workScope leaked out-of-scope groups: got %v, want [work]", chats[0].Groups)
	}

	// Privacy invariant: probing ?group=secret-project with workScope returns 0 results (never confirms secret-project exists).
	probed, err := st.ListChatsFiltered(ctx, ListChatsOptions{Group: "secret-project", Limit: 20, Scope: workScope})
	if err != nil || len(probed) != 0 {
		t.Fatalf("probing out-of-scope group returned %+v (err=%v), want empty", probed, err)
	}
	probedSearch, err := st.Search(ctx, SearchOptions{Query: "roadmap", Group: "secret-project", Limit: 20, Scope: workScope})
	if err != nil || len(probedSearch) != 0 {
		t.Fatalf("search probing out-of-scope group returned %+v (err=%v), want empty", probedSearch, err)
	}
	probedLinks, err := st.ListSharedLinks(ctx, ListLinksOptions{Group: "secret-project", Limit: 20, Scope: workScope})
	if err != nil || len(probedLinks) != 0 {
		t.Fatalf("links probing out-of-scope group returned %+v (err=%v), want empty", probedLinks, err)
	}

	// 2. Dynamic membership: adding Chat Beta to work immediately grants workScope read access.
	if err := st.AddChatToGroup(ctx, work.ID, jidB); err != nil {
		t.Fatalf("AddChatToGroup(work, jidB): %v", err)
	}
	chats, err = st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: workScope})
	if err != nil || len(chats) != 2 {
		t.Fatalf("after adding Chat Beta, workScope chats = %+v (err=%v), want 2", chats, err)
	}
	searchHits, err := st.Search(ctx, SearchOptions{Query: "roadmap", Group: "work", Limit: 20, Scope: workScope})
	if err != nil || len(searchHits) != 2 {
		t.Fatalf("search in work group = %d (err=%v), want 2", len(searchHits), err)
	}
	for _, h := range searchHits {
		if !reflect.DeepEqual(h.Groups, []string{"work"}) {
			t.Fatalf("search hit %q groups = %v, want [work]", h.Chat, h.Groups)
		}
	}
	links, err := st.ListSharedLinks(ctx, ListLinksOptions{Group: "work", Limit: 20, Scope: workScope})
	if err != nil || len(links) != 2 {
		t.Fatalf("links in work group = %d (err=%v), want 2", len(links), err)
	}
	for _, l := range links {
		if !reflect.DeepEqual(l.Groups, []string{"work"}) {
			t.Fatalf("link %q groups = %v, want [work]", l.Chat, l.Groups)
		}
	}

	// 3. Removing Chat Beta immediately revokes access.
	if err := st.RemoveChatFromGroup(ctx, work.ID, jidB); err != nil {
		t.Fatalf("RemoveChatFromGroup: %v", err)
	}
	if _, _, err := st.ResolveChat(ctx, "Chat Beta", workScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ResolveChat(Chat Beta) after removal = %v, want ErrNotFound", err)
	}

	// 4. Renaming work -> clients keeps group-ID scope working seamlessly.
	renamed, err := st.UpdateChatGroup(ctx, work.ID, "clients", "amber")
	if err != nil {
		t.Fatalf("UpdateChatGroup(rename): %v", err)
	}
	if renamed.ID != work.ID || renamed.Name != "clients" || renamed.Color != "amber" {
		t.Fatalf("unexpected renamed group: %+v", renamed)
	}
	chats, err = st.ListChatsFiltered(ctx, ListChatsOptions{Group: "clients", Limit: 20, Scope: workScope})
	if err != nil || len(chats) != 1 || chats[0].Label != "Chat Alpha" || !reflect.DeepEqual(chats[0].Groups, []string{"clients"}) {
		t.Fatalf("after rename, workScope chats = %+v (err=%v)", chats, err)
	}

	// 5. Chat-only scope must NEVER discover any group names.
	chatOnlyScope := Scope{AllowedChats: []string{"Chat Alpha"}, EnforceScope: true}
	chats, err = st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: chatOnlyScope})
	if err != nil || len(chats) != 1 {
		t.Fatalf("chatOnlyScope chats = %+v (err=%v)", chats, err)
	}
	if len(chats[0].Groups) != 0 {
		t.Fatalf("chatOnlyScope leaked groups: %v", chats[0].Groups)
	}
	if authGrps, _ := st.AuthorizedGroups(ctx, chatOnlyScope); len(authGrps) != 0 {
		t.Fatalf("chatOnlyScope AuthorizedGroups = %v, want empty", authGrps)
	}
	if filtered, _ := st.ListChatsFiltered(ctx, ListChatsOptions{Group: "clients", Limit: 20, Scope: chatOnlyScope}); len(filtered) != 0 {
		t.Fatalf("chatOnlyScope filtered by group returned %+v, want empty", filtered)
	}

	// 6. Union scope: clients group + individual Chat Gamma.
	unionScope := Scope{AllowedChats: []string{"Chat Gamma"}, AllowedGroups: []string{work.ID}, EnforceScope: true}
	chats, err = st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: unionScope})
	if err != nil || len(chats) != 2 {
		t.Fatalf("unionScope chats = %+v (err=%v), want 2 (Alpha + Gamma)", chats, err)
	}
	for _, c := range chats {
		if c.Label == "Chat Alpha" && !reflect.DeepEqual(c.Groups, []string{"clients"}) {
			t.Fatalf("unionScope Alpha groups = %v, want [clients]", c.Groups)
		}
		if c.Label == "Chat Gamma" && len(c.Groups) != 0 {
			t.Fatalf("unionScope Gamma leaked personal group: %v", c.Groups)
		}
	}

	// 7. Unrestricted scope sees all groups.
	allChats, err := st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: Scope{AllowedChats: []string{"*"}, EnforceScope: true}})
	if err != nil || len(allChats) != 4 {
		t.Fatalf("unrestricted chats = %d (err=%v), want 4", len(allChats), err)
	}
	for _, c := range allChats {
		if c.Label == "Chat Alpha" && !reflect.DeepEqual(c.Groups, []string{"clients", "secret-project"}) {
			t.Fatalf("unrestricted Alpha groups = %v, want [clients secret-project]", c.Groups)
		}
	}

	// 8. Directory filtering by group and ungrouped.
	dirInClients, err := st.ListDirectoryFiltered(ctx, "", "all", "all", work.ID)
	if err != nil || len(dirInClients) != 1 || dirInClients[0].JID != jidA {
		t.Fatalf("ListDirectoryFiltered(clients) = %+v (err=%v)", dirInClients, err)
	}
	dirUngrouped, err := st.ListDirectoryFiltered(ctx, "", "all", "all", "ungrouped")
	if err != nil || len(dirUngrouped) != 1 || dirUngrouped[0].JID != jidB {
		t.Fatalf("ListDirectoryFiltered(ungrouped) = %+v (err=%v), want [Chat Beta]", dirUngrouped, err)
	}

	// 9. Token creation with group scope, in-place UpdateToken, and fail-closed behavior on group deletion.
	hashHex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tok, err := st.CreateTokenWithScope(ctx, "work-agent", hashHex, nil, []string{"clients"}, 30)
	if err != nil {
		t.Fatalf("CreateTokenWithScope: %v", err)
	}
	if len(tok.Chats) != 0 || !reflect.DeepEqual(tok.Groups, []string{work.ID}) {
		t.Fatalf("unexpected created token scope: %+v", tok)
	}

	updated, err := st.UpdateToken(ctx, "work-agent", []string{"Chat Gamma"}, []string{work.ID}, 14)
	if err != nil {
		t.Fatalf("UpdateToken: %v", err)
	}
	if !reflect.DeepEqual(updated.Chats, []string{"Chat Gamma"}) || !reflect.DeepEqual(updated.Groups, []string{work.ID}) || updated.MaxAgeDays != 14 {
		t.Fatalf("unexpected updated token: %+v", updated)
	}
	// Verify sha256 hash was NOT rotated.
	tokens, err := st.ListTokens(ctx)
	if err != nil || len(tokens) != 1 || tokens[0].SHA256 != hashHex {
		t.Fatalf("token sha256 changed after UpdateToken: %+v (err=%v)", tokens, err)
	}

	// Update token to group-only, then delete the group -> token becomes empty scope & fail-closed!
	if _, err := st.UpdateToken(ctx, "work-agent", nil, []string{work.ID}, 14); err != nil {
		t.Fatalf("UpdateToken(group-only): %v", err)
	}
	deleted, err := st.DeleteChatGroup(ctx, work.ID)
	if err != nil || !deleted {
		t.Fatalf("DeleteChatGroup = (%v, %v), want (true, nil)", deleted, err)
	}
	tokens, err = st.ListTokens(ctx)
	if err != nil || len(tokens) != 1 {
		t.Fatalf("ListTokens after group delete: %+v (err=%v)", tokens, err)
	}
	if len(tokens[0].Chats) != 0 || len(tokens[0].Groups) != 0 {
		t.Fatalf("token should have empty chats & groups after deleting its only group, got %+v", tokens[0])
	}
	emptyScope := Scope{AllowedChats: tokens[0].Chats, AllowedGroups: tokens[0].Groups, MaxAgeDays: tokens[0].MaxAgeDays, EnforceScope: true}
	if got, err := st.ListChatsFiltered(ctx, ListChatsOptions{Limit: 20, Scope: emptyScope}); err != nil || len(got) != 0 {
		t.Fatalf("empty enforced scope MUST deny all chats, got %+v (err=%v)", got, err)
	}
}

func TestMigrate008To009PreservesExistingTokens(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "upgrade_008_to_009.db")
	raw := openRawTestDB(t, dbPath)

	all, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, raw, all[:8]); err != nil {
		t.Fatalf("Migrate(all[:8]): %v", err)
	}
	if _, err := raw.ExecContext(ctx, `
		INSERT INTO api_tokens (name, sha256, chats_json, max_age_days, created_at)
		VALUES ('legacy-tok', 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '["Client A"]', 30, 1700000000)
	`); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()

	st, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open after 008: %v", err)
	}
	defer st.Close()

	tokens, err := st.ListTokens(ctx)
	if err != nil || len(tokens) != 1 {
		t.Fatalf("ListTokens after upgrade = %+v (err=%v)", tokens, err)
	}
	if tokens[0].Name != "legacy-tok" || !reflect.DeepEqual(tokens[0].Chats, []string{"Client A"}) || len(tokens[0].Groups) != 0 {
		t.Fatalf("unexpected upgraded token: %+v", tokens[0])
	}
}
