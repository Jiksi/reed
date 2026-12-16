package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type MessageRecord struct {
	ID             string
	ChatJID        string
	SenderJID      string
	SenderName     string
	Timestamp      int64
	Text           string
	MsgType        string
	ReplyToID      string
	IsFromMe       bool
	IsGroup        bool
	ChatName       string
	MediaFilename  string
	MediaMimetype  string
	MediaSize      int64
	MediaLocalPath string
	URLs           string
}

func (s *Store) SaveMessage(ctx context.Context, msg MessageRecord) error {
	_, err := s.SaveMessageCounted(ctx, msg)
	return err
}

func (s *Store) SaveMessageCounted(ctx context.Context, msg MessageRecord) (bool, error) {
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

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO chats (jid, name, is_group, last_message_at)
		VALUES (?, NULLIF(?, ''), ?, ?)
		ON CONFLICT(jid) DO UPDATE SET
			name = COALESCE(NULLIF(excluded.name, ''), chats.name),
			is_group = excluded.is_group,
			last_message_at = MAX(COALESCE(chats.last_message_at, 0), excluded.last_message_at)
	`, msg.ChatJID, msg.ChatName, isGroup, msg.Timestamp); err != nil {
		return false, fmt.Errorf("upsert chat: %w", err)
	}

	var mediaSize any
	if msg.MediaSize > 0 {
		mediaSize = msg.MediaSize
	}

	res, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO messages (
			id, chat_jid, sender_jid, sender_name, ts, text, msg_type, reply_to_id, is_from_me,
			media_filename, media_mimetype, media_size, media_local_path, urls
		) VALUES (
			?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, NULLIF(?, ''), ?,
			NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''), NULLIF(?, '')
		)
	`, msg.ID, msg.ChatJID, msg.SenderJID, msg.SenderName, msg.Timestamp, msg.Text, msg.MsgType, msg.ReplyToID, isFromMe,
		msg.MediaFilename, msg.MediaMimetype, mediaSize, msg.MediaLocalPath, msg.URLs)
	if err != nil {
		return false, fmt.Errorf("insert message: %w", err)
	}
	affected, _ := res.RowsAffected()

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit save tx: %w", err)
	}
	return affected > 0, nil
}

func (s *Store) UpdateMessageText(ctx context.Context, chatJID, msgID, newText string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE messages SET text = ? WHERE id = ? AND chat_jid = ?`,
		newText, msgID, chatJID,
	)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("update edited message: %w", err)
	}
	return nil
}

type MessageAnchor struct {
	ID        string
	SenderJID string
	Timestamp int64
	IsFromMe  bool
	IsGroup   bool
}

func (s *Store) GetOldestMessageAnchor(ctx context.Context, chatJID string) (MessageAnchor, bool, error) {
	var a MessageAnchor
	var fromMe int
	var senderJID sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, sender_jid, ts, is_from_me
		FROM messages
		WHERE chat_jid = ? AND id NOT LIKE 'import-%'
		ORDER BY ts ASC, rowid ASC
		LIMIT 1
	`, chatJID).Scan(&a.ID, &senderJID, &a.Timestamp, &fromMe)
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
	chatJID, chatLabel, err := s.ResolveChat(ctx, chatRef, scope)
	if err != nil {
		return MessageMediaInfo{}, err
	}

	args := []any{chatJID, msgID}
	where := `chat_jid = ? AND id = ?`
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
	var lp sql.NullString
	err = s.db.QueryRowContext(ctx,
		`SELECT media_local_path FROM messages WHERE chat_jid = ? AND id = ? LIMIT 1`,
		chatJID, msgID,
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
	if strings.TrimSpace(storageRef) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE messages
		SET media_local_path = ?,
		    media_size = CASE WHEN ? > 0 THEN ? ELSE media_size END
		WHERE chat_jid = ? AND id = ?
	`, storageRef, mediaSize, mediaSize, chatJID, msgID)
	if err != nil {
		return fmt.Errorf("update message media: %w", err)
	}
	return nil
}
