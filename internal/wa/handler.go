package wa

import (
	"context"
	"encoding/json"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

var (
	reExtractURL    = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)
	reMentionDigits = regexp.MustCompile(`@(\d{6,20})`)
)

// HandlerOptions configures optional event hub, sync manager, and media directory for ingestion.
type HandlerOptions struct {
	Hub      *EventHub
	SyncMgr  *SyncManager
	MediaDir string
}

// RegisterIngestionHandler attaches read-only message and history-sync handlers
// that enforce privacy.Filter before anything is written to messages.
// Metadata-only directory discovery records JID, name, and anchor without saving message text.
func RegisterIngestionHandler(ctx context.Context, svc *Service, filter *privacy.Filter, st *store.Store, logger *slog.Logger, opts ...HandlerOptions) {
	if logger == nil {
		logger = slog.Default()
	}
	var opt HandlerOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	svc.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Message:
			recordDirectoryFromMessage(ctx, svc, st, v)

			if paused, err := st.IsPaused(ctx); err == nil && paused {
				return
			}
			canonicalChat, ok := filter.ResolveAllowed(ctx, v.Info.Chat)
			if !ok {
				return // Lapis 1: buang isi pesan sebelum disimpan
			}
			inserted := handleMessage(ctx, svc, st, logger, canonicalChat, v, "", opt.MediaDir)
			if inserted {
				logger.Info("ingested message", "chat", canonicalChat, "msg_id", v.Info.ID)
				if opt.Hub != nil {
					opt.Hub.Publish("new_message", map[string]any{
						"chat_jid": canonicalChat,
						"id":       v.Info.ID,
						"ts":       v.Info.Timestamp.Unix(),
					})
				}
			}

		case *events.HistorySync:
			if v.Data == nil {
				return
			}
			convs := v.Data.GetConversations()
			matchedConvs := 0
			savedMsgs := 0
			totalRawMsgs := 0
			paused, _ := st.IsPaused(ctx)

			for _, conv := range convs {
				chatJID, err := types.ParseJID(conv.GetID())
				if err != nil || chatJID.IsEmpty() {
					continue
				}
				if chatJID.Server == types.BroadcastServer || chatJID.Server == types.NewsletterServer {
					continue
				}

				// Always record chat metadata + anchor into chat_directory (no message text stored).
				recordDirectoryFromConversation(ctx, svc, st, chatJID, conv)

				if paused {
					continue
				}

				canonicalChat, ok := filter.ResolveAllowed(ctx, chatJID)
				if !ok && conv.GetPnJID() != "" {
					if pnJID, pnErr := types.ParseJID(conv.GetPnJID()); pnErr == nil {
						canonicalChat, ok = filter.ResolveAllowed(ctx, pnJID)
					}
				}
				if !ok {
					continue
				}
				matchedConvs++
				chatAdded := 0
				rawMsgs := len(conv.GetMessages())
				totalRawMsgs += rawMsgs
				var chatOldestTS int64
				var oldestInfo *types.MessageInfo
				for _, histMsg := range conv.GetMessages() {
					if histMsg.GetMessage() == nil {
						continue
					}
					parsed, err := svc.Client.ParseWebMessage(chatJID, histMsg.GetMessage())
					if err != nil || parsed == nil {
						continue
					}
					if handleMessage(ctx, svc, st, logger, canonicalChat, parsed, conv.GetName(), opt.MediaDir) {
						savedMsgs++
						chatAdded++
					}
					ts := parsed.Info.Timestamp.Unix()
					if ts > 0 && (chatOldestTS == 0 || ts < chatOldestTS) {
						chatOldestTS = ts
						infoCopy := parsed.Info
						oldestInfo = &infoCopy
					}
				}
				if opt.SyncMgr != nil && v.Data.GetSyncType() == waHistorySync.HistorySync_ON_DEMAND {
					opt.SyncMgr.NotifyHistorySync(canonicalChat, chatAdded, rawMsgs, chatOldestTS, oldestInfo)
				}
			}

			// Enrich existing directory conversations with pushnames without inserting unchatted contacts.
			for _, pn := range v.Data.GetPushnames() {
				if pn == nil || pn.GetID() == "" || strings.TrimSpace(pn.GetPushname()) == "" {
					continue
				}
				parsedJID, err := types.ParseJID(pn.GetID())
				if err != nil || parsedJID.IsEmpty() {
					continue
				}
				canon := resolveCanonicalDirectoryJID(ctx, svc, parsedJID)
				if canon.Server != types.DefaultUserServer && canon.Server != types.HiddenUserServer {
					continue
				}
				phone := ""
				if canon.Server == types.DefaultUserServer {
					phone = canon.User
				}
				_ = st.UpdateDirectoryContactName(ctx, canon.String(), strings.TrimSpace(pn.GetPushname()), phone, "pushname")
			}
			logger.Info("history sync processed",
				"sync_type", v.Data.GetSyncType().String(),
				"total_convs", len(convs),
				"matched_convs", matchedConvs,
				"raw_msgs", totalRawMsgs,
				"processed_msgs", savedMsgs,
			)
			if opt.Hub != nil {
				opt.Hub.Publish("history_sync", map[string]any{
					"sync_type":     v.Data.GetSyncType().String(),
					"total_convs":   len(convs),
					"matched_convs": matchedConvs,
					"saved_msgs":    savedMsgs,
				})
			}
		}
	})
}

