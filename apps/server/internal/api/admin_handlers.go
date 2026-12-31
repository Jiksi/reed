package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/Jiksi/reed/apps/server/internal/importer"
	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"github.com/Jiksi/reed/apps/server/internal/wa"
	"github.com/go-chi/chi/v5"
)

type adminMessage struct {
	AccountID       string                  `json:"account_id,omitempty"`
	Account         string                  `json:"account,omitempty"`
	ID              string                  `json:"id"`
	Chat            string                  `json:"chat"`
	ChatJID         string                  `json:"chat_jid"`
	Sender          string                  `json:"sender"`
	FromMe          bool                    `json:"from_me"`
	Timestamp       string                  `json:"timestamp"`
	TS              int64                   `json:"ts"`
	Type            string                  `json:"type"`
	Text            string                  `json:"text"`
	RedactedText    string                  `json:"redacted_text"`
	IsRedacted      bool                    `json:"is_redacted"`
	ReplyToID       string                  `json:"reply_to_id,omitempty"`
	MediaFilename   string                  `json:"media_filename,omitempty"`
	MediaMimetype   string                  `json:"media_mimetype,omitempty"`
	MediaSize       int64                   `json:"media_size,omitempty"`
	HasMedia        bool                    `json:"has_media"`
	MediaStorage    string                  `json:"media_storage,omitempty"`
	URLs            []string                `json:"urls,omitempty"`
	Edited          bool                    `json:"edited,omitempty"`
	EditedAt        int64                   `json:"edited_at,omitempty"`
	Pinned          bool                    `json:"pinned,omitempty"`
	Reactions       []store.MessageReaction `json:"reactions,omitempty"`
	Forwarded       bool                    `json:"forwarded,omitempty"`
	ForwardingScore int                     `json:"forwarding_score,omitempty"`
}

type adminSearchResult struct {
	adminMessage
	Snippet         string `json:"snippet"`
	RedactedSnippet string `json:"redacted_snippet"`
}

func (s *Server) toAdminMessage(m store.MessageView) adminMessage {
	redacted := m.Text
	if s.cfg.Redactor != nil {
		redacted = s.cfg.Redactor.SanitizeOutput(m.Text)
	}
	return adminMessage{
		AccountID:       m.AccountID,
		Account:         m.Account,
		ID:              m.ID,
		Chat:            m.Chat,
		ChatJID:         m.ChatJID,
		Sender:          m.Sender,
		FromMe:          m.FromMe,
		Timestamp:       time.Unix(m.Timestamp, 0).Format(time.RFC3339),
		TS:              m.Timestamp,
		Type:            m.Type,
		Text:            m.Text,
		RedactedText:    redacted,
		IsRedacted:      redacted != m.Text,
		ReplyToID:       m.ReplyToID,
		MediaFilename:   m.MediaFilename,
		MediaMimetype:   m.MediaMimetype,
		MediaSize:       m.MediaSize,
		HasMedia:        m.MediaLocalPath != "",
		MediaStorage:    mediastore.StorageKind(m.MediaLocalPath),
		URLs:            m.URLs,
		Edited:          m.IsEdited,
		EditedAt:        m.EditedAt,
		Pinned:          m.IsPinned,
		Reactions:       m.Reactions,
		Forwarded:       m.IsForwarded,
		ForwardingScore: m.ForwardingScore,
	}
}

func (s *Server) currentWAStatus() wa.StatusSnapshot {
	if s.cfg.WAControl != nil {
		return s.cfg.WAControl.Status()
	}
	connected := false
	if s.cfg.WAStatus != nil {
		connected = s.cfg.WAStatus.IsConnected()
	}
	state := "disconnected"
	if connected {
		state = "connected"
	}
	return wa.StatusSnapshot{State: state}
}

type adminAccountView struct {
	store.Account
	Status         wa.StatusSnapshot `json:"status"`
	SessionDisplay string            `json:"session_display,omitempty"`
}

func (s *Server) listAdminAccounts(ctx context.Context) ([]adminAccountView, error) {
	if s.cfg.Store == nil {
		return []adminAccountView{}, nil
	}
	accounts, err := s.cfg.Store.ListAccounts(ctx)
	if err != nil {
		return nil, err
	}
	var statusMap map[string]wa.StatusSnapshot
	if s.cfg.AccountMgr != nil {
		statusMap = s.cfg.AccountMgr.AllStatuses()
	}
	out := make([]adminAccountView, 0, len(accounts))
	for _, acc := range accounts {
		var st wa.StatusSnapshot
		if statusMap != nil {
			if found, ok := statusMap[acc.ID]; ok {
				st = found
			} else {
				st = wa.StatusSnapshot{AccountID: acc.ID, State: "disconnected", Phone: acc.Phone, PushName: acc.PushName}
			}
		} else if acc.ID == store.DefaultAccountID {
			st = s.currentWAStatus()
			st.AccountID = acc.ID
		} else {
			st = wa.StatusSnapshot{AccountID: acc.ID, State: "disconnected", Phone: acc.Phone, PushName: acc.PushName}
		}
		if st.Phone == "" {
			st.Phone = acc.Phone
		}
		if st.PushName == "" {
			st.PushName = acc.PushName
		}
		sessionDisp := "data/sessions/" + acc.ID + ".db"
		if acc.ID == store.DefaultAccountID {
			sessionDisp = "data/session.db"
		}
		if s.cfg.AccountMgr != nil {
			sessionDisp = s.cfg.AccountMgr.SessionDisplayPathFor(acc)
		}
		out = append(out, adminAccountView{
			Account:        acc,
			Status:         st,
			SessionDisplay: sessionDisp,
		})
	}
	return out, nil
}

func (s *Server) reloadFilterFromStore(ctx context.Context) error {
	return s.reloadFilterForAccount(ctx, "")
}

