package wa

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"

	"github.com/Jiksi/reed/apps/server/internal/store"
)

type mediaMetaPayload struct {
	URL           string `json:"url,omitempty"`
	DirectPath    string `json:"direct_path,omitempty"`
	MediaKey      string `json:"media_key,omitempty"`
	FileEncSHA256 string `json:"file_enc_sha256,omitempty"`
	FileSHA256    string `json:"file_sha256,omitempty"`
	FileLength    uint64 `json:"file_length,omitempty"`
	Mimetype      string `json:"mimetype,omitempty"`
	MediaType     string `json:"media_type,omitempty"`
}

func extractMediaMeta(msgType string, msg whatsmeow.DownloadableMessage) string {
	if msg == nil {
		return ""
	}
	var p mediaMetaPayload
	p.MediaType = msgType

	switch v := msg.(type) {
	case *waE2E.ImageMessage:
		p.URL = v.GetURL()
		p.DirectPath = v.GetDirectPath()
		p.MediaKey = base64.StdEncoding.EncodeToString(v.GetMediaKey())
		p.FileEncSHA256 = base64.StdEncoding.EncodeToString(v.GetFileEncSHA256())
		p.FileSHA256 = base64.StdEncoding.EncodeToString(v.GetFileSHA256())
		p.FileLength = v.GetFileLength()
		p.Mimetype = v.GetMimetype()
	case *waE2E.VideoMessage:
		p.URL = v.GetURL()
		p.DirectPath = v.GetDirectPath()
		p.MediaKey = base64.StdEncoding.EncodeToString(v.GetMediaKey())
		p.FileEncSHA256 = base64.StdEncoding.EncodeToString(v.GetFileEncSHA256())
		p.FileSHA256 = base64.StdEncoding.EncodeToString(v.GetFileSHA256())
		p.FileLength = v.GetFileLength()
		p.Mimetype = v.GetMimetype()
	case *waE2E.AudioMessage:
		p.URL = v.GetURL()
		p.DirectPath = v.GetDirectPath()
		p.MediaKey = base64.StdEncoding.EncodeToString(v.GetMediaKey())
		p.FileEncSHA256 = base64.StdEncoding.EncodeToString(v.GetFileEncSHA256())
		p.FileSHA256 = base64.StdEncoding.EncodeToString(v.GetFileSHA256())
		p.FileLength = v.GetFileLength()
		p.Mimetype = v.GetMimetype()
	case *waE2E.DocumentMessage:
		p.URL = v.GetURL()
		p.DirectPath = v.GetDirectPath()
		p.MediaKey = base64.StdEncoding.EncodeToString(v.GetMediaKey())
		p.FileEncSHA256 = base64.StdEncoding.EncodeToString(v.GetFileEncSHA256())
		p.FileSHA256 = base64.StdEncoding.EncodeToString(v.GetFileSHA256())
		p.FileLength = v.GetFileLength()
		p.Mimetype = v.GetMimetype()
	case *waE2E.StickerMessage:
		p.URL = v.GetURL()
		p.DirectPath = v.GetDirectPath()
		p.MediaKey = base64.StdEncoding.EncodeToString(v.GetMediaKey())
		p.FileEncSHA256 = base64.StdEncoding.EncodeToString(v.GetFileEncSHA256())
		p.FileSHA256 = base64.StdEncoding.EncodeToString(v.GetFileSHA256())
		p.FileLength = v.GetFileLength()
		p.Mimetype = v.GetMimetype()
	default:
		return ""
	}

	if p.DirectPath == "" && p.URL == "" {
		return ""
	}
	b, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	return string(b)
}

