package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type MessageReaction struct {
	SenderJID string `json:"sender_jid,omitempty"`
	Sender    string `json:"sender"`
	Emoji     string `json:"emoji"`
}

type MessageRecord struct {
	AccountID       string
	ID              string
	ChatJID         string
	SenderJID       string
	SenderName      string
	Timestamp       int64
	Text            string
	MsgType         string
	ReplyToID       string
	IsFromMe        bool
	IsGroup         bool
	ChatName        string
	MediaFilename   string
	MediaMimetype   string
	MediaSize       int64
	MediaLocalPath  string
	MediaMeta       string
	URLs            string
	EditedAt        int64
	IsPinned        bool
	Reactions       string
	IsForwarded     bool
	ForwardingScore int
}

func (s *Store) SaveMessage(ctx context.Context, msg MessageRecord) error {
	_, err := s.SaveMessageCounted(ctx, msg)
	return err
}

func (s *Store) SaveMessageCounted(ctx context.Context, msg MessageRecord) (bool, error) {
	accountID := NormalizeAccountID(msg.AccountID)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin save tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	isFromMe := 0
	if msg.IsFromMe {
		isFromMe = 1
	}
	isGroup := 0
	if msg.IsGroup {
		isGroup = 1
	}
	isPinned := 0
	if msg.IsPinned {
		isPinned = 1
	}
	isForwarded := 0
	if msg.IsForwarded || msg.ForwardingScore > 0 {
		isForwarded = 1
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO chats (account_id, jid, name, is_group, last_message_at)
		VALUES (?, ?, NULLIF(?, ''), ?, ?)
		ON CONFLICT(account_id, jid) DO UPDATE SET
			name = COALESCE(NULLIF(excluded.name, ''), chats.name),
			is_group = excluded.is_group,
			last_message_at = MAX(COALESCE(chats.last_message_at, 0), excluded.last_message_at)
	`, accountID, msg.ChatJID, msg.ChatName, isGroup, msg.Timestamp); err != nil {
		return false, fmt.Errorf("upsert chat: %w", err)
	}

	var mediaSize any
	if msg.MediaSize > 0 {
		mediaSize = msg.MediaSize
	}

	res, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO messages (
			account_id, id, chat_jid, sender_jid, sender_name, ts, text, msg_type, reply_to_id, is_from_me,
			media_filename, media_mimetype, media_size, media_local_path, media_meta, urls,
			edited_at, is_pinned, reactions, is_forwarded, forwarding_score
		) VALUES (
			?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, NULLIF(?, ''), ?,
			NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''),
			?, ?, NULLIF(?, ''), ?, ?
		)
	`, accountID, msg.ID, msg.ChatJID, msg.SenderJID, msg.SenderName, msg.Timestamp, msg.Text, msg.MsgType, msg.ReplyToID, isFromMe,
		msg.MediaFilename, msg.MediaMimetype, mediaSize, msg.MediaLocalPath, msg.MediaMeta, msg.URLs,
		msg.EditedAt, isPinned, msg.Reactions, isForwarded, msg.ForwardingScore)
	if err != nil {
		return false, fmt.Errorf("insert message: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 && strings.TrimSpace(msg.MediaMeta) != "" {
		_, _ = tx.ExecContext(ctx, `
			UPDATE messages
			SET media_meta = COALESCE(NULLIF(media_meta, ''), ?)
			WHERE account_id = ? AND chat_jid = ? AND id = ?
		`, msg.MediaMeta, accountID, msg.ChatJID, msg.ID)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit save tx: %w", err)
	}
	return affected > 0, nil
}

func (s *Store) UpdateMessageText(ctx context.Context, chatJID, msgID, newText string) error {
	_, err := s.UpdateMessageEditForAccount(ctx, DefaultAccountID, chatJID, msgID, newText, "", 0)
	return err
}

func (s *Store) UpdateMessageEdit(ctx context.Context, chatJID, msgID, newText, urlsJSON string, editedAt int64) (bool, error) {
	return s.UpdateMessageEditForAccount(ctx, DefaultAccountID, chatJID, msgID, newText, urlsJSON, editedAt)
}

func (s *Store) UpdateMessageEditForAccount(ctx context.Context, accountID, chatJID, msgID, newText, urlsJSON string, editedAt int64) (bool, error) {
	accountID = NormalizeAccountID(accountID)
	res, err := s.db.ExecContext(ctx, `
		UPDATE messages
		SET text = ?,
		    urls = CASE WHEN ? != '' THEN ? ELSE NULLIF(urls, '') END,
		    edited_at = CASE WHEN ? > 0 THEN ? ELSE edited_at END
		WHERE account_id = ? AND id = ? AND chat_jid = ?
	`, newText, urlsJSON, urlsJSON, editedAt, editedAt, accountID, msgID, chatJID)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("update edited message: %w", err)
	}
	if res == nil {
		return false, nil
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (s *Store) SetMessagePinned(ctx context.Context, chatJID, msgID string, pinned bool) (bool, error) {
	return s.SetMessagePinnedForAccount(ctx, DefaultAccountID, chatJID, msgID, pinned)
}

func (s *Store) SetMessagePinnedForAccount(ctx context.Context, accountID, chatJID, msgID string, pinned bool) (bool, error) {
	accountID = NormalizeAccountID(accountID)
	val := 0
	if pinned {
		val = 1
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE messages SET is_pinned = ? WHERE account_id = ? AND id = ? AND chat_jid = ?`,
		val, accountID, msgID, chatJID,
	)
	if err != nil {
		return false, fmt.Errorf("set message pinned: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (s *Store) GetMessagePreview(ctx context.Context, chatJID, msgID string) string {
	return s.GetMessagePreviewForAccount(ctx, DefaultAccountID, chatJID, msgID)
}

func (s *Store) GetMessagePreviewForAccount(ctx context.Context, accountID, chatJID, msgID string) string {
	accountID = NormalizeAccountID(accountID)
	if strings.TrimSpace(chatJID) == "" || strings.TrimSpace(msgID) == "" {
		return ""
	}
	var text, msgType, filename string
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(text, ''), msg_type, COALESCE(media_filename, '') FROM messages WHERE account_id = ? AND chat_jid = ? AND id = ? LIMIT 1`,
		accountID, chatJID, msgID,
	).Scan(&text, &msgType, &filename)
	if err != nil {
		return ""
	}
	collapsed := strings.Join(strings.Fields(text), " ")
	if collapsed != "" {
		runes := []rune(collapsed)
		if len(runes) > 120 {
			return string(runes[:120]) + "…"
		}
		return collapsed
	}
	if filename != "" {
		return fmt.Sprintf("[%s: %s]", msgType, filename)
	}
	if msgType != "" && msgType != "text" && msgType != "other" {
		return fmt.Sprintf("[%s]", msgType)
	}
	return ""
}

func (s *Store) UpdateMessageReaction(ctx context.Context, chatJID, msgID, senderJID, senderName, emoji string) error {
	return s.UpdateMessageReactionForAccount(ctx, DefaultAccountID, chatJID, msgID, senderJID, senderName, emoji)
}

func (s *Store) UpdateMessageReactionForAccount(ctx context.Context, accountID, chatJID, msgID, senderJID, senderName, emoji string) error {
	accountID = NormalizeAccountID(accountID)
	if strings.TrimSpace(chatJID) == "" || strings.TrimSpace(msgID) == "" {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin reaction tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var raw sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(reactions, '') FROM messages WHERE account_id = ? AND chat_jid = ? AND id = ? LIMIT 1`,
		accountID, chatJID, msgID,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("query message reactions: %w", err)
	}

	var existing []MessageReaction
	if strings.TrimSpace(raw.String) != "" {
		_ = json.Unmarshal([]byte(raw.String), &existing)
	}

	filtered := make([]MessageReaction, 0, len(existing)+1)
	for _, r := range existing {
		if senderJID != "" && r.SenderJID == senderJID {
			continue
		}
		if senderJID == "" && senderName != "" && strings.EqualFold(r.Sender, senderName) {
			continue
		}
		filtered = append(filtered, r)
	}

	cleanEmoji := strings.TrimSpace(emoji)
	if cleanEmoji != "" {
		displaySender := strings.TrimSpace(senderName)
		if displaySender == "" {
			displaySender = senderJID
		}
		filtered = append(filtered, MessageReaction{
			SenderJID: senderJID,
			Sender:    displaySender,
			Emoji:     cleanEmoji,
		})
	}

	var encoded string
	if len(filtered) > 0 {
		b, mErr := json.Marshal(filtered)
		if mErr != nil {
			return fmt.Errorf("marshal reactions: %w", mErr)
		}
		encoded = string(b)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE messages SET reactions = NULLIF(?, '') WHERE account_id = ? AND chat_jid = ? AND id = ?`,
		encoded, accountID, chatJID, msgID,
	); err != nil {
		return fmt.Errorf("update message reactions: %w", err)
	}
	return tx.Commit()
}

type MessageAnchor struct {
	ID        string
	SenderJID string
	Timestamp int64
	IsFromMe  bool
	IsGroup   bool
}

func (s *Store) GetOldestMessageAnchor(ctx context.Context, chatJID string) (MessageAnchor, bool, error) {
	return s.GetOldestMessageAnchorForAccount(ctx, DefaultAccountID, chatJID)
}

func (s *Store) GetOldestMessageAnchorForAccount(ctx context.Context, accountID, chatJID string) (MessageAnchor, bool, error) {
	accountID = NormalizeAccountID(accountID)
	var a MessageAnchor
	var fromMe int
	var senderJID sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, sender_jid, ts, is_from_me
		FROM messages
		WHERE account_id = ? AND chat_jid = ? AND id NOT LIKE 'import-%'
		ORDER BY ts ASC, rowid ASC
		LIMIT 1
	`, accountID, chatJID).Scan(&a.ID, &senderJID, &a.Timestamp, &fromMe)
	if errors.Is(err, sql.ErrNoRows) {
		return a, false, nil
	}
	if err != nil {
		return a, false, fmt.Errorf("get oldest anchor: %w", err)
	}
	a.SenderJID = senderJID.String
	a.IsFromMe = fromMe != 0
	a.IsGroup = strings.HasSuffix(chatJID, "@g.us")
	return a, true, nil
}

type MessageMediaInfo struct {
	AccountID  string
	Account    string
	MessageID  string
	ChatJID    string
	ChatLabel  string
	MsgType    string
	Timestamp  int64
	StorageRef string
	Filename   string
	Mimetype   string
	Size       int64
}

func (s *Store) GetMessageMedia(ctx context.Context, chatRef, msgID string, scope Scope) (MessageMediaInfo, error) {
	return s.GetMessageMediaWithAccount(ctx, "", chatRef, msgID, scope)
}

func (s *Store) GetMessageMediaWithAccount(ctx context.Context, accountRef, chatRef, msgID string, scope Scope) (MessageMediaInfo, error) {
	accountID, accountName, chatJID, chatLabel, err := s.ResolveChatAccount(ctx, accountRef, chatRef, scope)
	if err != nil {
		return MessageMediaInfo{}, err
	}

	args := []any{accountID, chatJID, msgID}
	where := `account_id = ? AND chat_jid = ? AND id = ?`
	if minTS := scope.minTimestamp(time.Now()); minTS != nil {
		where += ` AND ts >= ?`
		args = append(args, *minTS)
	}

	var info MessageMediaInfo
	var lp, fn, mt sql.NullString
	var sz sql.NullInt64
	err = s.db.QueryRowContext(ctx, `
		SELECT id, msg_type, ts, media_local_path, media_filename, media_mimetype, COALESCE(media_size, 0)
		FROM readable_messages
		WHERE `+where+`
		LIMIT 1
	`, args...).Scan(&info.MessageID, &info.MsgType, &info.Timestamp, &lp, &fn, &mt, &sz)
	if errors.Is(err, sql.ErrNoRows) {
		return MessageMediaInfo{}, ErrNotFound
	}
	if err != nil {
		return MessageMediaInfo{}, fmt.Errorf("get message media: %w", err)
	}
	if strings.TrimSpace(lp.String) == "" {
		return MessageMediaInfo{}, ErrNotFound
	}
	info.AccountID = accountID
	info.Account = accountName
	info.ChatJID = chatJID
	info.ChatLabel = chatLabel
	info.StorageRef = strings.TrimSpace(lp.String)
	info.Filename = fn.String
	info.Mimetype = mt.String
	info.Size = sz.Int64
	return info, nil
}

func (s *Store) GetMessageMediaPath(ctx context.Context, chatRef, msgID string, scope Scope) (localPath, filename, mimetype string, err error) {
	info, err := s.GetMessageMedia(ctx, chatRef, msgID, scope)
	if err != nil {
		return "", "", "", err
	}
	return info.StorageRef, info.Filename, info.Mimetype, nil
}

func (s *Store) CheckMessageMediaStatus(ctx context.Context, chatJID, msgID string) (exists bool, hasMedia bool, err error) {
	return s.CheckMessageMediaStatusForAccount(ctx, DefaultAccountID, chatJID, msgID)
}

func (s *Store) CheckMessageMediaStatusForAccount(ctx context.Context, accountID, chatJID, msgID string) (exists bool, hasMedia bool, err error) {
	accountID = NormalizeAccountID(accountID)
	var lp sql.NullString
	err = s.db.QueryRowContext(ctx,
		`SELECT media_local_path FROM messages WHERE account_id = ? AND chat_jid = ? AND id = ? LIMIT 1`,
		accountID, chatJID, msgID,
	).Scan(&lp)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("check message media status: %w", err)
	}
	return true, strings.TrimSpace(lp.String) != "", nil
}

func (s *Store) UpdateMessageMedia(ctx context.Context, chatJID, msgID, storageRef string, mediaSize int64) error {
	return s.UpdateMessageMediaForAccount(ctx, DefaultAccountID, chatJID, msgID, storageRef, mediaSize)
}

func (s *Store) UpdateMessageMediaForAccount(ctx context.Context, accountID, chatJID, msgID, storageRef string, mediaSize int64) error {
	accountID = NormalizeAccountID(accountID)
	if strings.TrimSpace(storageRef) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE messages
		SET media_local_path = ?,
		    media_size = CASE WHEN ? > 0 THEN ? ELSE media_size END
		WHERE account_id = ? AND chat_jid = ? AND id = ?
	`, storageRef, mediaSize, mediaSize, accountID, chatJID, msgID)
	if err != nil {
		return fmt.Errorf("update message media: %w", err)
	}
	return nil
}

type MissingMediaMessage struct {
	AccountID     string
	ID            string
	ChatJID       string
	MsgType       string
	MediaFilename string
	MediaMimetype string
	MediaSize     int64
	MediaMeta     string
}

// EnableDownloadMediaForAllWhitelisted enables download_media on all whitelisted chats
// (optionally scoped to a single account) and returns the number of rows updated.
func (s *Store) EnableDownloadMediaForAllWhitelisted(ctx context.Context, accountID string) (int64, error) {
	acc := strings.TrimSpace(accountID)
	var (
		res sql.Result
		err error
	)
	if acc != "" && !strings.EqualFold(acc, "all") {
		res, err = s.db.ExecContext(ctx, `
			UPDATE allowed_chats
			SET download_media = 1
			WHERE account_id = ? AND COALESCE(download_media, 0) = 0
		`, NormalizeAccountID(acc))
	} else {
		res, err = s.db.ExecContext(ctx, `
			UPDATE allowed_chats
			SET download_media = 1
			WHERE COALESCE(download_media, 0) = 0
		`)
	}
	if err != nil {
		return 0, fmt.Errorf("enable download_media for whitelisted chats: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ListMissingMediaMessages returns whitelisted media messages that do not yet have a stored
// media_local_path and have saved media_meta pointer metadata for CDN download.
func (s *Store) ListMissingMediaMessages(ctx context.Context, accountID string, limit int) ([]MissingMediaMessage, error) {
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	where := []string{
		`m.msg_type IN ('image', 'video', 'audio', 'document', 'sticker')`,
		`COALESCE(m.media_local_path, '') = ''`,
		`COALESCE(m.media_meta, '') != ''`,
	}
	var args []any
	if acc := strings.TrimSpace(accountID); acc != "" && !strings.EqualFold(acc, "all") {
		where = append(where, `m.account_id = ?`)
		args = append(args, NormalizeAccountID(acc))
	}
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, `
		SELECT m.account_id, m.id, m.chat_jid, m.msg_type,
		       COALESCE(m.media_filename, ''), COALESCE(m.media_mimetype, ''),
		       COALESCE(m.media_size, 0), COALESCE(m.media_meta, '')
		FROM messages m
		JOIN allowed_chats a ON a.account_id = m.account_id AND a.jid = m.chat_jid
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY m.ts DESC
		LIMIT ?
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("list missing media messages: %w", err)
	}
	defer rows.Close()

	var out []MissingMediaMessage
	for rows.Next() {
		var item MissingMediaMessage
		if err := rows.Scan(
			&item.AccountID, &item.ID, &item.ChatJID, &item.MsgType,
			&item.MediaFilename, &item.MediaMimetype, &item.MediaSize, &item.MediaMeta,
		); err != nil {
			return nil, fmt.Errorf("scan missing media message: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
