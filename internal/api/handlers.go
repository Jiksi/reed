package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/internal/store"
	"github.com/go-chi/chi/v5"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiMessage struct {
	ID            string   `json:"id"`
	Chat          string   `json:"chat"`
	Sender        string   `json:"sender"`
	FromMe        bool     `json:"from_me"`
	Timestamp     string   `json:"timestamp"`
	Type          string   `json:"type"`
	Text          string   `json:"text"`
	ReplyToID     string   `json:"reply_to_id,omitempty"`
	MediaFilename string   `json:"media_filename,omitempty"`
	MediaMimetype string   `json:"media_mimetype,omitempty"`
	URLs          []string `json:"urls,omitempty"`
}

type apiSearchResult struct {
	apiMessage
	Snippet string `json:"snippet"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorEnvelope{
		Error: errorBody{Code: code, Message: msg},
	})
}

func (s *Server) toAPIMessage(m store.MessageView) apiMessage {
	text := m.Text
	if s.cfg.Redactor != nil {
		text = s.cfg.Redactor.SanitizeOutput(text)
	}
	return apiMessage{
		ID:            m.ID,
		Chat:          m.Chat,
		Sender:        m.Sender,
		FromMe:        m.FromMe,
		Timestamp:     time.Unix(m.Timestamp, 0).Format(time.RFC3339),
		Type:          m.Type,
		Text:          text,
		ReplyToID:     m.ReplyToID,
		MediaFilename: m.MediaFilename,
		MediaMimetype: m.MediaMimetype,
		URLs:          m.URLs,
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	connected := false
	if s.cfg.WAControl != nil {
		connected = s.cfg.WAControl.IsConnected()
	} else if s.cfg.WAStatus != nil {
		connected = s.cfg.WAStatus.IsConnected()
	}
	if r.URL.Query().Get("detail") == "1" && !connected {
		writeError(w, http.StatusServiceUnavailable, "wa_disconnected", "whatsapp client disconnected")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"wa_connected": connected,
	})
}

func (s *Server) handleListChats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}

	chats, err := s.cfg.Store.ListChats(r.Context(), q, limit, ScopeFromContext(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list chats")
		return
	}
	if chats == nil {
		chats = []store.ChatSummary{}
	}
	setAuditCount(r.Context(), len(chats))
	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(chats),
		"chats": chats,
	})
}

func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	chatParam, err := url.PathUnescape(chi.URLParam(r, "chat"))
	if err != nil || strings.TrimSpace(chatParam) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat parameter")
		return
	}

	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}
	before, err := parseOptionalTime(r.URL.Query().Get("before"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid before parameter")
		return
	}
	after, err := parseOptionalTime(r.URL.Query().Get("after"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid after parameter")
		return
	}

	msgs, err := s.cfg.Store.GetMessages(r.Context(), store.GetMessagesOptions{
		Chat:    chatParam,
		MsgType: r.URL.Query().Get("msg_type"),
		Limit:   limit,
		Before:  before,
		After:   after,
		Scope:   ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to fetch messages")
		return
	}

	out := make([]apiMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, s.toAPIMessage(m))
	}
	setAuditCount(r.Context(), len(out))
	writeJSON(w, http.StatusOK, map[string]any{
		"chat":     chatParam,
		"count":    len(out),
		"messages": out,
	})
}

func (s *Server) handleGetChatStats(w http.ResponseWriter, r *http.Request) {
	chatParam, err := url.PathUnescape(chi.URLParam(r, "chat"))
	if err != nil || strings.TrimSpace(chatParam) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat parameter")
		return
	}

	stats, err := s.cfg.Store.GetChatStats(r.Context(), chatParam, ScopeFromContext(r.Context()))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to compute stats")
		return
	}
	setAuditCount(r.Context(), 1)
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "missing required query parameter q")
		return
	}
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}
	since, err := parseOptionalTime(r.URL.Query().Get("since"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid since parameter")
		return
	}
	until, err := parseOptionalTime(r.URL.Query().Get("until"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid until parameter")
		return
	}

	results, err := s.cfg.Store.Search(r.Context(), store.SearchOptions{
		Query:   q,
		Chat:    r.URL.Query().Get("chat"),
		From:    r.URL.Query().Get("from"),
		MsgType: r.URL.Query().Get("msg_type"),
		Since:   since,
		Until:   until,
		Limit:   limit,
		Scope:   ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "search failed")
		return
	}

	out := make([]apiSearchResult, 0, len(results))
	for _, res := range results {
		snip := res.Snippet
		if s.cfg.Redactor != nil {
			snip = s.cfg.Redactor.Redact(snip)
		}
		out = append(out, apiSearchResult{
			apiMessage: s.toAPIMessage(res.MessageView),
			Snippet:    snip,
		})
	}
	setAuditCount(r.Context(), len(out))
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"count":   len(out),
		"results": out,
	})
}

func (s *Server) handleGetContext(w http.ResponseWriter, r *http.Request) {
	msgID := strings.TrimSpace(chi.URLParam(r, "id"))
	chatParam := strings.TrimSpace(r.URL.Query().Get("chat"))
	if msgID == "" || chatParam == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "missing required chat or message id")
		return
	}
	before, err := parseOptionalInt(r.URL.Query().Get("before"), 5)
	if err != nil || before < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid before parameter")
		return
	}
	after, err := parseOptionalInt(r.URL.Query().Get("after"), 5)
	if err != nil || after < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid after parameter")
		return
	}

	msgs, err := s.cfg.Store.GetContext(r.Context(), store.GetContextOptions{
		Chat:      chatParam,
		MessageID: msgID,
		Before:    before,
		After:     after,
		Scope:     ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "message or chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to fetch context")
		return
	}

	out := make([]apiMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, s.toAPIMessage(m))
	}
	setAuditCount(r.Context(), len(out))
	writeJSON(w, http.StatusOK, map[string]any{
		"chat":       chatParam,
		"message_id": msgID,
		"count":      len(out),
		"messages":   out,
	})
}

func (s *Server) handleListLinks(w http.ResponseWriter, r *http.Request) {
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}
	since, err := parseOptionalTime(r.URL.Query().Get("since"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid since parameter")
		return
	}
	until, err := parseOptionalTime(r.URL.Query().Get("until"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid until parameter")
		return
	}

	links, err := s.cfg.Store.ListSharedLinks(r.Context(), store.ListLinksOptions{
		Chat:  r.URL.Query().Get("chat"),
		Query: r.URL.Query().Get("q"),
		Since: since,
		Until: until,
		Limit: limit,
		Scope: ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list links")
		return
	}
	if links == nil {
		links = []store.SharedLink{}
	}
	for i := range links {
		if s.cfg.Redactor != nil {
			links[i].Context = s.cfg.Redactor.SanitizeOutput(links[i].Context)
			links[i].URL = s.cfg.Redactor.Redact(links[i].URL)
		}
	}
	setAuditCount(r.Context(), len(links))
	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(links),
		"links": links,
	})
}

func parseOptionalInt(raw string, def int) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return def, nil
	}
	return strconv.Atoi(raw)
}

func parseOptionalTime(raw string) (*int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	ts, err := store.ParseTimeParam(raw, time.Now())
	if err != nil {
		return nil, err
	}
	return &ts, nil
}
