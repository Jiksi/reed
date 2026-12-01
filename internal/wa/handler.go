package wa

import (
	"context"
	"log/slog"

	"github.com/Jiksi/reed/internal/privacy"
	"github.com/Jiksi/reed/internal/store"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// RegisterIngestionHandler attaches read-only message and history-sync handlers
// that enforce privacy.Filter before anything is written to SQLite.
func RegisterIngestionHandler(ctx context.Context, svc *Service, filter *privacy.Filter, st *store.Store, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}

	svc.Client.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Message:
			if paused, err := st.IsPaused(ctx); err == nil && paused {
				return
			}
			canonicalChat, ok := filter.ResolveAllowed(ctx, v.Info.Chat)
			if !ok {
				return // Lapis 1: buang sebelum disimpan, jangan log isinya
			}
			handleMessage(ctx, st, logger, canonicalChat, v, "")

		case *events.HistorySync:
			if paused, err := st.IsPaused(ctx); err == nil && paused {
				return
			}
			if v.Data == nil {
				return
			}
			for _, conv := range v.Data.GetConversations() {
				chatJID, err := types.ParseJID(conv.GetID())
				if err != nil || chatJID.IsEmpty() {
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
				for _, histMsg := range conv.GetMessages() {
					if histMsg.GetMessage() == nil {
						continue
					}
					parsed, err := svc.Client.ParseWebMessage(chatJID, histMsg.GetMessage())
					if err != nil || parsed == nil {
						continue
					}
					handleMessage(ctx, st, logger, canonicalChat, parsed, conv.GetName())
				}
			}
		}
	})
}

func handleMessage(ctx context.Context, st *store.Store, logger *slog.Logger, canonicalChat string, v *events.Message, chatName string) {
	if v == nil || v.Message == nil {
		return
	}

	if pm := v.Message.GetProtocolMessage(); pm != nil {
		switch pm.GetType() {
		case waE2E.ProtocolMessage_REVOKE:
			return
		case waE2E.ProtocolMessage_MESSAGE_EDIT:
			if targetID := pm.GetKey().GetID(); targetID != "" && pm.GetEditedMessage() != nil {
				newText, _, _ := extractMessageContent(pm.GetEditedMessage())
				if err := st.UpdateMessageText(ctx, canonicalChat, targetID, newText); err != nil {
					logger.Warn("failed to update edited message", "err", err)
				}
			}
			return
		default:
			return
		}
	}

	text, msgType, replyToID := extractMessageContent(v.Message)
	if v.IsEdit {
		if err := st.UpdateMessageText(ctx, canonicalChat, v.Info.ID, text); err != nil {
			logger.Warn("failed to update unwrapped edited message", "err", err)
		}
		return
	}

	rec := store.MessageRecord{
		ID:         v.Info.ID,
		ChatJID:    canonicalChat,
		SenderJID:  v.Info.Sender.ToNonAD().String(),
		SenderName: v.Info.PushName,
		Timestamp:  v.Info.Timestamp.Unix(),
		Text:       text,
		MsgType:    msgType,
		ReplyToID:  replyToID,
		IsFromMe:   v.Info.IsFromMe,
		IsGroup:    v.Info.IsGroup,
		ChatName:   chatName,
	}
	if err := st.SaveMessage(ctx, rec); err != nil {
		logger.Warn("failed to save message", "err", err)
	}
}

func extractMessageContent(m *waE2E.Message) (text, msgType, replyToID string) {
	if m == nil {
		return "", "other", ""
	}
	switch {
	case m.GetConversation() != "":
		return m.GetConversation(), "text", ""
	case m.GetExtendedTextMessage() != nil:
		ext := m.GetExtendedTextMessage()
		return ext.GetText(), "text", ext.GetContextInfo().GetStanzaID()
	case m.GetImageMessage() != nil:
		img := m.GetImageMessage()
		return img.GetCaption(), "image", img.GetContextInfo().GetStanzaID()
	case m.GetVideoMessage() != nil:
		vid := m.GetVideoMessage()
		return vid.GetCaption(), "video", vid.GetContextInfo().GetStanzaID()
	case m.GetDocumentMessage() != nil:
		doc := m.GetDocumentMessage()
		return doc.GetCaption(), "document", doc.GetContextInfo().GetStanzaID()
	case m.GetAudioMessage() != nil:
		aud := m.GetAudioMessage()
		return "", "audio", aud.GetContextInfo().GetStanzaID()
	case m.GetStickerMessage() != nil:
		stk := m.GetStickerMessage()
		return "", "sticker", stk.GetContextInfo().GetStanzaID()
	default:
		return "", "other", ""
	}
}
