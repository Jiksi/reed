package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

func (s *Server) handleAdminExport(w http.ResponseWriter, r *http.Request) {
	chatParam := strings.TrimSpace(r.URL.Query().Get("chat"))
	if chatParam == "" {
		chatParam = "*"
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}
	switch format {
	case "json", "md", "csv", "txt":
	default:
		writeError(w, http.StatusBadRequest, "bad_request", "format must be json, md, csv, or txt")
		return
	}

	redact := r.URL.Query().Get("redact") == "true" || r.URL.Query().Get("redact") == "1"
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

	accountParam := strings.TrimSpace(r.URL.Query().Get("account"))
	msgs, label, err := s.cfg.Store.ExportMessagesForAccount(r.Context(), accountParam, chatParam, since, until)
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

	if redact && s.cfg.Redactor != nil {
		for i := range msgs {
			msgs[i].Text = s.cfg.Redactor.SanitizeOutput(msgs[i].Text)
		}
	}

	safeLabel := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, label)
	if safeLabel == "" {
		safeLabel = "reed-export"
	}
	filename := fmt.Sprintf("reed-%s-%s.%s", strings.ToLower(safeLabel), time.Now().Format("20060102-150405"), format)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))

	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		out := make([]apiMessage, 0, len(msgs))
		for _, m := range msgs {
			var editedAt string
			if m.EditedAt > 0 {
				editedAt = time.Unix(m.EditedAt, 0).Format(time.RFC3339)
			}
			out = append(out, apiMessage{
				AccountID:       m.AccountID,
				Account:         m.Account,
				ID:              m.ID,
				Chat:            m.Chat,
				Sender:          m.Sender,
				FromMe:          m.FromMe,
				Timestamp:       time.Unix(m.Timestamp, 0).Format(time.RFC3339),
				Type:            m.Type,
				Text:            m.Text,
				ReplyToID:       m.ReplyToID,
				MediaFilename:   m.MediaFilename,
				MediaMimetype:   m.MediaMimetype,
				URLs:            m.URLs,
				Edited:          m.IsEdited,
				EditedAt:        editedAt,
				Pinned:          m.IsPinned,
				Reactions:       m.Reactions,
				Forwarded:       m.IsForwarded,
				ForwardingScore: m.ForwardingScore,
			})
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"exported_at": time.Now().Format(time.RFC3339),
			"chat":        label,
			"redacted":    redact,
			"count":       len(out),
			"messages":    out,
		})

	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "chat", "sender", "from_me", "timestamp", "type", "text", "media_filename", "urls"})
		for _, m := range msgs {
			_ = cw.Write([]string{
				m.ID,
				m.Chat,
				m.Sender,
				strconv.FormatBool(m.FromMe),
				time.Unix(m.Timestamp, 0).Format(time.RFC3339),
				m.Type,
				m.Text,
				m.MediaFilename,
				strings.Join(m.URLs, " "),
			})
		}
		cw.Flush()

	case "md":
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# WhatsApp Export: %s\n\n- Exported: %s\n- Total messages: %d\n- Redacted: %v\n\n---\n\n",
			label, time.Now().Format(time.RFC3339), len(msgs), redact)
		var curChat, curDay string
		for _, m := range msgs {
			t := time.Unix(m.Timestamp, 0).Local()
			day := t.Format("2006-01-02")
			if m.Chat != curChat {
				curChat = m.Chat
				curDay = ""
				_, _ = fmt.Fprintf(w, "\n## %s\n\n", curChat)
			}
			if day != curDay {
				curDay = day
				_, _ = fmt.Fprintf(w, "### %s\n\n", curDay)
			}
			sender := m.Sender
			if m.FromMe {
				sender = "Me (" + sender + ")"
			}
			body := m.Text
			if body == "" && m.MediaFilename != "" {
				body = fmt.Sprintf("[%s: %s]", m.Type, m.MediaFilename)
			} else if body == "" {
				body = fmt.Sprintf("[%s]", m.Type)
			}
			_, _ = fmt.Fprintf(w, "- **%s** `%s`: %s\n", sender, t.Format("15:04"), strings.ReplaceAll(body, "\n", "\n  "))
		}

	case "txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		for _, m := range msgs {
			t := time.Unix(m.Timestamp, 0).Local()
			sender := m.Sender
			if m.FromMe {
				sender = "Me"
			}
			body := m.Text
			if body == "" && m.MediaFilename != "" {
				body = fmt.Sprintf("<%s: %s>", m.Type, m.MediaFilename)
			} else if body == "" {
				body = fmt.Sprintf("<%s>", m.Type)
			}
			prefix := ""
			if chatParam == "*" {
				prefix = "[" + m.Chat + "] "
			}
			_, _ = fmt.Fprintf(w, "%s%s - %s: %s\n", prefix, t.Format("02/01/06, 15.04"), sender, body)
		}
	}
}