func (s *Server) reloadFilterForAccount(ctx context.Context, accountID string) error {
	if s.cfg.AccountMgr != nil {
		return s.cfg.AccountMgr.ReloadFilter(ctx, accountID)
	}
	if s.cfg.Filter == nil || s.cfg.Store == nil {
		return nil
	}
	allowed, err := s.cfg.Store.GetAllowedChatsForAccount(ctx, store.DefaultAccountID)
	if err != nil {
		return err
	}
	entries := make([]privacy.ChatEntry, 0, len(allowed))
	for _, a := range allowed {
		entries = append(entries, privacy.ChatEntry{JID: a.JID, Label: a.Label})
	}
	s.cfg.Filter.UpdateChats(entries)
	return nil
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	accountFilter := strings.TrimSpace(r.URL.Query().Get("account"))
	if strings.EqualFold(accountFilter, "all") {
		accountFilter = ""
	}
	stats, err := s.cfg.Store.GetStatsByAccount(ctx, accountFilter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jobs, err := s.cfg.Store.ListSyncJobsByAccount(ctx, accountFilter, 10)
	if err != nil {
		jobs = []store.SyncJob{}
	}
	if jobs == nil {
		jobs = []store.SyncJob{}
	}
	auditSum, err := s.cfg.Store.GetAuditSummary(ctx, 14)
	if err != nil {
		auditSum = store.AuditSummary{
			Daily:        []store.AuditDailyBucket{},
			TopEndpoints: []store.AuditEndpointStat{},
		}
	}
	accounts, err := s.listAdminAccounts(ctx)
	if err != nil {
		accounts = []adminAccountView{}
	}

	waStatus := s.currentWAStatus()
	if accountFilter != "" && s.cfg.AccountMgr != nil {
		waStatus = s.cfg.AccountMgr.AccountStatus(accountFilter)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"wa_status":     waStatus,
		"accounts":      accounts,
		"stats":         stats,
		"recent_jobs":   jobs,
		"audit_summary": auditSum,
	})
}

func (s *Server) handleAdminEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming_unsupported", "SSE streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	sendEvent := func(evtType string, payload any) {
		b, err := json.Marshal(wa.ServerEvent{
			Type:    evtType,
			Payload: payload,
			TS:      time.Now().Unix(),
		})
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", evtType, b)
		flusher.Flush()
	}

	sendEvent("wa_status", s.currentWAStatus())
	if accounts, err := s.listAdminAccounts(r.Context()); err == nil {
		sendEvent("accounts_snapshot", accounts)
	}

	if s.cfg.EventHub == nil {
		<-r.Context().Done()
		return
	}

	ch, unsub := s.cfg.EventHub.Subscribe()
	defer unsub()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case evt, open := <-ch:
			if !open {
				return
			}
			sendEvent(evt.Type, evt.Payload)
		case <-ticker.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleAdminWAStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.currentWAStatus())
}

func (s *Server) handleAdminWAConnect(w http.ResponseWriter, r *http.Request) {
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.Reconnect(context.Background()); err != nil {
		writeError(w, http.StatusInternalServerError, "wa_connect_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.currentWAStatus())
}

func (s *Server) handleAdminWALogout(w http.ResponseWriter, r *http.Request) {
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.Logout(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "wa_logout_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.currentWAStatus())
}

func (s *Server) handleAdminWARefreshDirectory(w http.ResponseWriter, r *http.Request) {
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	accountFilter := strings.TrimSpace(r.URL.Query().Get("account"))
	var count int
	var err error
	if s.cfg.AccountMgr != nil {
		count, err = s.cfg.AccountMgr.RefreshDirectoryAccount(r.Context(), accountFilter)
	} else {
		count, err = s.cfg.WAControl.RefreshDirectory(r.Context(), s.cfg.Store)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "refresh_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": count})
}

func (s *Server) handleAdminListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.listAdminAccounts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":    len(accounts),
		"accounts": accounts,
	})
}

func (s *Server) handleAdminCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}

	var acc store.Account
	var status wa.StatusSnapshot
	var err error
	if s.cfg.AccountMgr != nil {
		acc, status, err = s.cfg.AccountMgr.AddAccount(r.Context(), req.Name, req.Color)
	} else {
		acc, err = s.cfg.Store.CreateAccount(r.Context(), req.Name, req.Color)
		status = wa.StatusSnapshot{AccountID: acc.ID, State: "disconnected"}
		if err == nil && s.cfg.EventHub != nil {
			s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "created", "account_id": acc.ID})
		}
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "account_exists", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	sessionDisp := "data/sessions/" + acc.ID + ".db"
	if s.cfg.AccountMgr != nil {
		sessionDisp = s.cfg.AccountMgr.SessionDisplayPathFor(acc)
	}
	writeJSON(w, http.StatusCreated, adminAccountView{
		Account:        acc,
		Status:         status,
		SessionDisplay: sessionDisp,
	})
}

func (s *Server) handleAdminUpdateAccount(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	acc, err := s.cfg.Store.UpdateAccount(r.Context(), id, req.Name, req.Color)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "account not found")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "account_exists", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "updated", "account_id": acc.ID})
	}
	status := wa.StatusSnapshot{AccountID: acc.ID, State: "disconnected", Phone: acc.Phone, PushName: acc.PushName}
	sessionDisp := "data/sessions/" + acc.ID + ".db"
	if acc.ID == store.DefaultAccountID {
		sessionDisp = "data/session.db"
	}
	if s.cfg.AccountMgr != nil {
		status = s.cfg.AccountMgr.AccountStatus(acc.ID)
		sessionDisp = s.cfg.AccountMgr.SessionDisplayPathFor(acc)
	}
	writeJSON(w, http.StatusOK, adminAccountView{
		Account:        acc,
		Status:         status,
		SessionDisplay: sessionDisp,
	})
}

