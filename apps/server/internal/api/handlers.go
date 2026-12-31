package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/Jiksi/reed/apps/server/internal/version"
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
	AccountID       string                  `json:"account_id,omitempty"`
	Account         string                  `json:"account,omitempty"`
	ID              string                  `json:"id"`
	Chat            string                  `json:"chat"`
	Groups          []string                `json:"groups,omitempty"`
	Sender          string                  `json:"sender"`
	FromMe          bool                    `json:"from_me"`
	Timestamp       string                  `json:"timestamp"`
	Type            string                  `json:"type"`
	Text            string                  `json:"text"`
	ReplyToID       string                  `json:"reply_to_id,omitempty"`
	MediaFilename   string                  `json:"media_filename,omitempty"`
	MediaMimetype   string                  `json:"media_mimetype,omitempty"`
	MediaSize       int64                   `json:"media_size,omitempty"`
	HasMedia        bool                    `json:"has_media,omitempty"`
	MediaStorage    string                  `json:"media_storage,omitempty"`
	URLs            []string                `json:"urls,omitempty"`
	Edited          bool                    `json:"edited,omitempty"`
	EditedAt        string                  `json:"edited_at,omitempty"`
	Pinned          bool                    `json:"pinned,omitempty"`
	Reactions       []store.MessageReaction `json:"reactions,omitempty"`
	Forwarded       bool                    `json:"forwarded,omitempty"`
	ForwardingScore int                     `json:"forwarding_score,omitempty"`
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
	var editedAt string
	if m.EditedAt > 0 {
		editedAt = time.Unix(m.EditedAt, 0).Format(time.RFC3339)
	}
	return apiMessage{
		AccountID:       m.AccountID,
		Account:         m.Account,
		ID:              m.ID,
		Chat:            m.Chat,
		Groups:          m.Groups,
		Sender:          m.Sender,
		FromMe:          m.FromMe,
		Timestamp:       time.Unix(m.Timestamp, 0).Format(time.RFC3339),
		Type:            m.Type,
		Text:            text,
		ReplyToID:       m.ReplyToID,
		MediaFilename:   m.MediaFilename,
		MediaMimetype:   m.MediaMimetype,
		MediaSize:       m.MediaSize,
		HasMedia:        m.MediaLocalPath != "",
		MediaStorage:    mediastore.StorageKind(m.MediaLocalPath),
		URLs:            m.URLs,
		Edited:          m.IsEdited,
		EditedAt:        editedAt,
		Pinned:          m.IsPinned,
		Reactions:       m.Reactions,
		Forwarded:       m.IsForwarded,
		ForwardingScore: m.ForwardingScore,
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
	payload := map[string]any{
		"status":       "ok",
		"version":      version.Version,
		"wa_connected": connected,
	}
	if s.cfg.AccountMgr != nil {
		accConn, accTotal := s.cfg.AccountMgr.ConnectedCounts()
		payload["accounts_connected"] = accConn
		payload["accounts_total"] = accTotal
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleListChats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	group := r.URL.Query().Get("group")
	account := r.URL.Query().Get("account")
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}

	scope := ScopeFromContext(r.Context())
	chats, err := s.cfg.Store.ListChatsFiltered(r.Context(), store.ListChatsOptions{
		Account: account,
		Query:   q,
		Group:   group,
		Limit:   limit,
		Scope:   scope,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list chats")
		return
	}
	if chats == nil {
		chats = []store.ChatSummary{}
	}
	authGroups, _ := s.cfg.Store.AuthorizedGroups(r.Context(), scope)
	authAccounts, _ := s.cfg.Store.AuthorizedAccounts(r.Context(), scope)
	setAuditCount(r.Context(), len(chats))
	resp := map[string]any{
		"count": len(chats),
		"chats": chats,
	}
	if len(authGroups) > 0 {
		resp["groups"] = authGroups
	}
	if len(authAccounts) > 0 {
		resp["accounts"] = authAccounts
	}
	writeJSON(w, http.StatusOK, resp)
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
		Account: r.URL.Query().Get("account"),
		Chat:    chatParam,
		MsgType: r.URL.Query().Get("msg_type"),
		Limit:   limit,
		Before:  before,
		After:   after,
		Scope:   ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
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

	stats, err := s.cfg.Store.GetChatStatsWithAccount(r.Context(), r.URL.Query().Get("account"), chatParam, ScopeFromContext(r.Context()))
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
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
		Account: r.URL.Query().Get("account"),
		Query:   q,
		Chat:    r.URL.Query().Get("chat"),
		Group:   r.URL.Query().Get("group"),
		From:    r.URL.Query().Get("from"),
		MsgType: r.URL.Query().Get("msg_type"),
		Since:   since,
		Until:   until,
		Limit:   limit,
		Scope:   ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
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
		Account:   r.URL.Query().Get("account"),
		Chat:      chatParam,
		MessageID: msgID,
		Before:    before,
		After:     after,
		Scope:     ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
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
		Account: r.URL.Query().Get("account"),
		Chat:    r.URL.Query().Get("chat"),
		Group:   r.URL.Query().Get("group"),
		Query:   r.URL.Query().Get("q"),
		Since:   since,
		Until:   until,
		Limit:   limit,
		Scope:   ScopeFromContext(r.Context()),
	})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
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

