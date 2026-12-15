package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// MessageRecord represents a parsed WhatsApp message ready for storage.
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

// SaveMessage inserts a message idempotently (INSERT OR IGNORE) and upserts chat metadata.
func (s *Store) SaveMessage(ctx context.Context, msg MessageRecord) error {
	_, err := s.SaveMessageCounted(ctx, msg)
	return err
}

// SaveMessageCounted inserts a message idempotently and reports whether a new row was inserted.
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

// UpdateMessageText updates the text of an existing message when an edit event arrives.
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

// MessageAnchor holds the key fields needed to request older history via WhatsApp PDO.
type MessageAnchor struct {
	ID        string
	SenderJID string
	Timestamp int64
	IsFromMe  bool
	IsGroup   bool
}

// GetOldestMessageAnchor returns the oldest stored message anchor for chatJID (excluding imported messages).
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

// GetMessageMediaPath returns the local file path, filename, and mimetype for a readable message.
func (s *Store) GetMessageMediaPath(ctx context.Context, chatRef, msgID string, scope Scope) (localPath, filename, mimetype string, err error) {
	chatJID, _, err := s.ResolveChat(ctx, chatRef, scope)
	if err != nil {
		return "", "", "", err
	}
	var lp, fn, mt sql.NullString
	err = s.db.QueryRowContext(ctx, `
		SELECT media_local_path, media_filename, media_mimetype
		FROM readable_messages
		WHERE chat_jid = ? AND id = ?
		LIMIT 1
	`, chatJID, msgID).Scan(&lp, &fn, &mt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", ErrNotFound
	}
	if err != nil {
		return "", "", "", fmt.Errorf("get media path: %w", err)
	}
	if strings.TrimSpace(lp.String) == "" {
		return "", "", "", ErrNotFound
	}
	return lp.String, fn.String, mt.String, nil
}