func resolveCanonicalDirectoryJID(ctx context.Context, svc *Service, jid types.JID) types.JID {
	norm := jid.ToNonAD()
	if norm.Server == types.HiddenUserServer && svc != nil && svc.Client != nil && svc.Client.Store != nil && svc.Client.Store.LIDs != nil {
		if pn, err := svc.Client.Store.LIDs.GetPNForLID(ctx, norm); err == nil && !pn.IsEmpty() {
			return pn.ToNonAD()
		}
	}
	return norm
}

func isAnchorableMessage(v *events.Message) bool {
	if v == nil || v.Message == nil || strings.TrimSpace(v.Info.ID) == "" {
		return false
	}
	if v.Message.GetProtocolMessage() != nil {
		return false
	}
	_, msgType, _, _, _, _, _, _ := extractMessageContent(v.Message)
	return msgType != "other"
}

func recordDirectoryFromMessage(ctx context.Context, svc *Service, st *store.Store, v *events.Message) {
	if v == nil || v.Info.Chat.IsEmpty() {
		return
	}
	if v.Info.Chat.Server == types.BroadcastServer || v.Info.Chat.Server == types.NewsletterServer {
		return
	}
	canon := resolveCanonicalDirectoryJID(ctx, svc, v.Info.Chat)
	name := ""
	phone := ""
	if !v.Info.IsGroup {
		phone = canon.User
		if resolved := svc.ResolveContactName(ctx, canon); resolved != "" {
			name = resolved
		} else if !v.Info.IsFromMe && strings.TrimSpace(v.Info.PushName) != "" {
			name = strings.TrimSpace(v.Info.PushName)
		}
	}
	var anchorID, anchorSender string
	var anchorTS int64
	var anchorFromMe bool
	if isAnchorableMessage(v) {
		anchorID = v.Info.ID
		anchorSender = v.Info.Sender.ToNonAD().String()
		anchorTS = v.Info.Timestamp.Unix()
		anchorFromMe = v.Info.IsFromMe
	}
	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:             canon.String(),
		Name:            name,
		Phone:           phone,
		IsGroup:         v.Info.IsGroup,
		LastMessageAt:   v.Info.Timestamp.Unix(),
		AnchorMsgID:     anchorID,
		AnchorSenderJID: anchorSender,
		AnchorTS:        anchorTS,
		AnchorFromMe:    anchorFromMe,
		Source:          "message",
		UpdatedAt:       time.Now().Unix(),
	})
}

func recordDirectoryFromConversation(ctx context.Context, svc *Service, st *store.Store, chatJID types.JID, conv *waHistorySync.Conversation) {
	if conv == nil {
		return
	}
	canon := resolveCanonicalDirectoryJID(ctx, svc, chatJID)
	if conv.GetPnJID() != "" {
		if pnJID, err := types.ParseJID(conv.GetPnJID()); err == nil && !pnJID.IsEmpty() {
			canon = pnJID.ToNonAD()
		}
	}

	isGroup := canon.Server == types.GroupServer
	phone := ""
	if !isGroup {
		phone = canon.User
	}
	name := firstNonEmpty(conv.GetName(), conv.GetDisplayName())
	if !isGroup {
		if resolved := svc.ResolveContactName(ctx, canon); resolved != "" {
			name = resolved
		}
	}
	lastTS := int64(conv.GetLastMsgTimestamp())
	if lastTS == 0 {
		lastTS = int64(conv.GetConversationTimestamp())
	}

	var anchorID, anchorSender string
	var anchorTS int64
	var anchorFromMe bool
	for _, hm := range conv.GetMessages() {
		if hm == nil || hm.GetMessage() == nil {
			continue
		}
		parsed, err := svc.Client.ParseWebMessage(chatJID, hm.GetMessage())
		if err != nil || parsed == nil {
			continue
		}
		ts := parsed.Info.Timestamp.Unix()
		if isAnchorableMessage(parsed) && (anchorID == "" || (ts > 0 && ts > anchorTS)) {
			anchorID = parsed.Info.ID
			anchorSender = parsed.Info.Sender.ToNonAD().String()
			anchorTS = ts
			anchorFromMe = parsed.Info.IsFromMe
		}
		if ts > lastTS {
			lastTS = ts
		}
	}

	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:              canon.String(),
		Name:             name,
		Phone:            phone,
		IsGroup:          isGroup,
		ParticipantCount: len(conv.GetParticipant()),
		LastMessageAt:    lastTS,
		AnchorMsgID:      anchorID,
		AnchorSenderJID:  anchorSender,
		AnchorTS:         anchorTS,
		AnchorFromMe:     anchorFromMe,
		Source:           "history_sync",
		UpdatedAt:        time.Now().Unix(),
	})
}