func (s *Server) handleAdminDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	if s.cfg.AccountMgr != nil {
		err = s.cfg.AccountMgr.RemoveAccount(r.Context(), id)
	} else {
		var deleted bool
		deleted, err = s.cfg.Store.DeleteAccount(r.Context(), id)
		if err == nil && !deleted {
			err = store.ErrNotFound
		}
		if err == nil {
			safeAcc := wa.SanitizePathSegment(id)
			if s.cfg.MediaStore != nil {
				_ = s.cfg.MediaStore.DeleteAccountMedia(r.Context(), safeAcc)
			} else if s.cfg.MediaDir != "" {
				_ = os.RemoveAll(filepath.Join(s.cfg.MediaDir, safeAcc))
			}
			if s.cfg.EventHub != nil {
				s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "removed", "account_id": id})
			}
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "account not found")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func (s *Server) handleAdminAccountConnect(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	if s.cfg.AccountMgr != nil {
		st, err := s.cfg.AccountMgr.ReconnectAccount(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "wa_connect_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, st)
		return
	}
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.Reconnect(context.Background()); err != nil {
		writeError(w, http.StatusInternalServerError, "wa_connect_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.currentWAStatus())
}

func (s *Server) handleAdminAccountLogout(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	if s.cfg.AccountMgr != nil {
		st, err := s.cfg.AccountMgr.LogoutAccount(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "wa_logout_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, st)
		return
	}
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.Logout(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "wa_logout_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.currentWAStatus())
}

func (s *Server) handleAdminAccountResetSession(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	if s.cfg.AccountMgr != nil {
		st, err := s.cfg.AccountMgr.ResetSessionAccount(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "reset_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"reset": "session", "account_id": id, "wa_status": st})
		return
	}
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.ResetSession(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reset": "session", "account_id": id, "wa_status": s.currentWAStatus()})
}

func (s *Server) handleAdminAccountResetData(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	acc, err := s.cfg.Store.GetAccount(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "account not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	var status wa.StatusSnapshot
	if s.cfg.AccountMgr != nil {
		status, err = s.cfg.AccountMgr.ResetSessionAccount(r.Context(), acc.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
	} else if s.cfg.WAControl != nil {
		if err := s.cfg.WAControl.ResetSession(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
		status = s.currentWAStatus()
	}
	if err := s.cfg.Store.ResetAccountDataForAccount(r.Context(), acc.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_account_failed", err.Error())
		return
	}
	safeAcc := wa.SanitizePathSegment(acc.ID)
	if s.cfg.MediaStore != nil {
		_ = s.cfg.MediaStore.DeleteAccountMedia(r.Context(), safeAcc)
	} else if s.cfg.MediaDir != "" {
		_ = os.RemoveAll(filepath.Join(s.cfg.MediaDir, safeAcc))
	}
	_ = s.reloadFilterForAccount(r.Context(), acc.ID)
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"reset": "account", "account_id": acc.ID})
		s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "reset", "account_id": acc.ID})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reset":      "account",
		"account_id": acc.ID,
		"wa_status":  status,
	})
}

func (s *Server) handleAdminSetAccountPaused(paused bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := url.PathUnescape(chi.URLParam(r, "id"))
		if err != nil || strings.TrimSpace(id) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
			return
		}
		if s.cfg.AccountMgr != nil {
			err = s.cfg.AccountMgr.SetAccountPaused(r.Context(), id, paused)
		} else {
			err = s.cfg.Store.SetAccountPaused(r.Context(), id, paused)
			if err == nil && s.cfg.EventHub != nil {
				s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "paused", "account_id": id, "paused": paused})
			}
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "account not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"account_id": id, "paused": paused})
	}
}

func (s *Server) handleAdminAccountRefreshDirectory(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid account id")
		return
	}
	if s.cfg.AccountMgr == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	count, err := s.cfg.AccountMgr.RefreshDirectoryAccount(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "account not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "refresh_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"account_id": id, "updated": count})
}

func (s *Server) handleAdminDirectory(w http.ResponseWriter, r *http.Request) {
	account := r.URL.Query().Get("account")
	q := r.URL.Query().Get("q")
	chatType := r.URL.Query().Get("type")
	wl := r.URL.Query().Get("whitelisted")
	group := r.URL.Query().Get("group")

	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 0)
	if err != nil || limit < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}
	offset, err := parseOptionalInt(r.URL.Query().Get("offset"), 0)
	if err != nil || offset < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid offset")
		return
	}

	if limit > 0 {
		if limit > 200 {
			limit = 200
		}
		page, err := s.cfg.Store.ListDirectoryPageByAccount(r.Context(), account, q, chatType, wl, group, limit, offset)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		entries := page.Entries
		if entries == nil {
			entries = []store.DirectoryEntry{}
		}
		redactDirectoryPreviews(entries, s.cfg.Redactor)
		writeJSON(w, http.StatusOK, map[string]any{
			"count":   len(entries),
			"total":   page.Total,
			"limit":   limit,
			"offset":  offset,
			"counts":  page.Counts,
			"entries": entries,
		})
		return
	}

	entries, err := s.cfg.Store.ListDirectoryByAccount(r.Context(), account, q, chatType, wl, group)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if entries == nil {
		entries = []store.DirectoryEntry{}
	}
	redactDirectoryPreviews(entries, s.cfg.Redactor)
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   len(entries),
		"entries": entries,
	})
}

func redactDirectoryPreviews(entries []store.DirectoryEntry, redactor *privacy.Redactor) {
	for i := range entries {
		if entries[i].LastMessageText == "" {
			continue
		}
		if redactor != nil {
			entries[i].LastMessageRedacted = redactor.Redact(entries[i].LastMessageText)
		} else {
			entries[i].LastMessageRedacted = entries[i].LastMessageText
		}
	}
}

