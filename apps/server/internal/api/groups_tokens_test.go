package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

func TestAdminGroupsAndEditableDynamicTokenScopes(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jidA := "628111111111@s.whatsapp.net"
	jidB := "628222222222@s.whatsapp.net"
	jidC := "628333333333@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{
		{JID: jidA, Label: "Client A"},
		{JID: jidB, Label: "Client B"},
		{JID: jidC, Label: "Family"},
	}, 90); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "a1", ChatJID: jidA, SenderName: "Client A", Timestamp: now - 30, Text: "deploy OTP 123456 https://a.example", URLs: `["https://a.example"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "b1", ChatJID: jidB, SenderName: "Client B", Timestamp: now - 20, Text: "deploy https://b.example", URLs: `["https://b.example"]`, MsgType: "text"})
	_ = st.SaveMessage(ctx, store.MessageRecord{ID: "c1", ChatJID: jidC, SenderName: "Family", Timestamp: now - 10, Text: "deploy https://c.example", URLs: `["https://c.example"]`, MsgType: "text"})

	dynAuth, err := NewDynamicAuth(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	paused := false
	srv, err := NewServer(ServerConfig{
		Listen:       "127.0.0.1:8787",
		Store:        st,
		Redactor:     privacy.NewRedactor(true, true, nil, 1000),
		WAStatus:     stubWAStatus{connected: true},
		DynamicAuth:  dynAuth,
		AuditEnabled: true,
		PauseChecker: func() bool { return paused },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Create two groups via Admin API.
	createGroup := func(name, color string) store.ChatGroup {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"name": name, "color": color})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/groups", bytes.NewReader(body)))
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST /api/admin/groups (%s) = %d: %s", name, rec.Code, rec.Body.String())
		}
		var g store.ChatGroup
		if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	workGrp := createGroup("work", "blue")
	secretGrp := createGroup("secret", "rose")

	// Assign Client A to BOTH work and secret; Family to secret.
	assignGroups := func(jid string, ids []string) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"group_ids": ids})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/chats/"+url.PathEscape(jid)+"/groups", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT chat groups = %d: %s", rec.Code, rec.Body.String())
		}
	}
	assignGroups(jidA, []string{workGrp.ID, secretGrp.ID})
	assignGroups(jidC, []string{secretGrp.ID})

	// 2. Create a token scoped ONLY to the work group.
	tokBody, _ := json.Marshal(map[string]any{
		"name":         "work-bot",
		"groups":       []string{workGrp.ID},
		"max_age_days": 30,
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/admin/tokens", bytes.NewReader(tokBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/admin/tokens = %d: %s", rec.Code, rec.Body.String())
	}
	var createTokResp struct {
		Token  string            `json:"token"`
		Record store.TokenRecord `json:"record"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createTokResp); err != nil {
		t.Fatal(err)
	}
	rawToken := createTokResp.Token

	// 3. Call GET /chats with work-bot -> sees only Client A, groups=["work"] (never "secret").
	req := httptest.NewRequest(http.MethodGet, "/chats", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats = %d: %s", rec.Code, rec.Body.String())
	}
	var chatsResp struct {
		Count  int                 `json:"count"`
		Groups []string            `json:"groups"`
		Chats  []store.ChatSummary `json:"chats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &chatsResp); err != nil {
		t.Fatal(err)
	}
	if chatsResp.Count != 1 || chatsResp.Chats[0].Label != "Client A" {
		t.Fatalf("unexpected /chats response: %+v", chatsResp)
	}
	if len(chatsResp.Groups) != 1 || chatsResp.Groups[0] != "work" {
		t.Fatalf("unexpected authorized groups: %v", chatsResp.Groups)
	}
	if len(chatsResp.Chats[0].Groups) != 1 || chatsResp.Chats[0].Groups[0] != "work" {
		t.Fatalf("leaked out-of-scope group on chat: %v", chatsResp.Chats[0].Groups)
	}

	// Probing ?group=secret returns 0 results.
	req = httptest.NewRequest(http.MethodGet, "/search?q=deploy&group=secret", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /search?group=secret = %d", rec.Code)
	}
	var probeSearch struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &probeSearch)
	if probeSearch.Count != 0 {
		t.Fatalf("out-of-scope group probe returned count=%d, want 0", probeSearch.Count)
	}

	// 4. Dynamically add Client B to work group -> SAME token immediately sees Client B!
	assignGroups(jidB, []string{workGrp.ID})
	req = httptest.NewRequest(http.MethodGet, "/search?q=deploy&group=work", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /search?group=work = %d: %s", rec.Code, rec.Body.String())
	}
	var searchResp struct {
		Count   int               `json:"count"`
		Results []apiSearchResult `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &searchResp); err != nil {
		t.Fatal(err)
	}
	if searchResp.Count != 2 {
		t.Fatalf("search in work group count = %d, want 2", searchResp.Count)
	}
	// Verify redaction still applies.
	for _, r := range searchResp.Results {
		if r.Chat == "Client A" && bytes.Contains([]byte(r.Text), []byte("123456")) {
			t.Fatalf("OTP was not redacted: %q", r.Text)
		}
	}

	// 5. Edit token scope in place via PATCH /api/admin/tokens/work-bot (add Family directly) without rotating secret!
	patchBody, _ := json.Marshal(map[string]any{
		"chats":        []string{"Family"},
		"groups":       []string{workGrp.ID},
		"max_age_days": 7,
	})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/admin/tokens/work-bot", bytes.NewReader(patchBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/admin/tokens/work-bot = %d: %s", rec.Code, rec.Body.String())
	}

	// Same rawToken now reads Family too via GET /links!
	req = httptest.NewRequest(http.MethodGet, "/links", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /links after token edit = %d: %s", rec.Code, rec.Body.String())
	}
	var linksResp struct {
		Count int                `json:"count"`
		Links []store.SharedLink `json:"links"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &linksResp); err != nil {
		t.Fatal(err)
	}
	if linksResp.Count != 3 {
		t.Fatalf("GET /links count = %d, want 3 (A + B + Family)", linksResp.Count)
	}

	// 6. Rename work -> clients via PATCH /api/admin/groups/{id}
	renameBody, _ := json.Marshal(map[string]string{"name": "clients", "color": "emerald"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/admin/groups/"+workGrp.ID, bytes.NewReader(renameBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/admin/groups = %d: %s", rec.Code, rec.Body.String())
	}

	// Verify GET /links?group=clients works with the SAME token!
	req = httptest.NewRequest(http.MethodGet, "/links?group=clients", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /links?group=clients = %d", rec.Code)
	}
	linksResp = struct {
		Count int                `json:"count"`
		Links []store.SharedLink `json:"links"`
	}{}
	_ = json.Unmarshal(rec.Body.Bytes(), &linksResp)
	if linksResp.Count != 2 {
		t.Fatalf("GET /links?group=clients count = %d, want 2", linksResp.Count)
	}

	// 7. Admin directory filter by group works.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/directory?group=clients", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/directory?group=clients = %d", rec.Code)
	}
	var dirResp struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dirResp)
	if dirResp.Count != 2 {
		t.Fatalf("admin directory ?group=clients count = %d, want 2", dirResp.Count)
	}

	// 8. Pause guard and GET-only method guard remain strictly enforced.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/chats?group=clients", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /chats = %d, want 405", rec.Code)
	}
	paused = true
	req = httptest.NewRequest(http.MethodGet, "/chats?group=clients", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused GET /chats = %d, want 503", rec.Code)
	}
}
