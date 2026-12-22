package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMultiAccountStorageIsolationAndDisambiguation(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Default account exists automatically and cannot be deleted when it is the only account.
	accs, err := st.ListAccounts(ctx)
	if err != nil || len(accs) != 1 || accs[0].ID != DefaultAccountID {
		t.Fatalf("initial accounts = (%+v, %v), want [default]", accs, err)
	}
	if _, err := st.DeleteAccount(ctx, DefaultAccountID); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput deleting last account, got %v", err)
	}

	workAcc, err := st.CreateAccount(ctx, "Work", "blue")
	if err != nil {
		t.Fatalf("CreateAccount(Work) failed: %v", err)
	}
	if _, err := st.CreateAccount(ctx, "work", "rose"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate case-insensitive account name err = %v, want ErrConflict", err)
	}

	// Both Default and Work have the EXACT SAME chat JID and label ("Boss").
	sharedJID := "628111111111@s.whatsapp.net"
	uniqueWorkJID := "628222222222@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{AccountID: DefaultAccountID, JID: sharedJID, Label: "Boss"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{AccountID: workAcc.ID, JID: sharedJID, Label: "Boss"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{AccountID: workAcc.ID, JID: uniqueWorkJID, Label: "Ops Team"}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	if err := st.SaveMessage(ctx, MessageRecord{
		AccountID: DefaultAccountID, ID: "msg-1", ChatJID: sharedJID,
		SenderName: "Boss", Timestamp: now - 30, Text: "personal dinner deploy https://personal.example",
		URLs: `["https://personal.example"]`, MsgType: "text",
	}); err != nil {
		t.Fatal(err)
	}
	// Same msg ID + chat_jid on a different account must NOT collide!
	if err := st.SaveMessage(ctx, MessageRecord{
		AccountID: workAcc.ID, ID: "msg-1", ChatJID: sharedJID,
		SenderName: "Boss", Timestamp: now - 20, Text: "work release deploy https://work.example",
		URLs: `["https://work.example"]`, MsgType: "text",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, MessageRecord{
		AccountID: workAcc.ID, ID: "msg-2", ChatJID: uniqueWorkJID,
		SenderName: "Ops", Timestamp: now - 10, Text: "ops deploy ready", MsgType: "text",
	}); err != nil {
		t.Fatal(err)
	}

	// Unrestricted scope: resolving "Boss" without account is ambiguous!
	if _, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Boss", Limit: 10}); !errors.Is(err, ErrAmbiguousChat) {
		t.Fatalf("ambiguous GetMessages err = %v, want ErrAmbiguousChat", err)
	}

	// Passing account disambiguates cleanly.
	workMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Account: "Work", Chat: "Boss", Limit: 10})
	if err != nil || len(workMsgs) != 1 || !strings.Contains(workMsgs[0].Text, "work release") || workMsgs[0].Account != "Work" {
		t.Fatalf("Work Boss msgs = (%+v, %v)", workMsgs, err)
	}
	defMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Account: DefaultAccountID, Chat: "Boss", Limit: 10})
	if err != nil || len(defMsgs) != 1 || !strings.Contains(defMsgs[0].Text, "personal dinner") || defMsgs[0].Account != "Default" {
		t.Fatalf("Default Boss msgs = (%+v, %v)", defMsgs, err)
	}

	// Account-scoped token: dynamically sees all chats in Work, resolves "Boss" unambiguously, and never leaks "Default".
	workScope := Scope{AllowedAccounts: []string{workAcc.ID}, EnforceScope: true}
	chats, err := st.ListChatsFiltered(ctx, ListChatsOptions{Scope: workScope, Limit: 20})
	if err != nil || len(chats) != 2 {
		t.Fatalf("workScope ListChats = (%+v, %v), want 2", chats, err)
	}
	authAccs, err := st.AuthorizedAccounts(ctx, workScope)
	if err != nil || len(authAccs) != 1 || authAccs[0] != "Work" {
		t.Fatalf("workScope AuthorizedAccounts = (%v, %v), want [Work]", authAccs, err)
	}
	// Probing Default account with Work-only token returns empty / ErrNotFound.
	probed, err := st.ListChatsFiltered(ctx, ListChatsOptions{Account: "Default", Scope: workScope, Limit: 20})
	if err != nil || len(probed) != 0 {
		t.Fatalf("probing out-of-scope account returned (%+v, %v), want empty", probed, err)
	}
	// Unambiguous resolution for Work-only token because Default's "Boss" is out of scope!
	scopedMsgs, err := st.GetMessages(ctx, GetMessagesOptions{Chat: "Boss", Scope: workScope, Limit: 10})
	if err != nil || len(scopedMsgs) != 1 || !strings.Contains(scopedMsgs[0].Text, "work release") {
		t.Fatalf("workScope GetMessages(Boss) = (%+v, %v)", scopedMsgs, err)
	}

	// Whitelisting a brand new chat on Work is dynamically visible to workScope immediately!
	newWorkJID := "628333333333@s.whatsapp.net"
	if err := st.UpsertAllowedChat(ctx, AllowedChatEntry{AccountID: workAcc.ID, JID: newWorkJID, Label: "New Client"}); err != nil {
		t.Fatal(err)
	}
	chatsAfter, err := st.ListChatsFiltered(ctx, ListChatsOptions{Scope: workScope, Limit: 20})
	if err != nil || len(chatsAfter) != 3 {
		t.Fatalf("workScope dynamic ListChats = (%d, %v), want 3", len(chatsAfter), err)
	}

	// Per-account pause hides Work from AI queries, while keeping Default readable and Admin (IncludePaused) visible.
	if err := st.SetAccountPaused(ctx, workAcc.ID, true); err != nil {
		t.Fatal(err)
	}
	aiSearch, err := st.Search(ctx, SearchOptions{Query: "deploy", Limit: 20})
	if err != nil || len(aiSearch) != 1 || aiSearch[0].AccountID != DefaultAccountID {
		t.Fatalf("AI search with Work paused = (%+v, %v), want only Default", aiSearch, err)
	}
	adminSearch, err := st.Search(ctx, SearchOptions{Query: "deploy", Limit: 20, Scope: Scope{IncludePaused: true}})
	if err != nil || len(adminSearch) != 3 {
		t.Fatalf("Admin search with Work paused = (%d, %v), want 3", len(adminSearch), err)
	}
	if err := st.SetAccountPaused(ctx, workAcc.ID, false); err != nil {
		t.Fatal(err)
	}

	// Qualified chat token scope (<account_id>::<label>) accesses ONLY that specific account's chat.
	qualScope := Scope{AllowedChats: []string{workAcc.ID + "::Boss"}, EnforceScope: true}
	qualChats, err := st.ListChatsFiltered(ctx, ListChatsOptions{Scope: qualScope, Limit: 20})
	if err != nil || len(qualChats) != 1 || qualChats[0].AccountID != workAcc.ID || qualChats[0].Label != "Boss" {
		t.Fatalf("qualified scope chats = (%+v, %v)", qualChats, err)
	}

	// Token bound to Work account gets cleaned up on DeleteAccount (stays fail-closed).
	hashHex := strings.Repeat("a", 64)
	if _, err := st.CreateTokenWithFullScope(ctx, "work-tok", hashHex, nil, nil, []string{workAcc.ID}, 30); err != nil {
		t.Fatal(err)
	}
	deleted, err := st.DeleteAccount(ctx, workAcc.ID)
	if err != nil || !deleted {
		t.Fatalf("DeleteAccount(Work) = (%v, %v), want (true, nil)", deleted, err)
	}
	// Default account data remains intact and searchable via FTS5!
	remainingSearch, err := st.Search(ctx, SearchOptions{Query: "deploy", Limit: 20})
	if err != nil || len(remainingSearch) != 1 || remainingSearch[0].AccountID != DefaultAccountID {
		t.Fatalf("after DeleteAccount(Work), search = (%+v, %v), want 1 Default hit", remainingSearch, err)
	}
	tokens, err := st.ListTokens(ctx)
	if err != nil || len(tokens) != 1 || len(tokens[0].Accounts) != 0 {
		t.Fatalf("expected work-tok accounts cleaned after DeleteAccount, got %+v (err=%v)", tokens, err)
	}
}