func (s *Server) handleAdminUpdateWhitelist(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Updates []store.WhitelistUpdate `json:"updates"`

		AccountID            string `json:"account_id"`
		JID                  string `json:"jid"`
		Whitelisted          bool   `json:"whitelisted"`
		Label                string `json:"label"`
		MaxAgeDays           int    `json:"max_age_days"`
		DownloadMedia        bool   `json:"download_media"`
		AutoWhitelistMembers bool   `json:"auto_whitelist_members"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	updates := body.Updates
	if len(updates) == 0 && strings.TrimSpace(body.JID) != "" {
		updates = []store.WhitelistUpdate{{
			AccountID:            body.AccountID,
			JID:                  body.JID,
			Whitelisted:          body.Whitelisted,
			Label:                body.Label,
			MaxAgeDays:           body.MaxAgeDays,
			DownloadMedia:        body.DownloadMedia,
			AutoWhitelistMembers: body.AutoWhitelistMembers,
		}}
	}
	if len(updates) == 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "no whitelist updates provided")
		return
	}

	if err := s.cfg.Store.BatchUpdateWhitelist(r.Context(), updates); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	settings, _ := s.cfg.Store.GetAppSettings(r.Context())
	addedMembers := 0
	for _, u := range updates {
		accID := store.NormalizeAccountID(u.AccountID)
		if u.Whitelisted && strings.HasSuffix(strings.TrimSpace(u.JID), "@g.us") && (u.AutoWhitelistMembers || settings.AutoWhitelistGroupMembers) {
			added, _, err := s.whitelistGroupMembers(r.Context(), accID, u.JID, u.MaxAgeDays, u.DownloadMedia)
			if err != nil {
				s.cfg.Logger.Warn("auto-whitelist group members failed", "account_id", accID, "group", u.JID, "err", err)
			} else {
				addedMembers += added
			}
		}
	}

	if err := s.reloadFilterFromStore(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"count": len(updates), "added_members": addedMembers})
	}
	allowed, _ := s.cfg.Store.GetAllowedChats(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"updated":       len(updates),
		"added_members": addedMembers,
		"allowed_chats": allowed,
	})
}

func (s *Server) handleAdminWhitelistGroupMembers(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AccountID string `json:"account_id"`
		GroupJID  string `json:"group_jid"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	accountID := store.NormalizeAccountID(body.AccountID)
	groupJID := strings.TrimSpace(body.GroupJID)
	if !strings.HasSuffix(groupJID, "@g.us") {
		writeError(w, http.StatusBadRequest, "bad_request", "valid group_jid (@g.us) is required")
		return
	}

	var maxAge int
	var dlMedia bool
	var label string
	if allowed, err := s.cfg.Store.GetAllowedChatsForAccount(r.Context(), accountID); err == nil {
		for _, a := range allowed {
			if a.JID == groupJID {
				label = a.Label
				maxAge = a.MaxAgeDays
				dlMedia = a.DownloadMedia
				break
			}
		}
	}
	if label == "" {
		if entry, ok, _ := s.cfg.Store.GetDirectoryEntryForAccount(r.Context(), accountID, groupJID); ok && entry.Name != "" {
			label = entry.Name
		} else {
			label = groupJID
		}
	}
	if err := s.cfg.Store.UpsertAllowedChat(r.Context(), store.AllowedChatEntry{
		AccountID:            accountID,
		JID:                  groupJID,
		Label:                label,
		MaxAgeDays:           maxAge,
		DownloadMedia:        dlMedia,
		AutoWhitelistMembers: true,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	added, total, err := s.whitelistGroupMembers(r.Context(), accountID, groupJID, maxAge, dlMedia)
	if err != nil {
		writeError(w, http.StatusBadRequest, "group_members_error", err.Error())
		return
	}
	if err := s.reloadFilterForAccount(r.Context(), accountID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"account_id": accountID, "group_jid": groupJID, "added_members": added})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id":    accountID,
		"group_jid":     groupJID,
		"added_members": added,
		"total_members": total,
	})
}

func (s *Server) whitelistGroupMembers(ctx context.Context, accountID, groupJID string, maxAgeDays int, downloadMedia bool) (added int, total int, err error) {
	accountID = store.NormalizeAccountID(accountID)
	var members []wa.GroupMemberInfo
	if s.cfg.AccountMgr != nil {
		if live, gErr := s.cfg.AccountMgr.GetGroupMembersAccount(ctx, accountID, groupJID); gErr == nil {
			members = live
		}
	} else if s.cfg.WAControl != nil && s.cfg.WAControl.IsConnected() {
		if live, gErr := s.cfg.WAControl.GetGroupMembers(ctx, groupJID); gErr == nil {
			members = live
		}
	}
	if len(members) == 0 {
		jids, dbErr := s.cfg.Store.GetGroupMembersForAccount(ctx, accountID, groupJID)
		if dbErr != nil {
			return 0, 0, dbErr
		}
		for _, j := range jids {
			phone := ""
			if strings.HasSuffix(j, "@s.whatsapp.net") {
				phone = strings.SplitN(j, "@", 2)[0]
			}
			members = append(members, wa.GroupMemberInfo{JID: j, Phone: phone})
		}
	}

	existing := make(map[string]bool)
	if allowed, aErr := s.cfg.Store.GetAllowedChatsForAccount(ctx, accountID); aErr == nil {
		for _, a := range allowed {
			existing[a.JID] = true
		}
	}

	now := time.Now().Unix()
	for _, m := range members {
		jid := strings.TrimSpace(m.JID)
		if jid == "" {
			continue
		}
		phone := m.Phone
		if phone == "" && strings.HasSuffix(jid, "@s.whatsapp.net") {
			phone = strings.SplitN(jid, "@", 2)[0]
		}
		if existing[jid] {
			_ = s.cfg.Store.UpsertDirectoryChat(ctx, store.DirectoryEntry{
				AccountID: accountID,
				JID:       jid,
				Name:      m.Name,
				Phone:     phone,
				IsGroup:   false,
				Source:    "group_member",
				UpdatedAt: now,
			})
			continue
		}
		label := strings.TrimSpace(m.Name)
		if label == "" {
			if entry, ok, _ := s.cfg.Store.GetDirectoryEntryForAccount(ctx, accountID, jid); ok && !store.IsPlaceholderName(entry.Name, jid, phone) {
				label = entry.Name
			} else if phone != "" {
				label = "+" + phone
			} else {
				label = jid
			}
		}
		if err := s.cfg.Store.UpsertAllowedChat(ctx, store.AllowedChatEntry{
			AccountID:     accountID,
			JID:           jid,
			Label:         label,
			MaxAgeDays:    maxAgeDays,
			DownloadMedia: downloadMedia,
			AddedAt:       now,
		}); err != nil {
			return added, len(members), err
		}
		_ = s.cfg.Store.UpsertDirectoryChat(ctx, store.DirectoryEntry{
			AccountID: accountID,
			JID:       jid,
			Name:      m.Name,
			Phone:     phone,
			IsGroup:   false,
			Source:    "group_member",
			UpdatedAt: now,
		})
		existing[jid] = true
		added++
	}
	return added, len(members), nil
}

