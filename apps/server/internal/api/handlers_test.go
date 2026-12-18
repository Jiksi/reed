package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
)

type stubWAStatus struct {
	connected bool
}

func (s stubWAStatus) IsConnected() bool { return s.connected }

func setupTestServer(t *testing.T, connected bool) (*Server, *store.Store) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	jidA := "628123456789@s.whatsapp.net"
	if err := st.SyncConfig(ctx, []privacy.ChatEntry{{JID: jidA, Label: "Klien A"}}, 90); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	msgs := []store.MessageRecord{
		{ID: "m1", ChatJID: jidA, SenderName: "Klien A", Timestamp: now - 30, Text: "Alamat kantor di Jl Sudirman", MsgType: "text"},
		{ID: "m2", ChatJID: jidA, SenderName: "Klien A", Timestamp: now - 20, Text: "Kode OTP kamu 123456 jangan disebar", MsgType: "text"},
		{ID: "m3", ChatJID: jidA, SenderName: "Saya", Timestamp: now - 10, Text: "Oke siap", MsgType: "text", IsFromMe: true},
	}
	for _, m := range msgs {
		if err := st.SaveMessage(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	redactor := privacy.NewRedactor(true, true, []string{"password", "pin", "cvv"}, 1000)
	srv, err := NewServer(ServerConfig{
		Listen:   "127.0.0.1:8787",
		Store:    st,
		Redactor: redactor,
		WAStatus: stubWAStatus{connected: connected},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, st
}

func TestValidateListenAddr(t *testing.T) {
	if err := ValidateListenAddr("127.0.0.1:8787"); err != nil {
		t.Fatalf("expected 127.0.0.1:8787 to be valid, got %v", err)
	}
	if err := ValidateListenAddr("localhost:8787"); err != nil {
		t.Fatalf("expected localhost:8787 to be valid, got %v", err)
	}
	for _, bad := range []string{"0.0.0.0:8787", ":8787", "192.168.1.10:8787"} {
		if err := ValidateListenAddr(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestAPIEndpoints(t *testing.T) {
	srv, st := setupTestServer(t, true)
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", rec.Code)
	}
	var healthBody struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &healthBody); err != nil {
		t.Fatalf("decode /health: %v", err)
	}
	if healthBody.Status != "ok" || healthBody.Version == "" {
		t.Fatalf("unexpected /health payload: %+v", healthBody)
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, "/search?q=alamat", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /search = %d, want 405", method, rec.Code)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages?limit=10", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats/Klien A/messages = %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats/Unknown/messages", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /chats/Unknown/messages = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search?q=OTP&chat=Klien%20A", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /search = %d: %s", rec.Code, rec.Body.String())
	}
	var searchResp struct {
		Count   int `json:"count"`
		Results []struct {
			Text    string `json:"text"`
			Snippet string `json:"snippet"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &searchResp); err != nil {
		t.Fatal(err)
	}
	if searchResp.Count != 1 || searchResp.Results[0].Text != "[REDACTED-OTP] jangan disebar" {
		t.Fatalf("unexpected search response: %+v", searchResp)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/search", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /search without q = %d, want 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/messages/m2/context?chat=Klien%20A&before=1&after=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /messages/m2/context = %d: %s", rec.Code, rec.Body.String())
	}

	now := time.Now().Unix()
	for i := 0; i < 110; i++ {
		_ = st.SaveMessage(context.Background(), store.MessageRecord{
			ID:        fmt.Sprintf("bulk-%d", i),
			ChatJID:   "628123456789@s.whatsapp.net",
			Timestamp: now + int64(i),
			Text:      "bulk",
			MsgType:   "text",
		})
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages?limit=500", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats/Klien A/messages limit=500 = %d", rec.Code)
	}
	var msgResp struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &msgResp)
	if msgResp.Count != 100 {
		t.Fatalf("expected limit clamped to 100, got %d", msgResp.Count)
	}
}

func TestAPIEdgeCasesAndRateLimit(t *testing.T) {
	srv, _ := setupTestServer(t, false)
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health?detail=1", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /health?detail=1 disconnected = %d, want 503", rec.Code)
	}

	badURLs := []string{
		"/chats?limit=abc",
		"/chats/Klien%20A/messages?limit=abc",
		"/chats/Klien%20A/messages?before=bad",
		"/chats/Klien%20A/messages?after=bad",
		"/search?q=halo&limit=abc",
		"/search?q=halo&since=bad",
		"/search?q=halo&until=bad",
		"/messages/m1/context",
		"/messages/m1/context?chat=Klien%20A&before=-1",
		"/messages/m1/context?chat=Klien%20A&after=-1",
	}
	for _, u := range badURLs {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, u, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400", u, rec.Code)
		}
	}

	limitedSrv, err := NewServer(ServerConfig{
		Listen:         "127.0.0.1:8787",
		RateLimitPerMn: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	lh := limitedSrv.Handler()
	for i := 0; i < 2; i++ {
		rec = httptest.NewRecorder()
		lh.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200", i+1, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	lh.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd request = %d, want 429", rec.Code)
	}
}

func TestEditedPinnedReactionFieldsInAPI(t *testing.T) {
	srv, st := setupTestServer(t, true)
	ctx := context.Background()
	jidA := "628123456789@s.whatsapp.net"
	editTS := time.Now().Unix()

	if _, err := st.UpdateMessageEdit(ctx, jidA, "m3", "Oke siap direvisi", "", editTS); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetMessagePinned(ctx, jidA, "m3", true); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageReaction(ctx, jidA, "m3", jidA, "Klien A", "👍"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveMessage(ctx, store.MessageRecord{
		ID:              "m4",
		ChatJID:         jidA,
		SenderName:      "Klien A",
		Timestamp:       editTS + 5,
		Text:            "pesan forward",
		MsgType:         "text",
		IsForwarded:     true,
		ForwardingScore: 6,
	}); err != nil {
		t.Fatal(err)
	}

	h := srv.Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats/Klien%20A/messages?limit=5", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chats/Klien A/messages = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Messages []apiMessage `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Messages) < 2 || resp.Messages[0].ID != "m4" || resp.Messages[1].ID != "m3" {
		t.Fatalf("unexpected messages order: %+v", resp.Messages)
	}
	m4 := resp.Messages[0]
	if !m4.Forwarded || m4.ForwardingScore != 6 {
		t.Fatalf("unexpected REST forwarded metadata: %+v", m4)
	}
	m3 := resp.Messages[1]
	if !m3.Edited || m3.EditedAt == "" || !m3.Pinned || len(m3.Reactions) != 1 || m3.Reactions[0].Emoji != "👍" {
		t.Fatalf("unexpected REST apiMessage metadata: %+v", m3)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/messages?chat=Klien%20A&limit=5", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/messages = %d: %s", rec.Code, rec.Body.String())
	}
	var adminResp struct {
		Messages []adminMessage `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &adminResp); err != nil {
		t.Fatal(err)
	}
	am4 := adminResp.Messages[0]
	if !am4.Forwarded || am4.ForwardingScore != 6 {
		t.Fatalf("unexpected adminMessage forwarded metadata: %+v", am4)
	}
	am3 := adminResp.Messages[1]
	if !am3.Edited || am3.EditedAt != editTS || !am3.Pinned || len(am3.Reactions) != 1 {
		t.Fatalf("unexpected adminMessage metadata: %+v", am3)
	}
}