func handleMessage(ctx context.Context, svc *Service, st *store.Store, logger *slog.Logger, canonicalChat string, v *events.Message, chatName, mediaDir string) bool {
	if v == nil || v.Message == nil {
		return false
	}

	if pm := v.Message.GetProtocolMessage(); pm != nil {
		switch pm.GetType() {
		case waE2E.ProtocolMessage_REVOKE:
			return false
		case waE2E.ProtocolMessage_MESSAGE_EDIT:
			if targetID := pm.GetKey().GetID(); targetID != "" && pm.GetEditedMessage() != nil {
				newText, _, _, _, _, _, _, editedMentions := extractMessageContent(pm.GetEditedMessage())
				newText = resolveMentions(ctx, svc, st, newText, editedMentions)
				if err := st.UpdateMessageText(ctx, canonicalChat, targetID, newText); err != nil {
					logger.Warn("failed to update edited message", "err", err)
				}
			}
			return false
		default:
			return false
		}
	}

	text, msgType, replyToID, mediaFilename, mediaMime, mediaSize, downloadable, mentionedJIDs := extractMessageContent(v.Message)
	text = resolveMentions(ctx, svc, st, text, mentionedJIDs)
	if v.IsEdit {
		if err := st.UpdateMessageText(ctx, canonicalChat, v.Info.ID, text); err != nil {
			logger.Warn("failed to update unwrapped edited message", "err", err)
		}
		return false
	}

	urlsJSON := ExtractURLsJSON(text)

	var mediaLocalPath string
	if downloadable != nil && mediaDir != "" && st.ShouldDownloadMedia(ctx, canonicalChat) {
		settings, err := st.GetAppSettings(ctx)
		maxBytes := int64(20 * 1024 * 1024)
		if err == nil && settings.MediaMaxMB > 0 {
			maxBytes = int64(settings.MediaMaxMB) * 1024 * 1024
		}
		if mediaSize <= 0 || mediaSize <= maxBytes {
			if savedPath, dlErr := downloadMediaLocal(ctx, svc, mediaDir, canonicalChat, v.Info.ID, mediaFilename, mediaMime, maxBytes, downloadable); dlErr != nil {
				logger.Warn("media download skipped", "msg_id", v.Info.ID, "err", dlErr)
			} else {
				mediaLocalPath = savedPath
			}
		}
	}

	senderName := svc.ResolveContactName(ctx, v.Info.Sender)
	if senderName == "" {
		senderName = strings.TrimSpace(v.Info.PushName)
	}

	rec := store.MessageRecord{
		ID:             v.Info.ID,
		ChatJID:        canonicalChat,
		SenderJID:      v.Info.Sender.ToNonAD().String(),
		SenderName:     senderName,
		Timestamp:      v.Info.Timestamp.Unix(),
		Text:           text,
		MsgType:        msgType,
		ReplyToID:      replyToID,
		IsFromMe:       v.Info.IsFromMe,
		IsGroup:        v.Info.IsGroup,
		ChatName:       chatName,
		MediaFilename:  mediaFilename,
		MediaMimetype:  mediaMime,
		MediaSize:      mediaSize,
		MediaLocalPath: mediaLocalPath,
		URLs:           urlsJSON,
	}
	inserted, err := st.SaveMessageCounted(ctx, rec)
	if err != nil {
		logger.Warn("failed to save message", "err", err)
		return false
	}
	return inserted
}