func (s *Server) handleAdminPurgeChat(w http.ResponseWriter, r *http.Request) {
	jid, err := url.PathUnescape(chi.URLParam(r, "jid"))
	if err != nil || strings.TrimSpace(jid) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat jid")
		return
	}
	accountID := store.NormalizeAccountID(r.URL.Query().Get("account"))
	deleted, err := s.cfg.Store.PurgeChatForAccount(r.Context(), accountID, jid)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	safeAcc := wa.SanitizePathSegment(accountID)
	safeChat := wa.SanitizePathSegment(jid)
	if s.cfg.MediaStore != nil {
		_ = s.cfg.MediaStore.DeleteChatMedia(r.Context(), safeAcc+"/"+safeChat)
		if accountID == store.DefaultAccountID {
			_ = s.cfg.MediaStore.DeleteChatMedia(r.Context(), safeChat)
		}
	} else if s.cfg.MediaDir != "" {
		_ = os.RemoveAll(filepath.Join(s.cfg.MediaDir, safeAcc, safeChat))
		if accountID == store.DefaultAccountID {
			_ = os.RemoveAll(filepath.Join(s.cfg.MediaDir, safeChat))
		}
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"account_id": accountID, "purged": jid, "deleted": deleted})
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
}

func (s *Server) handleAdminSyncChat(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SyncManager == nil {
		writeError(w, http.StatusServiceUnavailable, "sync_unavailable", "sync manager is not active")
		return
	}
	var req struct {
		AccountID string `json:"account_id"`
		ChatJID   string `json:"chat_jid"`
		MaxChunks int    `json:"max_chunks"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	var job store.SyncJob
	var err error
	if multi, ok := s.cfg.SyncManager.(MultiSyncController); ok {
		job, err = multi.StartChatSyncForAccount(r.Context(), store.NormalizeAccountID(req.AccountID), req.ChatJID, req.MaxChunks)
	} else {
		job, err = s.cfg.SyncManager.StartChatSync(r.Context(), req.ChatJID, req.MaxChunks)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "sync_error", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) handleAdminSyncAll(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SyncManager == nil {
		writeError(w, http.StatusServiceUnavailable, "sync_unavailable", "sync manager is not active")
		return
	}
	var req struct {
		AccountID string `json:"account_id"`
		MaxChunks int    `json:"max_chunks"`
		OnlyGaps  bool   `json:"only_gaps"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req)

	var jobs []store.SyncJob
	var err error
	if multi, ok := s.cfg.SyncManager.(MultiSyncController); ok {
		jobs, err = multi.StartSyncAllForAccount(r.Context(), req.AccountID, req.MaxChunks, req.OnlyGaps)
	} else {
		jobs, err = s.cfg.SyncManager.StartSyncAll(r.Context(), req.MaxChunks, req.OnlyGaps)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "sync_error", err.Error())
		return
	}
	if jobs == nil {
		jobs = []store.SyncJob{}
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"count":     len(jobs),
		"only_gaps": req.OnlyGaps,
		"jobs":      jobs,
	})
}