func (s *Server) handleGetMessageMedia(w http.ResponseWriter, r *http.Request) {
	chatParam, err := url.PathUnescape(chi.URLParam(r, "chat"))
	if err != nil || strings.TrimSpace(chatParam) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat parameter")
		return
	}
	msgID, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(msgID) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid message id")
		return
	}

	info, err := s.cfg.Store.GetMessageMediaWithAccount(r.Context(), r.URL.Query().Get("account"), chatParam, msgID, ScopeFromContext(r.Context()))
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "media not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to lookup media")
		return
	}

	storageKind := mediastore.StorageKind(info.StorageRef)
	_, bucket, key := mediastore.ParseRef(info.StorageRef)

	if r.URL.Query().Get("meta") == "1" || r.URL.Query().Get("format") == "info" {
		meta := map[string]any{
			"account_id": info.AccountID,
			"account":    info.Account,
			"chat":       info.ChatLabel,
			"message_id": info.MessageID,
			"type":       info.MsgType,
			"storage":    storageKind,
		}
		if info.Filename != "" {
			meta["media_filename"] = info.Filename
		}
		if info.Mimetype != "" {
			meta["media_mimetype"] = info.Mimetype
		}
		if info.Size > 0 {
			meta["media_size"] = info.Size
		}
		if storageKind == "crate" {
			meta["storage_bucket"] = bucket
			meta["storage_key"] = key
		}
		if dlURL, expiresSec, ok := s.buildSignedMediaURL(
			s.requestOrigin(r),
			info,
			TokenNameFromContext(r.Context()),
			ScopeFromContext(r.Context()),
		); ok {
			meta["download_url"] = dlURL
			meta["download_url_expires_seconds"] = expiresSec
		}
		setAuditCount(r.Context(), 1)
		writeJSON(w, http.StatusOK, meta)
		return
	}

	s.serveMediaObject(w, r, info, false)
}

func formatDownloadMediaAuditParams(chat, messageID, accountID, account string) string {
	params := fmt.Sprintf("chat=%s&id=%s", chat, messageID)
	if accountID != "" && accountID != store.DefaultAccountID {
		acc := strings.TrimSpace(account)
		if acc == "" {
			acc = accountID
		}
		params += "&account=" + acc
	}
	return params
}

