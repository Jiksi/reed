package wa

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/apps/server/internal/mediastore"
	"github.com/Jiksi/reed/apps/server/internal/privacy"
	"github.com/Jiksi/reed/apps/server/internal/store"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

var (
	reExtractURL    = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)
	reMentionDigits = regexp.MustCompile(`@(\d{6,20})`)
)

type HandlerOptions struct {
	Hub        *EventHub
	SyncMgr    *SyncManager
	MediaDir   string
	MediaStore *mediastore.Manager
}

func RegisterIngestionHandler(ctx context.Context, svc *Service, filter *privacy.Filter, st *store.Store, logger *slog.Logger, opts ...HandlerOptions) {
	if logger == nil {
		logger = slog.Default()
	}
	var opt HandlerOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	mediaStore := opt.MediaStore
	if mediaStore == nil && strings.TrimSpace(opt.MediaDir) != "" {
		mediaStore = mediastore.NewManager(opt.MediaDir, store.CrateConnectorConfig{})
	}

	accountID := svc.AccountID()

	isAccountOrGlobalPaused := func() bool {
		if paused, err := st.IsPaused(ctx); err == nil && paused {
			return true
		}
		if accPaused, err := st.IsAccountPaused(ctx, accountID); err == nil && accPaused {
			return true
		}
		return false
	}

	svc.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Message:
			recordDirectoryFromMessage(ctx, svc, st, v)

			if isAccountOrGlobalPaused() {
				return
			}
			canonicalChat, ok := filter.ResolveAllowed(ctx, v.Info.Chat)
			if !ok {
				return
			}
			inserted := handleMessage(ctx, svc, st, logger, canonicalChat, v, "", mediaStore)
			if inserted {
				logger.Info("ingested message", "account_id", accountID, "chat", canonicalChat, "msg_id", v.Info.ID)
				if opt.Hub != nil {
					opt.Hub.Publish("new_message", map[string]any{
						"account_id": accountID,
						"chat_jid":   canonicalChat,
						"id":         v.Info.ID,
						"ts":         v.Info.Timestamp.Unix(),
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
			paused := isAccountOrGlobalPaused()

			for _, conv := range convs {
				chatJID, err := types.ParseJID(conv.GetID())
				if err != nil || chatJID.IsEmpty() {
					continue
				}
				if chatJID.Server == types.BroadcastServer || chatJID.Server == types.NewsletterServer {
					continue
				}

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
					if handleMessage(ctx, svc, st, logger, canonicalChat, parsed, conv.GetName(), mediaStore) {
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
					opt.SyncMgr.NotifyHistorySyncForAccount(accountID, canonicalChat, chatAdded, rawMsgs, chatOldestTS, oldestInfo)
				}
			}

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
				_ = st.UpdateDirectoryContactNameForAccount(ctx, accountID, canon.String(), strings.TrimSpace(pn.GetPushname()), phone, "pushname")
			}
			logger.Info("history sync processed",
				"account_id", accountID,
				"sync_type", v.Data.GetSyncType().String(),
				"total_convs", len(convs),
				"matched_convs", matchedConvs,
				"raw_msgs", totalRawMsgs,
				"processed_msgs", savedMsgs,
			)
			if opt.Hub != nil {
				opt.Hub.Publish("history_sync", map[string]any{
					"account_id":    accountID,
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

func unwrapMessage(m *waE2E.Message) (inner *waE2E.Message, isEdit bool, isViewOnce bool) {
	cur := m
	for i := 0; i < 8 && cur != nil; i++ {
		switch {
		case cur.GetDeviceSentMessage().GetMessage() != nil:
			cur = cur.GetDeviceSentMessage().GetMessage()
		case cur.GetEditedMessage().GetMessage() != nil:
			isEdit = true
			cur = cur.GetEditedMessage().GetMessage()
		case cur.GetEphemeralMessage().GetMessage() != nil:
			cur = cur.GetEphemeralMessage().GetMessage()
		case cur.GetViewOnceMessage().GetMessage() != nil:
			isViewOnce = true
			cur = cur.GetViewOnceMessage().GetMessage()
		case cur.GetViewOnceMessageV2().GetMessage() != nil:
			isViewOnce = true
			cur = cur.GetViewOnceMessageV2().GetMessage()
		case cur.GetViewOnceMessageV2Extension().GetMessage() != nil:
			isViewOnce = true
			cur = cur.GetViewOnceMessageV2Extension().GetMessage()
		case cur.GetDocumentWithCaptionMessage().GetMessage() != nil:
			cur = cur.GetDocumentWithCaptionMessage().GetMessage()
		case cur.GetGroupMentionedMessage().GetMessage() != nil:
			cur = cur.GetGroupMentionedMessage().GetMessage()
		case cur.GetBotInvokeMessage().GetMessage() != nil:
			cur = cur.GetBotInvokeMessage().GetMessage()
		case cur.GetBotForwardedMessage().GetMessage() != nil:
			cur = cur.GetBotForwardedMessage().GetMessage()
		case cur.GetLottieStickerMessage().GetMessage() != nil:
			cur = cur.GetLottieStickerMessage().GetMessage()
		case cur.GetAudioStickerMessage().GetMessage() != nil:
			cur = cur.GetAudioStickerMessage().GetMessage()
		case cur.GetSpoilerMessage().GetMessage() != nil:
			cur = cur.GetSpoilerMessage().GetMessage()
		case cur.GetAssociatedChildMessage().GetMessage() != nil:
			cur = cur.GetAssociatedChildMessage().GetMessage()
		case cur.GetLimitSharingMessage().GetMessage() != nil:
			cur = cur.GetLimitSharingMessage().GetMessage()
		case cur.GetQuestionMessage().GetMessage() != nil:
			cur = cur.GetQuestionMessage().GetMessage()
		case cur.GetQuestionReplyMessage().GetMessage() != nil:
			cur = cur.GetQuestionReplyMessage().GetMessage()
		case cur.GetStatusMentionMessage().GetMessage() != nil:
			cur = cur.GetStatusMentionMessage().GetMessage()
		case cur.GetGroupStatusMentionMessage().GetMessage() != nil:
			cur = cur.GetGroupStatusMentionMessage().GetMessage()
		case cur.GetGroupStatusMessage().GetMessage() != nil:
			cur = cur.GetGroupStatusMessage().GetMessage()
		case cur.GetGroupStatusMessageV2().GetMessage() != nil:
			cur = cur.GetGroupStatusMessageV2().GetMessage()
		case cur.GetPollCreationMessageV4().GetMessage() != nil:
			cur = cur.GetPollCreationMessageV4().GetMessage()
		case cur.GetPollCreationOptionImageMessage().GetMessage() != nil:
			cur = cur.GetPollCreationOptionImageMessage().GetMessage()
		case cur.GetEventCoverImage().GetMessage() != nil:
			cur = cur.GetEventCoverImage().GetMessage()
		default:
			return cur, isEdit, isViewOnce
		}
	}
	return cur, isEdit, isViewOnce
}

func isAnchorableMessage(v *events.Message) bool {
	if v == nil || v.Message == nil || strings.TrimSpace(v.Info.ID) == "" {
		return false
	}
	msg, _, _ := unwrapMessage(v.Message)
	if msg == nil {
		return false
	}
	if msg.GetProtocolMessage() != nil ||
		msg.GetSecretEncryptedMessage() != nil ||
		msg.GetReactionMessage() != nil ||
		msg.GetEncReactionMessage() != nil ||
		msg.GetPinInChatMessage() != nil ||
		msg.GetKeepInChatMessage() != nil ||
		msg.GetPollUpdateMessage() != nil ||
		msg.GetEncEventResponseMessage() != nil ||
		msg.GetAlbumMessage() != nil {
		return false
	}
	_, msgType, _, _, _, _, _, _ := extractMessageContent(msg)
	return msgType != "other" && msgType != "pin"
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
		AccountID:       svc.AccountID(),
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
	if conv == nil || st == nil {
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
	if !isGroup && svc != nil {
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
		if svc == nil || svc.Client == nil {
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

	accountID := svc.AccountID()
	if !isGroup && lastTS <= 0 {
		if name != "" || phone != "" {
			_ = st.UpdateDirectoryContactNameForAccount(ctx, accountID, canon.String(), name, phone, "history_sync")
		}
		return
	}

	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		AccountID:        accountID,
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

func handleMessage(ctx context.Context, svc *Service, st *store.Store, logger *slog.Logger, canonicalChat string, v *events.Message, chatName string, mediaStore *mediastore.Manager) bool {
	if v == nil || v.Message == nil {
		return false
	}
	if logger == nil {
		logger = slog.Default()
	}
	accountID := svc.AccountID()

	msg, unwrappedEdit, _ := unwrapMessage(v.Message)
	if msg == nil {
		return false
	}
	isEdit := v.IsEdit || unwrappedEdit || v.Info.Edit == types.EditAttributeMessageEdit

	resolveSenderName := func() string {
		var name string
		if svc != nil {
			name = svc.ResolveContactName(ctx, v.Info.Sender)
		}
		if name == "" {
			name = strings.TrimSpace(v.Info.PushName)
		}
		if name == "" && v.Info.IsFromMe {
			name = "Me"
		}
		return name
	}

	applyEdit := func(targetID string, editedBody *waE2E.Message, editTS int64) bool {
		editedBody, _, _ = unwrapMessage(editedBody)
		if editedBody != nil && editedBody.GetProtocolMessage() != nil && editedBody.GetProtocolMessage().GetType() == waE2E.ProtocolMessage_MESSAGE_EDIT {
			if targetID == "" {
				targetID = editedBody.GetProtocolMessage().GetKey().GetID()
			}
			editedBody, _, _ = unwrapMessage(editedBody.GetProtocolMessage().GetEditedMessage())
		}
		if targetID == "" || editedBody == nil {
			return false
		}
		newText, newType, replyToID, mediaFilename, mediaMime, mediaSize, _, editedMentions := extractMessageContent(editedBody)
		if newType == "other" && strings.TrimSpace(newText) == "" {
			return false
		}
		isForwarded, forwardingScore := extractForwardInfo(editedBody)
		newText = resolveMentions(ctx, svc, st, newText, editedMentions)
		urlsJSON := ExtractURLsJSON(newText)
		if editTS <= 0 {
			editTS = v.Info.Timestamp.Unix()
		}
		if editTS <= 0 {
			editTS = time.Now().Unix()
		}
		updated, err := st.UpdateMessageEditForAccount(ctx, accountID, canonicalChat, targetID, newText, urlsJSON, editTS)
		if err != nil {
			logger.Warn("failed to update edited message", "err", err)
			return false
		}
		if updated {
			return false
		}
		if newType == "other" {
			return false
		}
		msgTS := v.Info.Timestamp.Unix()
		if msgTS <= 0 {
			msgTS = editTS
		}
		rec := store.MessageRecord{
			AccountID:       accountID,
			ID:              targetID,
			ChatJID:         canonicalChat,
			SenderJID:       v.Info.Sender.ToNonAD().String(),
			SenderName:      resolveSenderName(),
			Timestamp:       msgTS,
			Text:            newText,
			MsgType:         newType,
			ReplyToID:       replyToID,
			IsFromMe:        v.Info.IsFromMe,
			IsGroup:         v.Info.IsGroup,
			ChatName:        chatName,
			MediaFilename:   mediaFilename,
			MediaMimetype:   mediaMime,
			MediaSize:       mediaSize,
			URLs:            urlsJSON,
			EditedAt:        editTS,
			IsForwarded:     isForwarded,
			ForwardingScore: forwardingScore,
		}
		inserted, saveErr := st.SaveMessageCounted(ctx, rec)
		if saveErr != nil {
			logger.Warn("failed to save edited message fallback", "err", saveErr)
			return false
		}
		return inserted
	}

	if pm := msg.GetProtocolMessage(); pm != nil {
		switch pm.GetType() {
		case waE2E.ProtocolMessage_REVOKE:
			return false
		case waE2E.ProtocolMessage_MESSAGE_EDIT:
			editTS := pm.GetTimestampMS() / 1000
			return applyEdit(pm.GetKey().GetID(), pm.GetEditedMessage(), editTS)
		default:
			return false
		}
	}

	if enc := msg.GetSecretEncryptedMessage(); enc != nil {
		targetID := enc.GetTargetMessageKey().GetID()
		if svc != nil && svc.Client != nil {
			evtCopy := *v
			evtCopy.Message = msg
			decrypted, err := svc.Client.DecryptSecretEncryptedMessage(ctx, &evtCopy)
			if err == nil && decrypted != nil {
				switch enc.GetSecretEncType() {
				case waE2E.SecretEncryptedMessage_MESSAGE_EDIT,
					waE2E.SecretEncryptedMessage_EVENT_EDIT,
					waE2E.SecretEncryptedMessage_POLL_EDIT:
					return applyEdit(targetID, decrypted, v.Info.Timestamp.Unix())
				}
			} else if err != nil {
				logger.Warn("failed to decrypt secret encrypted message",
					"chat", canonicalChat,
					"enc_type", enc.GetSecretEncType().String(),
					"target_id", targetID,
					"err", err,
				)
			}
		}
		return false
	}

	if v.Info.Edit == types.EditAttributeSenderRevoke || v.Info.Edit == types.EditAttributeAdminRevoke {
		return false
	}

	if msg.GetReactionMessage() != nil || msg.GetEncReactionMessage() != nil {
		rm := msg.GetReactionMessage()
		if rm == nil && svc != nil && svc.Client != nil {
			evtCopy := *v
			evtCopy.Message = msg
			rm, _ = svc.Client.DecryptReaction(ctx, &evtCopy)
		}
		if rm != nil && rm.GetKey().GetID() != "" {
			_ = st.UpdateMessageReactionForAccount(ctx, accountID, canonicalChat, rm.GetKey().GetID(), v.Info.Sender.ToNonAD().String(), resolveSenderName(), rm.GetText())
		}
		return false
	}

	if pin := msg.GetPinInChatMessage(); pin != nil {
		targetID := pin.GetKey().GetID()
		isPin := pin.GetType() == waE2E.PinInChatMessage_PIN_FOR_ALL
		isUnpin := pin.GetType() == waE2E.PinInChatMessage_UNPIN_FOR_ALL
		if targetID != "" && (isPin || isUnpin) {
			if _, err := st.SetMessagePinnedForAccount(ctx, accountID, canonicalChat, targetID, isPin); err != nil {
				logger.Warn("failed to update pinned state", "msg_id", targetID, "err", err)
			}
		}
		preview := st.GetMessagePreviewForAccount(ctx, accountID, canonicalChat, targetID)
		var pinText string
		if isUnpin {
			if preview != "" {
				pinText = "Unpinned a message: " + strconv.Quote(preview)
			} else {
				pinText = "Unpinned a message"
			}
		} else {
			if preview != "" {
				pinText = "Pinned a message: " + strconv.Quote(preview)
			} else {
				pinText = "Pinned a message"
			}
		}
		rec := store.MessageRecord{
			AccountID:  accountID,
			ID:         v.Info.ID,
			ChatJID:    canonicalChat,
			SenderJID:  v.Info.Sender.ToNonAD().String(),
			SenderName: resolveSenderName(),
			Timestamp:  v.Info.Timestamp.Unix(),
			Text:       pinText,
			MsgType:    "pin",
			ReplyToID:  targetID,
			IsFromMe:   v.Info.IsFromMe,
			IsGroup:    v.Info.IsGroup,
			ChatName:   chatName,
			URLs:       ExtractURLsJSON(pinText),
		}
		inserted, err := st.SaveMessageCounted(ctx, rec)
		if err != nil {
			logger.Warn("failed to save pin event", "err", err)
			return false
		}
		return inserted
	}

	isForwarded, forwardingScore := extractForwardInfo(v.Message)
	var fallbackReplyID string
	if encComment := msg.GetEncCommentMessage(); encComment != nil {
		if svc == nil || svc.Client == nil {
			return false
		}
		evtCopy := *v
		evtCopy.Message = msg
		dec, err := svc.Client.DecryptComment(ctx, &evtCopy)
		if err != nil || dec == nil {
			return false
		}
		msg, _, _ = unwrapMessage(dec)
		if msg == nil {
			return false
		}
		fallbackReplyID = encComment.GetTargetMessageKey().GetID()
		decFwd, decScore := extractForwardInfo(msg)
		isForwarded = isForwarded || decFwd
		if decScore > forwardingScore {
			forwardingScore = decScore
		}
	}

	if msg.GetKeepInChatMessage() != nil ||
		msg.GetStickerSyncRmrMessage() != nil ||
		msg.GetPlaceholderMessage() != nil ||
		msg.GetMessageHistoryNotice() != nil ||
		msg.GetMessageHistoryBundle() != nil ||
		msg.GetAlbumMessage() != nil ||
		msg.GetPollUpdateMessage() != nil ||
		msg.GetEncEventResponseMessage() != nil ||
		msg.GetGroupRootKeyShare() != nil ||
		msg.GetRootSecretDistributeMessage() != nil ||
		msg.GetStatusNotificationMessage() != nil {
		return false
	}

	text, msgType, replyToID, mediaFilename, mediaMime, mediaSize, downloadable, mentionedJIDs := extractMessageContent(msg)
	if replyToID == "" && fallbackReplyID != "" {
		replyToID = fallbackReplyID
	}
	text = resolveMentions(ctx, svc, st, text, mentionedJIDs)

	var editedAt int64
	if isEdit {
		if msgType == "other" && strings.TrimSpace(text) == "" {
			return false
		}
		urlsJSON := ExtractURLsJSON(text)
		editTS := v.Info.Timestamp.Unix()
		if editTS <= 0 {
			editTS = time.Now().Unix()
		}
		updated, err := st.UpdateMessageEditForAccount(ctx, accountID, canonicalChat, v.Info.ID, text, urlsJSON, editTS)
		if err != nil {
			logger.Warn("failed to update unwrapped edited message", "err", err)
			return false
		}
		if updated {
			return false
		}
		if msgType == "other" {
			return false
		}
		editedAt = editTS
	}

	if msgType == "other" && strings.TrimSpace(text) == "" && mediaFilename == "" && downloadable == nil {
		logger.Debug("skipping empty unsupported message", "chat", canonicalChat, "msg_id", v.Info.ID)
		return false
	}

	urlsJSON := ExtractURLsJSON(text)

	var mediaLocalPath string
	if downloadable != nil && mediaStore != nil && st.ShouldDownloadMediaForAccount(ctx, accountID, canonicalChat) && mediaStore.AllowsMsgType(msgType) {
		exists, hasMedia, _ := st.CheckMessageMediaStatusForAccount(ctx, accountID, canonicalChat, v.Info.ID)
		if !exists || !hasMedia {
			settings, err := st.GetAppSettings(ctx)
			maxBytes := int64(20 * 1024 * 1024)
			if err == nil && settings.MediaMaxMB > 0 {
				maxBytes = int64(settings.MediaMaxMB) * 1024 * 1024
			}
			if mediaSize <= 0 || mediaSize <= maxBytes {
				if savedRef, dlSize, dlErr := downloadAndSaveMedia(ctx, svc, mediaStore, canonicalChat, v.Info.ID, mediaFilename, mediaMime, maxBytes, downloadable); dlErr != nil {
					logger.Warn("media download/save skipped", "msg_id", v.Info.ID, "backend", mediaStore.ActiveBackend(), "err", dlErr)
				} else if savedRef != "" {
					mediaLocalPath = savedRef
					if mediaSize <= 0 && dlSize > 0 {
						mediaSize = dlSize
					}
					if exists && !hasMedia {
						if upErr := st.UpdateMessageMediaForAccount(ctx, accountID, canonicalChat, v.Info.ID, savedRef, mediaSize); upErr != nil {
							logger.Warn("failed to backfill message media ref", "msg_id", v.Info.ID, "err", upErr)
						}
					}
				}
			}
		}
	}

	var isPinned bool
	var reactionsJSON string
	if v.SourceWebMsg != nil {
		if v.SourceWebMsg.GetPinInChat().GetType() == waWeb.PinInChat_PIN_FOR_ALL {
			isPinned = true
		}
		if rawReactions := v.SourceWebMsg.GetReactions(); len(rawReactions) > 0 {
			var list []store.MessageReaction
			for _, wr := range rawReactions {
				if wr == nil || strings.TrimSpace(wr.GetText()) == "" {
					continue
				}
				var senderJID, senderDisplay string
				if p := strings.TrimSpace(wr.GetKey().GetParticipant()); p != "" {
					senderJID = p
					if parsed, pErr := types.ParseJID(p); pErr == nil && svc != nil {
						senderDisplay = svc.ResolveContactName(ctx, parsed)
					}
				} else if wr.GetKey().GetFromMe() {
					senderDisplay = "Me"
				}
				if senderDisplay == "" {
					senderDisplay = senderJID
				}
				list = append(list, store.MessageReaction{
					SenderJID: senderJID,
					Sender:    senderDisplay,
					Emoji:     strings.TrimSpace(wr.GetText()),
				})
			}
			if len(list) > 0 {
				if b, mErr := json.Marshal(list); mErr == nil {
					reactionsJSON = string(b)
				}
			}
		}
	}

	rec := store.MessageRecord{
		AccountID:       accountID,
		ID:              v.Info.ID,
		ChatJID:         canonicalChat,
		SenderJID:       v.Info.Sender.ToNonAD().String(),
		SenderName:      resolveSenderName(),
		Timestamp:       v.Info.Timestamp.Unix(),
		Text:            text,
		MsgType:         msgType,
		ReplyToID:       replyToID,
		IsFromMe:        v.Info.IsFromMe,
		IsGroup:         v.Info.IsGroup,
		ChatName:        chatName,
		MediaFilename:   mediaFilename,
		MediaMimetype:   mediaMime,
		MediaSize:       mediaSize,
		MediaLocalPath:  mediaLocalPath,
		MediaMeta:       extractMediaMeta(msgType, downloadable),
		URLs:            urlsJSON,
		EditedAt:        editedAt,
		IsPinned:        isPinned,
		Reactions:       reactionsJSON,
		IsForwarded:     isForwarded,
		ForwardingScore: forwardingScore,
	}
	inserted, err := st.SaveMessageCounted(ctx, rec)
	if err != nil {
		logger.Warn("failed to save message", "err", err)
		return false
	}
	return inserted
}

func cleanMediaMime(mimetype string) string {
	mt := strings.TrimSpace(mimetype)
	if idx := strings.Index(mt, ";"); idx >= 0 {
		mt = strings.TrimSpace(mt[:idx])
	}
	return strings.ToLower(mt)
}

func inferMediaExtension(filename, mimetype string) string {
	if ext := strings.TrimSpace(filepath.Ext(filename)); ext != "" {
		return strings.ToLower(ext)
	}
	cleanMime := cleanMediaMime(mimetype)
	switch cleanMime {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/quicktime":
		return ".mov"
	case "audio/ogg":
		return ".ogg"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/mp4", "audio/aac":
		return ".m4a"
	case "application/pdf":
		return ".pdf"
	}
	if cleanMime != "" {
		if exts, _ := mime.ExtensionsByType(cleanMime); len(exts) > 0 {
			return exts[0]
		}
	}
	return ".bin"
}

func downloadAndSaveMedia(ctx context.Context, svc *Service, mediaStore *mediastore.Manager, chatJID, msgID, filename, mimetype string, maxBytes int64, msg whatsmeow.DownloadableMessage) (string, int64, error) {
	if svc == nil || !svc.IsConnected() {
		return "", 0, nil
	}
	dlCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	data, err := svc.Client.Download(dlCtx, msg)
	if err != nil {
		return "", 0, err
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return "", 0, nil
	}

	safeAccount := SanitizePathSegment(svc.AccountID())
	safeChat := SanitizePathSegment(chatJID)
	safeID := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(msgID)
	ext := inferMediaExtension(filename, mimetype)
	relPath := filepath.ToSlash(filepath.Join(safeAccount, safeChat, safeID+ext))

	savedRef, err := mediaStore.Save(ctx, relPath, data, cleanMediaMime(mimetype))
	if err != nil {
		return "", 0, err
	}
	return savedRef, int64(len(data)), nil
}

func SanitizePathSegment(raw string) string {
	return strings.NewReplacer("@", "_", ".", "_", ":", "_", "/", "_", "\\", "_").Replace(strings.TrimSpace(raw))
}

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
			accID := svc.AccountID()
			if name := st.LookupNameByUserIDForAccount(ctx, accID, jid.User); name != "" {
				return name
			}
			if jid.Server == types.HiddenUserServer && svc != nil {
				if pn, err := svc.GetPNForLID(ctx, jid); err == nil && !pn.IsEmpty() {
					if name := st.LookupNameByUserIDForAccount(ctx, accID, pn.User); name != "" {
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

func extractForwardInfo(m *waE2E.Message) (isForwarded bool, forwardingScore int) {
	cur := m
	wrapperForwarded := false
	for i := 0; i < 8 && cur != nil; i++ {
		switch {
		case cur.GetDeviceSentMessage().GetMessage() != nil:
			cur = cur.GetDeviceSentMessage().GetMessage()
		case cur.GetEditedMessage().GetMessage() != nil:
			cur = cur.GetEditedMessage().GetMessage()
		case cur.GetEphemeralMessage().GetMessage() != nil:
			cur = cur.GetEphemeralMessage().GetMessage()
		case cur.GetViewOnceMessage().GetMessage() != nil:
			cur = cur.GetViewOnceMessage().GetMessage()
		case cur.GetViewOnceMessageV2().GetMessage() != nil:
			cur = cur.GetViewOnceMessageV2().GetMessage()
		case cur.GetViewOnceMessageV2Extension().GetMessage() != nil:
			cur = cur.GetViewOnceMessageV2Extension().GetMessage()
		case cur.GetDocumentWithCaptionMessage().GetMessage() != nil:
			cur = cur.GetDocumentWithCaptionMessage().GetMessage()
		case cur.GetGroupMentionedMessage().GetMessage() != nil:
			cur = cur.GetGroupMentionedMessage().GetMessage()
		case cur.GetBotInvokeMessage().GetMessage() != nil:
			cur = cur.GetBotInvokeMessage().GetMessage()
		case cur.GetBotForwardedMessage().GetMessage() != nil:
			wrapperForwarded = true
			cur = cur.GetBotForwardedMessage().GetMessage()
		case cur.GetLottieStickerMessage().GetMessage() != nil:
			cur = cur.GetLottieStickerMessage().GetMessage()
		case cur.GetAudioStickerMessage().GetMessage() != nil:
			cur = cur.GetAudioStickerMessage().GetMessage()
		case cur.GetSpoilerMessage().GetMessage() != nil:
			cur = cur.GetSpoilerMessage().GetMessage()
		case cur.GetAssociatedChildMessage().GetMessage() != nil:
			cur = cur.GetAssociatedChildMessage().GetMessage()
		case cur.GetLimitSharingMessage().GetMessage() != nil:
			cur = cur.GetLimitSharingMessage().GetMessage()
		case cur.GetQuestionMessage().GetMessage() != nil:
			cur = cur.GetQuestionMessage().GetMessage()
		case cur.GetQuestionReplyMessage().GetMessage() != nil:
			cur = cur.GetQuestionReplyMessage().GetMessage()
		case cur.GetStatusMentionMessage().GetMessage() != nil:
			cur = cur.GetStatusMentionMessage().GetMessage()
		case cur.GetGroupStatusMentionMessage().GetMessage() != nil:
			cur = cur.GetGroupStatusMentionMessage().GetMessage()
		case cur.GetGroupStatusMessage().GetMessage() != nil:
			cur = cur.GetGroupStatusMessage().GetMessage()
		case cur.GetGroupStatusMessageV2().GetMessage() != nil:
			cur = cur.GetGroupStatusMessageV2().GetMessage()
		case cur.GetPollCreationMessageV4().GetMessage() != nil:
			cur = cur.GetPollCreationMessageV4().GetMessage()
		case cur.GetPollCreationOptionImageMessage().GetMessage() != nil:
			cur = cur.GetPollCreationOptionImageMessage().GetMessage()
		case cur.GetEventCoverImage().GetMessage() != nil:
			cur = cur.GetEventCoverImage().GetMessage()
		default:
			goto unwrapped
		}
	}
unwrapped:
	if cur == nil {
		return wrapperForwarded, 0
	}
	if cm := cur.GetCommentMessage(); cm != nil {
		innerFwd, innerScore := extractForwardInfo(cm.GetMessage())
		return wrapperForwarded || innerFwd, innerScore
	}
	ci := extractMessageContextInfo(cur)
	score := int(ci.GetForwardingScore())
	forwarded := wrapperForwarded ||
		ci.GetIsForwarded() ||
		score > 0 ||
		ci.GetForwardOrigin() != waE2E.ContextInfo_UNKNOWN ||
		ci.GetForwardedNewsletterMessageInfo() != nil ||
		ci.GetBusinessMessageForwardInfo() != nil ||
		ci.GetForwardedAiBotMessageInfo() != nil
	return forwarded, score
}

func extractMessageContextInfo(m *waE2E.Message) *waE2E.ContextInfo {
	if m == nil {
		return nil
	}
	switch {
	case m.GetExtendedTextMessage() != nil:
		return m.GetExtendedTextMessage().GetContextInfo()
	case m.GetImageMessage() != nil:
		return m.GetImageMessage().GetContextInfo()
	case m.GetInstantImageMessage() != nil:
		return m.GetInstantImageMessage().GetContextInfo()
	case m.GetVideoMessage() != nil:
		return m.GetVideoMessage().GetContextInfo()
	case m.GetPtvMessage() != nil:
		return m.GetPtvMessage().GetContextInfo()
	case m.GetInstantVideoMessage() != nil:
		return m.GetInstantVideoMessage().GetContextInfo()
	case m.GetDocumentMessage() != nil:
		return m.GetDocumentMessage().GetContextInfo()
	case m.GetAudioMessage() != nil:
		return m.GetAudioMessage().GetContextInfo()
	case m.GetStickerMessage() != nil:
		return m.GetStickerMessage().GetContextInfo()
	case m.GetLocationMessage() != nil:
		return m.GetLocationMessage().GetContextInfo()
	case m.GetLiveLocationMessage() != nil:
		return m.GetLiveLocationMessage().GetContextInfo()
	case m.GetContactMessage() != nil:
		return m.GetContactMessage().GetContextInfo()
	case m.GetContactsArrayMessage() != nil:
		return m.GetContactsArrayMessage().GetContextInfo()
	case m.GetPollCreationMessage() != nil:
		return m.GetPollCreationMessage().GetContextInfo()
	case m.GetPollCreationMessageV2() != nil:
		return m.GetPollCreationMessageV2().GetContextInfo()
	case m.GetPollCreationMessageV3() != nil:
		return m.GetPollCreationMessageV3().GetContextInfo()
	case m.GetPollCreationMessageV5() != nil:
		return m.GetPollCreationMessageV5().GetContextInfo()
	case m.GetPollCreationMessageV6() != nil:
		return m.GetPollCreationMessageV6().GetContextInfo()
	case m.GetPollResultSnapshotMessage() != nil:
		return m.GetPollResultSnapshotMessage().GetContextInfo()
	case m.GetPollResultSnapshotMessageV3() != nil:
		return m.GetPollResultSnapshotMessageV3().GetContextInfo()
	case m.GetEventMessage() != nil:
		return m.GetEventMessage().GetContextInfo()
	case m.GetGroupInviteMessage() != nil:
		return m.GetGroupInviteMessage().GetContextInfo()
	case m.GetButtonsMessage() != nil:
		return m.GetButtonsMessage().GetContextInfo()
	case m.GetButtonsResponseMessage() != nil:
		return m.GetButtonsResponseMessage().GetContextInfo()
	case m.GetListMessage() != nil:
		return m.GetListMessage().GetContextInfo()
	case m.GetListResponseMessage() != nil:
		return m.GetListResponseMessage().GetContextInfo()
	case m.GetTemplateMessage() != nil:
		return m.GetTemplateMessage().GetContextInfo()
	case m.GetTemplateButtonReplyMessage() != nil:
		return m.GetTemplateButtonReplyMessage().GetContextInfo()
	case m.GetInteractiveMessage() != nil:
		return m.GetInteractiveMessage().GetContextInfo()
	case m.GetInteractiveResponseMessage() != nil:
		return m.GetInteractiveResponseMessage().GetContextInfo()
	case m.GetProductMessage() != nil:
		return m.GetProductMessage().GetContextInfo()
	case m.GetOrderMessage() != nil:
		return m.GetOrderMessage().GetContextInfo()
	default:
		return nil
	}
}

func extractMessageContent(m *waE2E.Message) (text, msgType, replyToID, mediaFilename, mediaMime string, mediaSize int64, downloadable whatsmeow.DownloadableMessage, mentionedJIDs []string) {
	m, _, _ = unwrapMessage(m)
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
	case m.GetInstantImageMessage() != nil:
		img := m.GetInstantImageMessage()
		return img.GetCaption(), "image", img.GetContextInfo().GetStanzaID(), "", img.GetMimetype(), int64(img.GetFileLength()), img, img.GetContextInfo().GetMentionedJID()
	case m.GetVideoMessage() != nil:
		vid := m.GetVideoMessage()
		return vid.GetCaption(), "video", vid.GetContextInfo().GetStanzaID(), "", vid.GetMimetype(), int64(vid.GetFileLength()), vid, vid.GetContextInfo().GetMentionedJID()
	case m.GetPtvMessage() != nil:
		vid := m.GetPtvMessage()
		return vid.GetCaption(), "video", vid.GetContextInfo().GetStanzaID(), "", vid.GetMimetype(), int64(vid.GetFileLength()), vid, vid.GetContextInfo().GetMentionedJID()
	case m.GetInstantVideoMessage() != nil:
		vid := m.GetInstantVideoMessage()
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
	case m.GetLocationMessage() != nil:
		loc := m.GetLocationMessage()
		var parts []string
		if name := strings.TrimSpace(loc.GetName()); name != "" {
			parts = append(parts, name)
		}
		if addr := strings.TrimSpace(loc.GetAddress()); addr != "" {
			parts = append(parts, addr)
		}
		if comment := strings.TrimSpace(loc.GetComment()); comment != "" {
			parts = append(parts, comment)
		}
		coords := fmt.Sprintf("%.6f, %.6f", loc.GetDegreesLatitude(), loc.GetDegreesLongitude())
		if loc.GetDegreesLatitude() != 0 || loc.GetDegreesLongitude() != 0 {
			mapsURL := strings.TrimSpace(loc.GetURL())
			if mapsURL == "" {
				mapsURL = fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", loc.GetDegreesLatitude(), loc.GetDegreesLongitude())
			}
			parts = append(parts, coords+" · "+mapsURL)
		} else if u := strings.TrimSpace(loc.GetURL()); u != "" {
			parts = append(parts, u)
		}
		return strings.Join(parts, "\n"), "location", loc.GetContextInfo().GetStanzaID(), "", "", 0, nil, loc.GetContextInfo().GetMentionedJID()
	case m.GetLiveLocationMessage() != nil:
		loc := m.GetLiveLocationMessage()
		parts := []string{"Live location"}
		if capStr := strings.TrimSpace(loc.GetCaption()); capStr != "" {
			parts = append(parts, capStr)
		}
		if loc.GetDegreesLatitude() != 0 || loc.GetDegreesLongitude() != 0 {
			parts = append(parts, fmt.Sprintf("%.6f, %.6f · https://maps.google.com/?q=%.6f,%.6f",
				loc.GetDegreesLatitude(), loc.GetDegreesLongitude(), loc.GetDegreesLatitude(), loc.GetDegreesLongitude()))
		}
		return strings.Join(parts, "\n"), "location", loc.GetContextInfo().GetStanzaID(), "", "", 0, nil, loc.GetContextInfo().GetMentionedJID()
	case m.GetContactMessage() != nil:
		c := m.GetContactMessage()
		return formatSingleContact(c), "contact", c.GetContextInfo().GetStanzaID(), "", "", 0, nil, c.GetContextInfo().GetMentionedJID()
	case m.GetContactsArrayMessage() != nil:
		ca := m.GetContactsArrayMessage()
		var items []string
		for _, c := range ca.GetContacts() {
			if s := formatSingleContact(c); s != "" {
				items = append(items, strings.TrimPrefix(s, "Contact: "))
			}
		}
		header := "Contacts"
		if dn := strings.TrimSpace(ca.GetDisplayName()); dn != "" {
			header = dn
		}
		if len(items) > 0 {
			return header + ": " + strings.Join(items, "; "), "contact", ca.GetContextInfo().GetStanzaID(), "", "", 0, nil, ca.GetContextInfo().GetMentionedJID()
		}
		return header, "contact", ca.GetContextInfo().GetStanzaID(), "", "", 0, nil, ca.GetContextInfo().GetMentionedJID()
	case m.GetPollCreationMessage() != nil:
		return formatPollCreation(m.GetPollCreationMessage())
	case m.GetPollCreationMessageV2() != nil:
		return formatPollCreation(m.GetPollCreationMessageV2())
	case m.GetPollCreationMessageV3() != nil:
		return formatPollCreation(m.GetPollCreationMessageV3())
	case m.GetPollCreationMessageV5() != nil:
		return formatPollCreation(m.GetPollCreationMessageV5())
	case m.GetPollCreationMessageV6() != nil:
		return formatPollCreation(m.GetPollCreationMessageV6())
	case m.GetPollResultSnapshotMessage() != nil:
		return formatPollResults(m.GetPollResultSnapshotMessage())
	case m.GetPollResultSnapshotMessageV3() != nil:
		return formatPollResults(m.GetPollResultSnapshotMessageV3())
	case m.GetEventMessage() != nil:
		ev := m.GetEventMessage()
		prefix := "Event"
		if ev.GetIsCanceled() {
			prefix = "Canceled event"
		}
		title := strings.TrimSpace(ev.GetName())
		var lines []string
		if title != "" {
			lines = append(lines, prefix+": "+title)
		} else {
			lines = append(lines, prefix)
		}
		if stTS := ev.GetStartTime(); stTS > 0 {
			lines = append(lines, "Start: "+time.Unix(stTS, 0).Format("2006-01-02 15:04"))
		}
		if loc := ev.GetLocation(); loc != nil {
			locStr := joinNonEmpty(" · ", loc.GetName(), loc.GetAddress())
			if locStr != "" {
				lines = append(lines, "Location: "+locStr)
			}
		}
		if link := strings.TrimSpace(ev.GetJoinLink()); link != "" {
			lines = append(lines, "Link: "+link)
		}
		if desc := strings.TrimSpace(ev.GetDescription()); desc != "" {
			lines = append(lines, desc)
		}
		return strings.Join(lines, "\n"), "event", ev.GetContextInfo().GetStanzaID(), "", "", 0, nil, ev.GetContextInfo().GetMentionedJID()
	case m.GetCallLogMesssage() != nil:
		cl := m.GetCallLogMesssage()
		kind := "Voice call"
		if cl.GetIsVideo() {
			kind = "Video call"
		}
		outcome := strings.ToLower(strings.ReplaceAll(cl.GetCallOutcome().String(), "_", " "))
		var parts []string
		parts = append(parts, kind)
		if outcome != "" && outcome != "connected" {
			parts = append(parts, "("+outcome+")")
		}
		if dur := cl.GetDurationSecs(); dur > 0 {
			parts = append(parts, fmt.Sprintf("%ds", dur))
		}
		return strings.Join(parts, " "), "call", "", "", "", 0, nil, nil
	case m.GetScheduledCallCreationMessage() != nil:
		sc := m.GetScheduledCallCreationMessage()
		kind := "Scheduled voice call"
		if sc.GetCallType() == waE2E.ScheduledCallCreationMessage_VIDEO {
			kind = "Scheduled video call"
		}
		var lines []string
		if t := strings.TrimSpace(sc.GetTitle()); t != "" {
			lines = append(lines, kind+": "+t)
		} else {
			lines = append(lines, kind)
		}
		if ms := sc.GetScheduledTimestampMS(); ms > 0 {
			lines = append(lines, time.UnixMilli(ms).Format("2006-01-02 15:04"))
		}
		return strings.Join(lines, "\n"), "call", "", "", "", 0, nil, nil
	case m.GetCall() != nil:
		return "Call", "call", "", "", "", 0, nil, nil
	case m.GetGroupInviteMessage() != nil:
		gi := m.GetGroupInviteMessage()
		var lines []string
		if gn := strings.TrimSpace(gi.GetGroupName()); gn != "" {
			lines = append(lines, "Group invite: "+gn)
		} else {
			lines = append(lines, "Group invite")
		}
		if capStr := strings.TrimSpace(gi.GetCaption()); capStr != "" {
			lines = append(lines, capStr)
		}
		return strings.Join(lines, "\n"), "invite", gi.GetContextInfo().GetStanzaID(), "", "", 0, nil, gi.GetContextInfo().GetMentionedJID()
	case m.GetCommentMessage() != nil:
		cm := m.GetCommentMessage()
		t, mt, rID, fn, mimeType, sz, dl, mentions := extractMessageContent(cm.GetMessage())
		if rID == "" {
			rID = cm.GetTargetMessageKey().GetID()
		}
		return t, mt, rID, fn, mimeType, sz, dl, mentions
	case m.GetButtonsMessage() != nil:
		bm := m.GetButtonsMessage()
		if bm.GetImageMessage() != nil {
			img := bm.GetImageMessage()
			body := joinNonEmpty("\n", img.GetCaption(), bm.GetContentText(), bm.GetFooterText())
			return body, "image", bm.GetContextInfo().GetStanzaID(), "", img.GetMimetype(), int64(img.GetFileLength()), img, bm.GetContextInfo().GetMentionedJID()
		}
		if bm.GetVideoMessage() != nil {
			vid := bm.GetVideoMessage()
			body := joinNonEmpty("\n", vid.GetCaption(), bm.GetContentText(), bm.GetFooterText())
			return body, "video", bm.GetContextInfo().GetStanzaID(), "", vid.GetMimetype(), int64(vid.GetFileLength()), vid, bm.GetContextInfo().GetMentionedJID()
		}
		if bm.GetDocumentMessage() != nil {
			doc := bm.GetDocumentMessage()
			body := joinNonEmpty("\n", doc.GetCaption(), bm.GetContentText(), bm.GetFooterText())
			return body, "document", bm.GetContextInfo().GetStanzaID(), doc.GetFileName(), doc.GetMimetype(), int64(doc.GetFileLength()), doc, bm.GetContextInfo().GetMentionedJID()
		}
		return joinNonEmpty("\n", bm.GetText(), bm.GetContentText(), bm.GetFooterText()), "text", bm.GetContextInfo().GetStanzaID(), "", "", 0, nil, bm.GetContextInfo().GetMentionedJID()
	case m.GetButtonsResponseMessage() != nil:
		br := m.GetButtonsResponseMessage()
		val := strings.TrimSpace(br.GetSelectedDisplayText())
		if val == "" {
			val = strings.TrimSpace(br.GetSelectedButtonID())
		}
		return val, "text", br.GetContextInfo().GetStanzaID(), "", "", 0, nil, br.GetContextInfo().GetMentionedJID()
	case m.GetListMessage() != nil:
		lm := m.GetListMessage()
		return joinNonEmpty("\n", lm.GetTitle(), lm.GetDescription(), lm.GetFooterText()), "text", lm.GetContextInfo().GetStanzaID(), "", "", 0, nil, lm.GetContextInfo().GetMentionedJID()
	case m.GetListResponseMessage() != nil:
		lr := m.GetListResponseMessage()
		return joinNonEmpty("\n", lr.GetTitle(), lr.GetDescription()), "text", lr.GetContextInfo().GetStanzaID(), "", "", 0, nil, lr.GetContextInfo().GetMentionedJID()
	case m.GetTemplateMessage() != nil:
		tm := m.GetTemplateMessage()
		if ht := tm.GetHydratedTemplate(); ht != nil {
			return joinNonEmpty("\n", ht.GetHydratedTitleText(), ht.GetHydratedContentText(), ht.GetHydratedFooterText()), "text", tm.GetContextInfo().GetStanzaID(), "", "", 0, nil, tm.GetContextInfo().GetMentionedJID()
		}
		if ht := tm.GetHydratedFourRowTemplate(); ht != nil {
			return joinNonEmpty("\n", ht.GetHydratedTitleText(), ht.GetHydratedContentText(), ht.GetHydratedFooterText()), "text", tm.GetContextInfo().GetStanzaID(), "", "", 0, nil, tm.GetContextInfo().GetMentionedJID()
		}
		if im := tm.GetInteractiveMessageTemplate(); im != nil {
			return extractInteractiveText(im, tm.GetContextInfo().GetStanzaID(), tm.GetContextInfo().GetMentionedJID())
		}
		return "", "other", tm.GetContextInfo().GetStanzaID(), "", "", 0, nil, tm.GetContextInfo().GetMentionedJID()
	case m.GetTemplateButtonReplyMessage() != nil:
		tr := m.GetTemplateButtonReplyMessage()
		val := strings.TrimSpace(tr.GetSelectedDisplayText())
		if val == "" {
			val = strings.TrimSpace(tr.GetSelectedID())
		}
		return val, "text", tr.GetContextInfo().GetStanzaID(), "", "", 0, nil, tr.GetContextInfo().GetMentionedJID()
	case m.GetInteractiveMessage() != nil:
		im := m.GetInteractiveMessage()
		return extractInteractiveText(im, im.GetContextInfo().GetStanzaID(), im.GetContextInfo().GetMentionedJID())
	case m.GetInteractiveResponseMessage() != nil:
		ir := m.GetInteractiveResponseMessage()
		return strings.TrimSpace(ir.GetBody().GetText()), "text", ir.GetContextInfo().GetStanzaID(), "", "", 0, nil, ir.GetContextInfo().GetMentionedJID()
	case m.GetProductMessage() != nil:
		pm := m.GetProductMessage()
		p := pm.GetProduct()
		var lines []string
		if title := strings.TrimSpace(p.GetTitle()); title != "" {
			lines = append(lines, "Product: "+title)
		}
		if p != nil && p.GetPriceAmount1000() > 0 {
			lines = append(lines, formatMoney1000(p.GetPriceAmount1000(), p.GetCurrencyCode()))
		}
		if desc := strings.TrimSpace(p.GetDescription()); desc != "" {
			lines = append(lines, desc)
		}
		if body := strings.TrimSpace(pm.GetBody()); body != "" {
			lines = append(lines, body)
		}
		if footer := strings.TrimSpace(pm.GetFooter()); footer != "" {
			lines = append(lines, footer)
		}
		return strings.Join(lines, "\n"), "product", pm.GetContextInfo().GetStanzaID(), "", "", 0, nil, pm.GetContextInfo().GetMentionedJID()
	case m.GetOrderMessage() != nil:
		om := m.GetOrderMessage()
		var lines []string
		if title := strings.TrimSpace(om.GetOrderTitle()); title != "" {
			lines = append(lines, "Order: "+title)
		} else {
			lines = append(lines, "Order")
		}
		if om.GetItemCount() > 0 {
			lines = append(lines, fmt.Sprintf("Items: %d", om.GetItemCount()))
		}
		if om.GetTotalAmount1000() > 0 {
			lines = append(lines, "Total: "+formatMoney1000(om.GetTotalAmount1000(), om.GetTotalCurrencyCode()))
		}
		if msgBody := strings.TrimSpace(om.GetMessage()); msgBody != "" {
			lines = append(lines, msgBody)
		}
		return strings.Join(lines, "\n"), "order", om.GetContextInfo().GetStanzaID(), "", "", 0, nil, om.GetContextInfo().GetMentionedJID()
	default:
		return "", "other", "", "", "", 0, nil, nil
	}
}

func joinNonEmpty(sep string, items ...string) string {
	var out []string
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, sep)
}

func formatMoney1000(amount1000 int64, currency string) string {
	val := float64(amount1000) / 1000.0
	cur := strings.TrimSpace(currency)
	if cur != "" {
		return fmt.Sprintf("%s %.2f", cur, val)
	}
	return fmt.Sprintf("%.2f", val)
}

func formatSingleContact(c *waE2E.ContactMessage) string {
	if c == nil {
		return ""
	}
	name := strings.TrimSpace(c.GetDisplayName())
	var phone string
	for _, line := range strings.Split(c.GetVcard(), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(trimmed), "TEL") {
			if idx := strings.Index(trimmed, ":"); idx >= 0 && idx+1 < len(trimmed) {
				phone = strings.TrimSpace(trimmed[idx+1:])
				break
			}
		}
	}
	switch {
	case name != "" && phone != "":
		return fmt.Sprintf("Contact: %s (%s)", name, phone)
	case name != "":
		return "Contact: " + name
	case phone != "":
		return "Contact: " + phone
	default:
		return "Contact"
	}
}

func formatPollCreation(p *waE2E.PollCreationMessage) (text, msgType, replyToID, mediaFilename, mediaMime string, mediaSize int64, downloadable whatsmeow.DownloadableMessage, mentionedJIDs []string) {
	if p == nil {
		return "", "other", "", "", "", 0, nil, nil
	}
	var lines []string
	if name := strings.TrimSpace(p.GetName()); name != "" {
		lines = append(lines, "Poll: "+name)
	} else {
		lines = append(lines, "Poll")
	}
	for _, opt := range p.GetOptions() {
		if optName := strings.TrimSpace(opt.GetOptionName()); optName != "" {
			lines = append(lines, "- "+optName)
		}
	}
	return strings.Join(lines, "\n"), "poll", p.GetContextInfo().GetStanzaID(), "", "", 0, nil, p.GetContextInfo().GetMentionedJID()
}

func formatPollResults(p *waE2E.PollResultSnapshotMessage) (text, msgType, replyToID, mediaFilename, mediaMime string, mediaSize int64, downloadable whatsmeow.DownloadableMessage, mentionedJIDs []string) {
	if p == nil {
		return "", "other", "", "", "", 0, nil, nil
	}
	var lines []string
	if name := strings.TrimSpace(p.GetName()); name != "" {
		lines = append(lines, "Poll results: "+name)
	} else {
		lines = append(lines, "Poll results")
	}
	for _, v := range p.GetPollVotes() {
		if optName := strings.TrimSpace(v.GetOptionName()); optName != "" {
			lines = append(lines, fmt.Sprintf("- %s (%d)", optName, v.GetOptionVoteCount()))
		}
	}
	return strings.Join(lines, "\n"), "poll", p.GetContextInfo().GetStanzaID(), "", "", 0, nil, p.GetContextInfo().GetMentionedJID()
}

func extractInteractiveText(im *waE2E.InteractiveMessage, replyToID string, mentions []string) (text, msgType, rID, mediaFilename, mediaMime string, mediaSize int64, downloadable whatsmeow.DownloadableMessage, mentionedJIDs []string) {
	if im == nil {
		return "", "other", replyToID, "", "", 0, nil, mentions
	}
	if im.GetHeader() != nil {
		if img := im.GetHeader().GetImageMessage(); img != nil {
			body := joinNonEmpty("\n", im.GetHeader().GetTitle(), im.GetHeader().GetSubtitle(), im.GetBody().GetText(), im.GetFooter().GetText(), img.GetCaption())
			return body, "image", replyToID, "", img.GetMimetype(), int64(img.GetFileLength()), img, mentions
		}
		if vid := im.GetHeader().GetVideoMessage(); vid != nil {
			body := joinNonEmpty("\n", im.GetHeader().GetTitle(), im.GetHeader().GetSubtitle(), im.GetBody().GetText(), im.GetFooter().GetText(), vid.GetCaption())
			return body, "video", replyToID, "", vid.GetMimetype(), int64(vid.GetFileLength()), vid, mentions
		}
		if doc := im.GetHeader().GetDocumentMessage(); doc != nil {
			body := joinNonEmpty("\n", im.GetHeader().GetTitle(), im.GetHeader().GetSubtitle(), im.GetBody().GetText(), im.GetFooter().GetText(), doc.GetCaption())
			return body, "document", replyToID, doc.GetFileName(), doc.GetMimetype(), int64(doc.GetFileLength()), doc, mentions
		}
	}
	body := joinNonEmpty("\n", im.GetHeader().GetTitle(), im.GetHeader().GetSubtitle(), im.GetBody().GetText(), im.GetFooter().GetText())
	if body == "" {
		return "", "other", replyToID, "", "", 0, nil, mentions
	}
	return body, "text", replyToID, "", "", 0, nil, mentions
}