func (s *Server) handleAdminMediaBackfill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID string `json:"account_id"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req)

	var backfiller MediaBackfiller
	if b, ok := s.cfg.AccountMgr.(MediaBackfiller); ok {
		backfiller = b
	} else if b, ok := s.cfg.WAControl.(MediaBackfiller); ok {
		backfiller = b
	}
	if backfiller != nil {
		enabledChats, queued, err := backfiller.StartMediaBackfill(r.Context(), req.AccountID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "media_backfill_error", err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"enabled_chats": enabledChats,
			"queued":        queued,
		})
		return
	}

	enabledChats, err := s.cfg.Store.EnableDownloadMediaForAllWhitelisted(r.Context(), req.AccountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "media_backfill_error", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"enabled_chats": enabledChats,
		"queued":        0,
	})
}

func (s *Server) handleAdminListSyncJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := s.cfg.Store.ListSyncJobsByAccount(r.Context(), r.URL.Query().Get("account"), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if jobs == nil {
		jobs = []store.SyncJob{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(jobs),
		"jobs":  jobs,
	})
}

func (s *Server) handleAdminCancelSyncJob(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	jobID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || jobID <= 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid job id")
		return
	}
	if s.cfg.SyncManager != nil {
		s.cfg.SyncManager.CancelJob(r.Context(), jobID)
	} else {
		_ = s.cfg.Store.FinishSyncJob(r.Context(), jobID, "cancelled", 0, 0, 0, "cancelled by user")
	}
	writeJSON(w, http.StatusOK, map[string]any{"cancelled": true, "id": jobID})
}

func (s *Server) handleAdminImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(60 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid multipart form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "file is required")
		return
	}
	defer file.Close()

	accountID := store.NormalizeAccountID(r.FormValue("account_id"))
	chatJID := strings.TrimSpace(r.FormValue("chat_jid"))
	chatLabel := strings.TrimSpace(r.FormValue("chat_label"))
	if chatJID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "chat_jid is required")
		return
	}
	if chatLabel == "" {
		chatLabel = chatJID
	}

	autoWhitelist := r.FormValue("auto_whitelist") != "false"
	if autoWhitelist {
		if _, ok, _ := s.cfg.Store.IsChatWhitelistedForAccount(r.Context(), accountID, chatJID); !ok {
			if err := s.cfg.Store.UpsertAllowedChat(r.Context(), store.AllowedChatEntry{
				AccountID: accountID,
				JID:       chatJID,
				Label:     chatLabel,
			}); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
				return
			}
			_ = s.reloadFilterForAccount(r.Context(), accountID)
		}
	}

	res, err := importer.ImportReaderForAccount(r.Context(), s.cfg.Store, accountID, chatJID, chatLabel, header.Filename, file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "import_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"account_id": accountID, "imported": chatJID, "inserted": res.InsertedCount})
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminGetMessages(w http.ResponseWriter, r *http.Request) {
	chatParam := strings.TrimSpace(r.URL.Query().Get("chat"))
	if chatParam == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "chat parameter is required")
		return
	}
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 50)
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
		Scope:   store.Scope{IncludePaused: true},
	})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found or not whitelisted")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	out := make([]adminMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, s.toAdminMessage(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chat":     chatParam,
		"count":    len(out),
		"messages": out,
	})
}

func (s *Server) handleAdminGetMessageContext(w http.ResponseWriter, r *http.Request) {
	chatParam := strings.TrimSpace(r.URL.Query().Get("chat"))
	msgID := strings.TrimSpace(r.URL.Query().Get("message_id"))
	if chatParam == "" || msgID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "chat and message_id parameters are required")
		return
	}
	before, err := parseOptionalInt(r.URL.Query().Get("before"), 25)
	if err != nil || before < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid before parameter")
		return
	}
	after, err := parseOptionalInt(r.URL.Query().Get("after"), 25)
	if err != nil || after < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid after parameter")
		return
	}

	win, err := s.cfg.Store.GetContextWindow(r.Context(), store.GetContextOptions{
		Account:   r.URL.Query().Get("account"),
		Chat:      chatParam,
		MessageID: msgID,
		Before:    before,
		After:     after,
		Scope:     store.Scope{IncludePaused: true},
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
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	out := make([]adminMessage, 0, len(win.Messages))
	for _, m := range win.Messages {
		out = append(out, s.toAdminMessage(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chat":       chatParam,
		"message_id": msgID,
		"count":      len(out),
		"has_older":  win.HasOlder,
		"has_newer":  win.HasNewer,
		"messages":   out,
	})
}

func (s *Server) handleAdminSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "query parameter q is required")
		return
	}
	limit, err := parseOptionalInt(r.URL.Query().Get("limit"), 30)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid limit")
		return
	}
	since, err := parseOptionalTime(r.URL.Query().Get("since"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid since")
		return
	}
	until, err := parseOptionalTime(r.URL.Query().Get("until"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid until")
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
		Scope:   store.Scope{IncludePaused: true},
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
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	out := make([]adminSearchResult, 0, len(results))
	for _, res := range results {
		redSnip := res.Snippet
		if s.cfg.Redactor != nil {
			redSnip = s.cfg.Redactor.Redact(res.Snippet)
		}
		out = append(out, adminSearchResult{
			adminMessage:    s.toAdminMessage(res.MessageView),
			Snippet:         res.Snippet,
			RedactedSnippet: redSnip,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"count":   len(out),
		"results": out,
	})
}

func (s *Server) handleAdminChatStats(w http.ResponseWriter, r *http.Request) {
	chatParam, err := url.PathUnescape(chi.URLParam(r, "chat"))
	if err != nil || strings.TrimSpace(chatParam) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat parameter")
		return
	}
	stats, err := s.cfg.Store.GetChatStatsWithAccount(r.Context(), r.URL.Query().Get("account"), chatParam, store.Scope{IncludePaused: true})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleAdminMedia(w http.ResponseWriter, r *http.Request) {
	chatParam, err := url.PathUnescape(chi.URLParam(r, "chat"))
	if err != nil || strings.TrimSpace(chatParam) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat")
		return
	}
	msgID, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(msgID) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid message id")
		return
	}

	info, err := s.cfg.Store.GetMessageMediaWithAccount(r.Context(), r.URL.Query().Get("account"), chatParam, msgID, store.Scope{IncludePaused: true})
	if errors.Is(err, store.ErrAmbiguousChat) {
		writeError(w, http.StatusConflict, "ambiguous_chat", err.Error())
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "media not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.MediaStore == nil {
		writeError(w, http.StatusNotFound, "not_found", "media storage is disabled")
		return
	}

	rc, size, ct, localAbs, err := s.cfg.MediaStore.Open(r.Context(), info.StorageRef)
	if errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound, "not_found", "media file missing")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "media_error", err.Error())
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
			w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filepath.Base(info.Filename)))
		}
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
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filepath.Base(info.Filename)))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (s *Server) handleAdminListChatGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := s.cfg.Store.ListChatGroups(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if groups == nil {
		groups = []store.ChatGroup{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(groups),
		"groups": groups,
	})
}

func (s *Server) handleAdminCreateChatGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	grp, err := s.cfg.Store.CreateChatGroup(r.Context(), req.Name, req.Color)
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "group_exists", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("groups_updated", map[string]any{"action": "created", "id": grp.ID})
	}
	writeJSON(w, http.StatusCreated, grp)
}

func (s *Server) handleAdminUpdateChatGroup(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid group id")
		return
	}
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	grp, err := s.cfg.Store.UpdateChatGroup(r.Context(), id, req.Name, req.Color)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "group not found")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "group_exists", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("groups_updated", map[string]any{"action": "updated", "id": grp.ID})
	}
	writeJSON(w, http.StatusOK, grp)
}

func (s *Server) handleAdminDeleteChatGroup(w http.ResponseWriter, r *http.Request) {
	id, err := url.PathUnescape(chi.URLParam(r, "id"))
	if err != nil || strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid group id")
		return
	}
	deleted, err := s.cfg.Store.DeleteChatGroup(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "not_found", "group not found")
		return
	}
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("groups_updated", map[string]any{"action": "deleted", "id": id})
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func (s *Server) handleAdminSetChatGroups(w http.ResponseWriter, r *http.Request) {
	jid, err := url.PathUnescape(chi.URLParam(r, "jid"))
	if err != nil || strings.TrimSpace(jid) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid chat jid")
		return
	}
	var req struct {
		AccountID string   `json:"account_id"`
		GroupIDs  []string `json:"group_ids"`
		Groups    []string `json:"groups"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	accountID := store.NormalizeAccountID(req.AccountID)
	if req.AccountID == "" && r.URL.Query().Get("account") != "" {
		accountID = store.NormalizeAccountID(r.URL.Query().Get("account"))
	}
	refs := req.GroupIDs
	if refs == nil {
		refs = req.Groups
	}
	assigned, err := s.cfg.Store.SetChatGroupsForAccount(r.Context(), accountID, jid, refs)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "chat not found or not whitelisted")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("groups_updated", map[string]any{"action": "assigned", "account_id": accountID, "chat_jid": jid})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id": accountID,
		"jid":        jid,
		"groups":     assigned,
	})
}

func (s *Server) handleAdminListTokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := s.cfg.Store.ListTokens(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	for i := range tokens {
		tokens[i].SHA256 = ""
	}
	if tokens == nil {
		tokens = []store.TokenRecord{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(tokens),
		"tokens": tokens,
	})
}