func (s *Server) handleSignedMediaDownload(w http.ResponseWriter, r *http.Request) {
	setAuditEndpoint(r.Context(), auditEndpointDownloadMedia)
	setAuditParams(r.Context(), "")

	if s.mediaSigner == nil || s.cfg.Store == nil {
		writeError(w, http.StatusNotFound, "not_found", "media downloads unavailable")
		return
	}

	rawToken := strings.TrimSpace(chi.URLParam(r, "token"))
	claims, err := s.mediaSigner.Verify(rawToken)
	if err != nil {
		if errors.Is(err, mediastore.ErrExpiredDownloadToken) {
			writeError(w, http.StatusUnauthorized, "expired_download_token", "download link has expired")
			return
		}
		writeError(w, http.StatusUnauthorized, "invalid_download_token", "invalid download link")
		return
	}

	auditTok := claims.TokenName
	if auditTok == "" {
		auditTok = "signed-media"
	}
	setAuditTokenName(r.Context(), auditTok)
	setAuditParams(r.Context(), formatDownloadMediaAuditParams(claims.ChatJID, claims.MessageID, claims.AccountID, ""))

	claims.Scope.IncludePaused = false
	info, err := s.cfg.Store.GetMessageMediaWithAccount(r.Context(), claims.AccountID, claims.ChatJID, claims.MessageID, claims.Scope)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusNotFound, "not_found", "media not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to lookup media")
		return
	}

	setResolvedAuditParams := func(m store.MessageMediaInfo) {
		chatLabel := strings.TrimSpace(m.ChatLabel)
		if chatLabel == "" {
			chatLabel = m.ChatJID
		}
		setAuditParams(r.Context(), formatDownloadMediaAuditParams(chatLabel, m.MessageID, m.AccountID, m.Account))
	}
	setResolvedAuditParams(info)

	if s.cfg.AuthMiddleware == nil && s.cfg.DynamicAuth != nil {
		liveScope, ok := s.cfg.DynamicAuth.ScopeByName(claims.TokenName)
		if !ok {
			writeError(w, http.StatusUnauthorized, "invalid_download_token", "download token is no longer valid")
			return
		}
		liveScope.IncludePaused = false
		liveInfo, liveErr := s.cfg.Store.GetMessageMediaWithAccount(r.Context(), claims.AccountID, claims.ChatJID, claims.MessageID, liveScope)
		if errors.Is(liveErr, store.ErrNotFound) || errors.Is(liveErr, store.ErrAmbiguousChat) {
			writeError(w, http.StatusNotFound, "not_found", "media not found")
			return
		}
		if liveErr != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "failed to lookup media")
			return
		}
		info = liveInfo
		setResolvedAuditParams(info)
	}

	if info.AccountID != claims.AccountID || info.ChatJID != claims.ChatJID || info.MessageID != claims.MessageID {
		writeError(w, http.StatusNotFound, "not_found", "media not found")
		return
	}

	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	s.serveMediaObject(w, r, info, true)
}

func (s *Server) serveMediaObject(w http.ResponseWriter, r *http.Request, info store.MessageMediaInfo, asAttachment bool) {
	if s.cfg.MediaStore == nil {
		writeError(w, http.StatusNotFound, "not_found", "media storage is disabled")
		return
	}

	storageKind := mediastore.StorageKind(info.StorageRef)
	disposition := "inline"
	if asAttachment {
		disposition = "attachment"
	}

	rc, size, ct, localAbs, err := s.cfg.MediaStore.Open(r.Context(), info.StorageRef)
	if errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound, "not_found", "media file missing")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "media_error", "failed to load media object")
		return
	}
	if localAbs != "" {
		_ = rc.Close()
		if info.Mimetype != "" {
			w.Header().Set("Content-Type", info.Mimetype)
		} else if ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		if info.Filename != "" {
			w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, filepath.Base(info.Filename)))
		}
		w.Header().Set("X-Reed-Media-Storage", storageKind)
		setAuditCount(r.Context(), 1)
		http.ServeFile(w, r, localAbs)
		return
	}
	defer rc.Close()

	respCT := info.Mimetype
	if respCT == "" {
		respCT = ct
	}
	if respCT == "" {
		respCT = "application/octet-stream"
	}
	w.Header().Set("Content-Type", respCT)
	if size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	} else if info.Size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	}
	if info.Filename != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, filepath.Base(info.Filename)))
	}
	w.Header().Set("X-Reed-Media-Storage", storageKind)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
	setAuditCount(r.Context(), 1)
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
