package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestMultiAccountAdminAndScopedAIAPI(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		Store:        st,
		Redactor:     privacy.NewRedactor(true, true, nil, 1000),
		WAStatus:     stubWAStatus{connected: true},
		DynamicAuth:  dynAuth,
		AuditEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Create a second WhatsApp account via Admin API.
	accBody, _ := json.Marshal(map[string]string{"name": "Work", "color": "blue"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/accounts", bytes.NewReader(accBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/admin/accounts = %d: %s", rec.Code, rec.Body.String())
	}
	var workAcc adminAccountView
	if err := json.Unmarshal(rec.Body.Bytes(), &workAcc); err != nil {
		t.Fatal(err)
	}

	// Whitelist identical chat label "Finance" on BOTH Default and Work accounts.
	sharedJID := "628111111111@s.whatsapp.net"
	wlBody, _ := json.Marshal(map[string]any{
		"updates": []map[string]any{
			{"account_id": store.DefaultAccountID, "jid": sharedJID, "whitelisted": true, "label": "Finance"},
			{"account_id": workAcc.ID, "jid": sharedJID, "whitelisted": true, "label": "Finance"},
		},
	})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/whitelist", bytes.NewReader(wlBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/admin/whitelist = %d: %s", rec.Code, rec.Body.String())
	}

	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, store.MessageRecord{
		AccountID: store.DefaultAccountID, ID: "m1", ChatJID: sharedJID,
		SenderName: "Finance", Timestamp: now - 30, Text: "personal budget OTP 999888 https://personal.budget",
		URLs: `["https://personal.budget"]`, MsgType: "text",
	})
	_ = st.SaveMessage(ctx, store.MessageRecord{
		AccountID: workAcc.ID, ID: "m1", ChatJID: sharedJID,
		SenderName: "Finance", Timestamp: now - 20, Text: "company budget invoice https://work.budget",
		URLs: `["https://work.budget"]`, MsgType: "text",
	})

	// 2. Create two tokens: one wildcard (*), one scoped strictly to Work account.
	createToken := func(payload map[string]any) string {
		t.Helper()
		b, _ := json.Marshal(payload)
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/admin/tokens", bytes.NewReader(b)))
		if r.Code != http.StatusCreated {
			t.Fatalf("POST /api/admin/tokens = %d: %s", r.Code, r.Body.String())
		}
		var out struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Token
	}
	allTok := createToken(map[string]any{"name": "all-agent", "chats": []string{"*"}, "max_age_days": 90})
	workTok := createToken(map[string]any{"name": "work-agent", "accounts": []string{workAcc.ID}, "max_age_days": 90})

	// 3. Wildcard token: GET /chats/{chat}/messages without ?account returns 409 ambiguous_chat.
	req := httptest.NewRequest(http.MethodGet, "/chats/"+url.PathEscape("Finance")+"/messages", nil)
	req.Header.Set("Authorization", "Bearer "+allTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("ambiguous GET /chats/Finance/messages = %d, want 409: %s", rec.Code, rec.Body.String())
	}

	// Disambiguated with ?account=Default -> returns personal message with OTP redacted.
	req = httptest.NewRequest(http.MethodGet, "/chats/"+url.PathEscape("Finance")+"/messages?account=Default", nil)
	req.Header.Set("Authorization", "Bearer "+allTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats/Finance/messages?account=Default = %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "999888") {
		t.Fatalf("OTP was not redacted in multi-account response: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "personal budget") {
		t.Fatalf("expected personal budget message, got: %s", rec.Body.String())
	}

	// 4. Work-only token: GET /chats only shows Work account metadata (never leaks "Default").
	req = httptest.NewRequest(http.MethodGet, "/chats", nil)
	req.Header.Set("Authorization", "Bearer "+workTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats (workTok) = %d: %s", rec.Code, rec.Body.String())
	}
	var chatsResp struct {
		Count    int                 `json:"count"`
		Accounts []string            `json:"accounts"`
		Chats    []store.ChatSummary `json:"chats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &chatsResp); err != nil {
		t.Fatal(err)
	}
	if chatsResp.Count != 1 || chatsResp.Chats[0].Account != "Work" {
		t.Fatalf("unexpected workTok /chats: %+v", chatsResp)
	}
	if len(chatsResp.Accounts) != 1 || chatsResp.Accounts[0] != "Work" {
		t.Fatalf("unexpected authorized accounts metadata: %v", chatsResp.Accounts)
	}

	// Work-only token reads "Finance" without ?account unambiguously!
	req = httptest.NewRequest(http.MethodGet, "/chats/Finance/stats", nil)
	req.Header.Set("Authorization", "Bearer "+workTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"account":"Work"`) {
		t.Fatalf("workTok /chats/Finance/stats = %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Pause Work account via Admin API -> AI search with allTok returns ONLY Default message!
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/accounts/"+workAcc.ID+"/pause", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/admin/accounts/%s/pause = %d: %s", workAcc.ID, rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/search?q=budget", nil)
	req.Header.Set("Authorization", "Bearer "+allTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /search?q=budget = %d: %s", rec.Code, rec.Body.String())
	}
	var searchResp struct {
		Count   int               `json:"count"`
		Results []apiSearchResult `json:"results"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &searchResp)
	if searchResp.Count != 1 || searchResp.Results[0].Account != "Default" {
		t.Fatalf("paused Work account leaked into AI search: %+v", searchResp)
	}

	// 6. Admin directory filtering by ?account=Work returns 1 entry.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?account="+workAcc.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/directory?account=Work = %d: %s", rec.Code, rec.Body.String())
	}
	var dirResp struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dirResp)
	if dirResp.Count != 1 {
		t.Fatalf("admin directory ?account=Work count = %d, want 1", dirResp.Count)
	}

	// 7. GET-only guard remains strictly enforced.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/chats?account=Work", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /chats = %d, want 405", rec.Code)
	}
}