func (s *Server) handleAdminCreateToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string   `json:"name"`
		Chats      []string `json:"chats"`
		Groups     []string `json:"groups"`
		Accounts   []string `json:"accounts"`
		MaxAgeDays int      `json:"max_age_days"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "token name is required")
		return
	}
	if req.MaxAgeDays <= 0 {
		req.MaxAgeDays = 90
	}

	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate token")
		return
	}
	rawToken := hex.EncodeToString(rawBytes)
	sum := sha256.Sum256([]byte(rawToken))
	hashHex := hex.EncodeToString(sum[:])

	rec, err := s.cfg.Store.CreateTokenWithFullScope(r.Context(), req.Name, hashHex, req.Chats, req.Groups, req.Accounts, req.MaxAgeDays)
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "token_create_failed", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, "token_create_failed", err.Error())
		return
	}
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":  rawToken,
		"record": rec,
	})
}

func (s *Server) handleAdminUpdateToken(w http.ResponseWriter, r *http.Request) {
	name, err := url.PathUnescape(chi.URLParam(r, "name"))
	if err != nil || strings.TrimSpace(name) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid token name")
		return
	}
	var req struct {
		Chats      []string `json:"chats"`
		Groups     []string `json:"groups"`
		Accounts   []string `json:"accounts"`
		MaxAgeDays int      `json:"max_age_days"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	if req.MaxAgeDays <= 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "max_age_days must be at least 1")
		return
	}

	rec, err := s.cfg.Store.UpdateTokenWithAccounts(r.Context(), name, req.Chats, req.Groups, req.Accounts, req.MaxAgeDays)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "token not found")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"record": rec,
	})
}

func (s *Server) handleAdminRevokeToken(w http.ResponseWriter, r *http.Request) {
	name, err := url.PathUnescape(chi.URLParam(r, "name"))
	if err != nil || strings.TrimSpace(name) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid token name")
		return
	}
	removed, err := s.cfg.Store.RevokeToken(r.Context(), name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if !removed {
		writeError(w, http.StatusNotFound, "not_found", "token not found")
		return
	}
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true, "name": name})
}

func (s *Server) handleAdminGetSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.cfg.Store.GetAppSettings(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handleAdminUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var cfg store.AppSettings
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	if err := s.cfg.Store.SaveAppSettings(r.Context(), cfg); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.Redactor != nil {
		s.cfg.Redactor.Update(cfg.RedactCardNumbers, cfg.RedactOTP, cfg.RedactKeywords, cfg.MaxTextLen)
	}
	saved, _ := s.cfg.Store.GetAppSettings(r.Context())
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("settings_updated", saved)
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleAdminGetConnectors(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	crateCfg, err := s.cfg.Store.GetCrateConnector(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	settings, err := s.cfg.Store.GetAppSettings(ctx)
	if err != nil {
		settings = store.DefaultAppSettings()
	}
	mediaChats, _ := s.cfg.Store.CountMediaEnabledChats(ctx)

	activeBackend := "local"
	if s.cfg.MediaStore != nil {
		activeBackend = s.cfg.MediaStore.ActiveBackend()
	} else if crateCfg.Enabled && crateCfg.Token != "" {
		activeBackend = "crate"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"active_backend":        activeBackend,
		"media_dir":             s.cfg.MediaDir,
		"download_media_global": settings.DownloadMediaGlobal,
		"media_max_mb":          settings.MediaMaxMB,
		"media_enabled_chats":   mediaChats,
		"crate":                 crateCfg.Sanitized(),
	})
}

func (s *Server) handleAdminUpdateCrateConnector(w http.ResponseWriter, r *http.Request) {
	var req store.CrateConnectorConfig
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}

	if strings.TrimSpace(req.BaseURL) != "" || req.Enabled {
		candURL := strings.TrimSpace(req.BaseURL)
		if candURL == "" {
			candURL = store.DefaultCrateConnectorConfig().BaseURL
		}
		if err := mediastore.ValidateCrateBaseURL(candURL); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
	}

	existing, _ := s.cfg.Store.GetCrateConnector(r.Context())
	effectiveToken := strings.TrimSpace(req.Token)
	if req.ClearToken {
		effectiveToken = ""
	} else if effectiveToken == "" {
		effectiveToken = existing.Token
	}

	if req.Enabled {
		if strings.TrimSpace(req.Bucket) == "" {
			req.Bucket = store.DefaultCrateConnectorConfig().Bucket
		}
		if strings.TrimSpace(effectiveToken) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "Crate bearer token is required when enabling the connector")
			return
		}
	}

	saved, err := s.cfg.Store.SaveCrateConnector(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if s.cfg.MediaStore != nil {
		s.cfg.MediaStore.UpdateCrateConfig(saved)
	}

	activeBackend := "local"
	if s.cfg.MediaStore != nil {
		activeBackend = s.cfg.MediaStore.ActiveBackend()
	} else if saved.Enabled && saved.Token != "" {
		activeBackend = "crate"
	}

	sanitized := saved.Sanitized()
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("connectors_updated", map[string]any{
			"active_backend": activeBackend,
			"crate":          sanitized,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active_backend": activeBackend,
		"crate":          sanitized,
	})
}

func (s *Server) handleAdminTestCrateConnector(w http.ResponseWriter, r *http.Request) {
	var req store.CrateConnectorConfig
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}

	if !req.ClearToken && strings.TrimSpace(req.Token) == "" {
		if existing, err := s.cfg.Store.GetCrateConnector(r.Context()); err == nil {
			req.Token = existing.Token
		}
	}

	mgr := s.cfg.MediaStore
	if mgr == nil {
		mgr = mediastore.NewManager(s.cfg.MediaDir, req)
	}
	res := mgr.TestCrateConnection(r.Context(), req)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminSetPaused(paused bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.cfg.Store.SetPaused(r.Context(), paused); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		if s.cfg.EventHub != nil {
			s.cfg.EventHub.Publish("paused_changed", map[string]any{"paused": paused})
		}
		writeJSON(w, http.StatusOK, map[string]any{"paused": paused})
	}
}