func downloadMediaLocal(ctx context.Context, svc *Service, mediaDir, chatJID, msgID, filename, mimetype string, maxBytes int64, msg whatsmeow.DownloadableMessage) (string, error) {
	if svc == nil || !svc.IsConnected() {
		return "", nil
	}
	dlCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	data, err := svc.Client.Download(dlCtx, msg)
	if err != nil {
		return "", err
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return "", nil
	}

	safeChat := strings.NewReplacer("@", "_", ".", "_", ":", "_", "/", "_", "\\", "_").Replace(chatJID)
	safeID := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(msgID)
	ext := filepath.Ext(filename)
	if ext == "" && mimetype != "" {
		if exts, _ := mime.ExtensionsByType(mimetype); len(exts) > 0 {
			ext = exts[0]
		}
	}
	if ext == "" {
		ext = ".bin"
	}

	relPath := filepath.ToSlash(filepath.Join(safeChat, safeID+ext))
	fullPath := filepath.Join(mediaDir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(fullPath, data, 0o600); err != nil {
		return "", err
	}
	return relPath, nil
}

// ExtractURLsJSON finds unique HTTP/HTTPS URLs in text and returns a JSON array string, or "" if none.
func ExtractURLsJSON(text string) string {
	matches := reExtractURL.FindAllString(text, -1)
	if len(matches) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(matches))
	urls := make([]string, 0, len(matches))
	for _, raw := range matches {
		cleaned := strings.TrimRight(raw, ".,;:!?)")
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		urls = append(urls, cleaned)
	}
	if len(urls) == 0 {
		return ""
	}
	b, err := json.Marshal(urls)
	if err != nil {
		return ""
	}
	return string(b)
}

func resolveMentions(ctx context.Context, svc *Service, st *store.Store, text string, mentionedJIDs []string) string {
	if !strings.Contains(text, "@") {
		return text
	}
	nameByID := make(map[string]string)

	tryResolveJID := func(jid types.JID) string {
		if jid.IsEmpty() {
			return ""
		}
		if svc != nil {
			if name := svc.ResolveMentionName(ctx, jid); name != "" {
				return name
			}
		}
		if st != nil {
			if name := st.LookupNameByUserID(ctx, jid.User); name != "" {
				return name
			}
			if jid.Server == types.HiddenUserServer && svc != nil {
				if pn, err := svc.GetPNForLID(ctx, jid); err == nil && !pn.IsEmpty() {
					if name := st.LookupNameByUserID(ctx, pn.User); name != "" {
						return name
					}
				}
			}
		}
		return ""
	}

	for _, raw := range mentionedJIDs {
		parsed, err := types.ParseJID(strings.TrimSpace(raw))
		if err != nil || parsed.IsEmpty() {
			continue
		}
		if name := tryResolveJID(parsed); name != "" {
			nameByID[parsed.User] = name
		}
	}

	for _, m := range reMentionDigits.FindAllStringSubmatch(text, -1) {
		if len(m) < 2 {
			continue
		}
		digits := m[1]
		if _, exists := nameByID[digits]; exists {
			continue
		}
		for _, srv := range []string{types.HiddenUserServer, types.DefaultUserServer} {
			cand := types.NewJID(digits, srv)
			if name := tryResolveJID(cand); name != "" {
				nameByID[digits] = name
				break
			}
		}
	}

	resolved, _ := store.ReplaceMentionsInText(text, nameByID)
	return resolved
}

func extractMessageContent(m *waE2E.Message) (text, msgType, replyToID, mediaFilename, mediaMime string, mediaSize int64, downloadable whatsmeow.DownloadableMessage, mentionedJIDs []string) {
	if m == nil {
		return "", "other", "", "", "", 0, nil, nil
	}
	switch {
	case m.GetConversation() != "":
		return m.GetConversation(), "text", "", "", "", 0, nil, nil
	case m.GetExtendedTextMessage() != nil:
		ext := m.GetExtendedTextMessage()
		return ext.GetText(), "text", ext.GetContextInfo().GetStanzaID(), "", "", 0, nil, ext.GetContextInfo().GetMentionedJID()
	case m.GetImageMessage() != nil:
		img := m.GetImageMessage()
		return img.GetCaption(), "image", img.GetContextInfo().GetStanzaID(), "", img.GetMimetype(), int64(img.GetFileLength()), img, img.GetContextInfo().GetMentionedJID()
	case m.GetVideoMessage() != nil:
		vid := m.GetVideoMessage()
		return vid.GetCaption(), "video", vid.GetContextInfo().GetStanzaID(), "", vid.GetMimetype(), int64(vid.GetFileLength()), vid, vid.GetContextInfo().GetMentionedJID()
	case m.GetDocumentMessage() != nil:
		doc := m.GetDocumentMessage()
		return doc.GetCaption(), "document", doc.GetContextInfo().GetStanzaID(), doc.GetFileName(), doc.GetMimetype(), int64(doc.GetFileLength()), doc, doc.GetContextInfo().GetMentionedJID()
	case m.GetAudioMessage() != nil:
		aud := m.GetAudioMessage()
		return "", "audio", aud.GetContextInfo().GetStanzaID(), "", aud.GetMimetype(), int64(aud.GetFileLength()), aud, nil
	case m.GetStickerMessage() != nil:
		stk := m.GetStickerMessage()
		return "", "sticker", stk.GetContextInfo().GetStanzaID(), "", stk.GetMimetype(), int64(stk.GetFileLength()), nil, nil
	default:
		return "", "other", "", "", "", 0, nil, nil
	}
}