func parseDownloadableFromMeta(msgType, raw string) (whatsmeow.DownloadableMessage, error) {
	var p mediaMetaPayload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, err
	}
	mediaKey, err := base64.StdEncoding.DecodeString(p.MediaKey)
	if err != nil || len(mediaKey) == 0 {
		return nil, fmt.Errorf("invalid media_key")
	}
	encSHA, _ := base64.StdEncoding.DecodeString(p.FileEncSHA256)
	fileSHA, _ := base64.StdEncoding.DecodeString(p.FileSHA256)
	kind := p.MediaType
	if kind == "" {
		kind = msgType
	}

	switch kind {
	case "image":
		return &waE2E.ImageMessage{
			URL:           proto.String(p.URL),
			DirectPath:    proto.String(p.DirectPath),
			MediaKey:      mediaKey,
			FileEncSHA256: encSHA,
			FileSHA256:    fileSHA,
			FileLength:    proto.Uint64(p.FileLength),
			Mimetype:      proto.String(p.Mimetype),
		}, nil
	case "video":
		return &waE2E.VideoMessage{
			URL:           proto.String(p.URL),
			DirectPath:    proto.String(p.DirectPath),
			MediaKey:      mediaKey,
			FileEncSHA256: encSHA,
			FileSHA256:    fileSHA,
			FileLength:    proto.Uint64(p.FileLength),
			Mimetype:      proto.String(p.Mimetype),
		}, nil
	case "audio":
		return &waE2E.AudioMessage{
			URL:           proto.String(p.URL),
			DirectPath:    proto.String(p.DirectPath),
			MediaKey:      mediaKey,
			FileEncSHA256: encSHA,
			FileSHA256:    fileSHA,
			FileLength:    proto.Uint64(p.FileLength),
			Mimetype:      proto.String(p.Mimetype),
		}, nil
	case "document":
		return &waE2E.DocumentMessage{
			URL:           proto.String(p.URL),
			DirectPath:    proto.String(p.DirectPath),
			MediaKey:      mediaKey,
			FileEncSHA256: encSHA,
			FileSHA256:    fileSHA,
			FileLength:    proto.Uint64(p.FileLength),
			Mimetype:      proto.String(p.Mimetype),
		}, nil
	case "sticker":
		return &waE2E.StickerMessage{
			URL:           proto.String(p.URL),
			DirectPath:    proto.String(p.DirectPath),
			MediaKey:      mediaKey,
			FileEncSHA256: encSHA,
			FileSHA256:    fileSHA,
			FileLength:    proto.Uint64(p.FileLength),
			Mimetype:      proto.String(p.Mimetype),
		}, nil
	default:
		return nil, fmt.Errorf("unsupported media type %q", kind)
	}
}

var mediaBackfillRunning atomic.Bool

// StartMediaBackfill enables download_media on all whitelisted chats and launches a background
// worker to download missing media from WhatsApp CDN into MediaStore, skipping expired items.
func (m *Manager) StartMediaBackfill(ctx context.Context, accountID string) (int64, int, error) {
	if m == nil || m.cfg.Store == nil {
		return 0, 0, fmt.Errorf("store not initialized")
	}
	if m.cfg.MediaStore == nil {
		return 0, 0, fmt.Errorf("media store not initialized")
	}

	enabledChats, err := m.cfg.Store.EnableDownloadMediaForAllWhitelisted(ctx, accountID)
	if err != nil {
		return 0, 0, err
	}

	pending, err := m.cfg.Store.ListMissingMediaMessages(ctx, accountID, 500)
	if err != nil {
		return enabledChats, 0, err
	}
	if len(pending) == 0 {
		return enabledChats, 0, nil
	}
	if !mediaBackfillRunning.CompareAndSwap(false, true) {
		return enabledChats, len(pending), nil
	}

	go func(items []store.MissingMediaMessage, targetAccount string) {
		defer mediaBackfillRunning.Store(false)
		bgCtx := context.Background()

		settings, sErr := m.cfg.Store.GetAppSettings(bgCtx)
		maxBytes := int64(20 * 1024 * 1024)
		if sErr == nil && settings.MediaMaxMB > 0 {
			maxBytes = int64(settings.MediaMaxMB) * 1024 * 1024
		}

		downloaded := 0
		skipped := 0
		for _, item := range items {
			if !m.cfg.MediaStore.AllowsMsgType(item.MsgType) {
				skipped++
				continue
			}
			if item.MediaSize > 0 && item.MediaSize > maxBytes {
				skipped++
				continue
			}
			svc := m.ServiceFor(item.AccountID)
			if svc == nil || !svc.IsConnected() {
				skipped++
				continue
			}
			dlMsg, pErr := parseDownloadableFromMeta(item.MsgType, item.MediaMeta)
			if pErr != nil {
				skipped++
				continue
			}
			savedRef, dlSize, dlErr := downloadAndSaveMedia(
				bgCtx, svc, m.cfg.MediaStore,
				item.ChatJID, item.ID, item.MediaFilename, item.MediaMimetype, maxBytes, dlMsg,
			)
			if dlErr != nil || savedRef == "" {
				if dlErr != nil {
					m.cfg.Logger.Debug("media backfill skipped", "msg_id", item.ID, "err", dlErr)
				}
				skipped++
				continue
			}
			if upErr := m.cfg.Store.UpdateMessageMediaForAccount(bgCtx, item.AccountID, item.ChatJID, item.ID, savedRef, dlSize); upErr != nil {
				m.cfg.Logger.Warn("media backfill db update failed", "msg_id", item.ID, "err", upErr)
				skipped++
				continue
			}
			downloaded++
		}

		if m.cfg.Hub != nil {
			m.cfg.Hub.Publish("media_backfill", map[string]any{
				"account_id": strings.TrimSpace(targetAccount),
				"downloaded": downloaded,
				"skipped":    skipped,
				"total":      len(items),
			})
		}
	}(pending, accountID)

	return enabledChats, len(pending), nil
}