func (s *Server) handleAdminTestRedaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Sample      string   `json:"sample"`
		CardNumbers *bool    `json:"card_numbers"`
		OTP         *bool    `json:"otp"`
		Keywords    []string `json:"keywords"`
		MaxTextLen  *int     `json:"max_text_len"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}

	red := s.cfg.Redactor
	if req.CardNumbers != nil || req.OTP != nil || req.Keywords != nil || req.MaxTextLen != nil {
		card, otp, kws, maxLen := false, false, []string(nil), 1000
		if s.cfg.Redactor != nil {
			card, otp, kws, maxLen = s.cfg.Redactor.GetConfig()
		}
		if req.CardNumbers != nil {
			card = *req.CardNumbers
		}
		if req.OTP != nil {
			otp = *req.OTP
		}
		if req.Keywords != nil {
			kws = req.Keywords
		}
		if req.MaxTextLen != nil && *req.MaxTextLen > 0 {
			maxLen = *req.MaxTextLen
		}
		red = privacy.NewRedactor(card, otp, kws, maxLen)
	}

	redactedOnly := req.Sample
	sanitized := req.Sample
	if red != nil {
		redactedOnly = red.Redact(req.Sample)
		sanitized = red.SanitizeOutput(req.Sample)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"raw":       req.Sample,
		"redacted":  sanitized,
		"changed":   sanitized != req.Sample,
		"truncated": sanitized != redactedOnly,
	})
}

func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	limit, _ := parseOptionalInt(r.URL.Query().Get("limit"), 50)
	offset, _ := parseOptionalInt(r.URL.Query().Get("offset"), 0)
	tokenFilter := r.URL.Query().Get("token")
	epFilter := r.URL.Query().Get("endpoint")

	entries, total, err := s.cfg.Store.ListAuditLogs(r.Context(), tokenFilter, epFilter, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if entries == nil {
		entries = []store.AuditEntry{}
	}
	sum, err := s.cfg.Store.GetAuditSummary(r.Context(), 14)
	if err != nil {
		sum = store.AuditSummary{
			Daily:        []store.AuditDailyBucket{},
			TopEndpoints: []store.AuditEndpointStat{},
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total":   total,
		"entries": entries,
		"summary": sum,
	})
}

func (s *Server) handleAdminLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := parseOptionalInt(r.URL.Query().Get("limit"), 120)
	entries := []wa.LogEntry{}
	if s.cfg.LogBuffer != nil {
		entries = s.cfg.LogBuffer.Entries(limit)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   len(entries),
		"entries": entries,
	})
}

func (s *Server) handleAdminResetSession(w http.ResponseWriter, r *http.Request) {
	accountID := store.NormalizeAccountID(r.URL.Query().Get("account"))
	var body struct {
		AccountID string `json:"account_id"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body)
		if strings.TrimSpace(body.AccountID) != "" {
			accountID = store.NormalizeAccountID(body.AccountID)
		}
	}
	if s.cfg.AccountMgr != nil {
		st, err := s.cfg.AccountMgr.ResetSessionAccount(r.Context(), accountID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "reset_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"reset":      "session",
			"account_id": accountID,
			"wa_status":  st,
		})
		return
	}
	if s.cfg.WAControl == nil {
		writeError(w, http.StatusServiceUnavailable, "wa_unavailable", "WhatsApp service is not active")
		return
	}
	if err := s.cfg.WAControl.ResetSession(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reset":      "session",
		"account_id": accountID,
		"wa_status":  s.currentWAStatus(),
	})
}

func (s *Server) handleAdminResetAccount(w http.ResponseWriter, r *http.Request) {
	accountID := store.NormalizeAccountID(r.URL.Query().Get("account"))
	var body struct {
		AccountID string `json:"account_id"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body)
		if strings.TrimSpace(body.AccountID) != "" {
			accountID = store.NormalizeAccountID(body.AccountID)
		}
	}

	var status wa.StatusSnapshot
	if s.cfg.AccountMgr != nil {
		var err error
		status, err = s.cfg.AccountMgr.ResetSessionAccount(r.Context(), accountID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
	} else if s.cfg.WAControl != nil {
		if err := s.cfg.WAControl.ResetSession(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
		status = s.currentWAStatus()
	}
	if err := s.cfg.Store.ResetAccountDataForAccount(r.Context(), accountID); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_account_failed", err.Error())
		return
	}
	safeAcc := wa.SanitizePathSegment(accountID)
	if s.cfg.MediaStore != nil {
		_ = s.cfg.MediaStore.DeleteAccountMedia(r.Context(), safeAcc)
	} else if s.cfg.MediaDir != "" {
		_ = os.RemoveAll(filepath.Join(s.cfg.MediaDir, safeAcc))
	}
	_ = s.reloadFilterForAccount(r.Context(), accountID)
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"reset": "account", "account_id": accountID})
		s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "reset", "account_id": accountID})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reset":      "account",
		"account_id": accountID,
		"wa_status":  status,
	})
}

func (s *Server) handleAdminResetAll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm string `json:"confirm"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON payload")
		return
	}
	if strings.TrimSpace(body.Confirm) != "RESET" {
		writeError(w, http.StatusBadRequest, "confirmation_required", "must confirm with {\"confirm\":\"RESET\"}")
		return
	}

	if err := s.cfg.Store.ResetAllData(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_all_failed", err.Error())
		return
	}
	if s.cfg.AccountMgr != nil {
		if err := s.cfg.AccountMgr.ResetAllSessions(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
	} else if s.cfg.WAControl != nil {
		if err := s.cfg.WAControl.ResetSession(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, "reset_session_failed", err.Error())
			return
		}
	}
	if s.cfg.MediaStore != nil {
		s.cfg.MediaStore.UpdateCrateConfig(store.DefaultCrateConnectorConfig())
	}
	if s.cfg.MediaDir != "" {
		_ = os.RemoveAll(s.cfg.MediaDir)
	}
	_ = s.reloadFilterFromStore(r.Context())
	if s.cfg.DynamicAuth != nil {
		_ = s.cfg.DynamicAuth.Reload(r.Context())
	}
	if s.cfg.Redactor != nil {
		def := store.DefaultAppSettings()
		s.cfg.Redactor.Update(def.RedactCardNumbers, def.RedactOTP, def.RedactKeywords, def.MaxTextLen)
	}
	if s.cfg.EventHub != nil {
		s.cfg.EventHub.Publish("whitelist_updated", map[string]any{"reset": "all"})
		s.cfg.EventHub.Publish("accounts_updated", map[string]any{"action": "reset_all"})
		s.cfg.EventHub.Publish("paused_changed", map[string]any{"paused": false})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reset":     "all",
		"wa_status": s.currentWAStatus(),
	})
}
