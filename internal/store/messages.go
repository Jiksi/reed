package store

import (
	"context"
	"database/sql"
	"fmt"
)

// MessageRecord represents a parsed WhatsApp message ready for storage.
type MessageRecord struct {
	ID         string
	ChatJID    string
	SenderJID  string
	SenderName string
	Timestamp  int64
	Text       string
	MsgType    string
	ReplyToID  string
	IsFromMe   bool
	IsGroup    bool
	ChatName   string
}

// SaveMessage inserts a message idempotently (INSERT OR IGNORE) and upserts chat metadata.
func (s *Store) SaveMessage(ctx context.Context, msg MessageRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save tx: %w", err)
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
		return fmt.Errorf("upsert chat: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO messages (
			id, chat_jid, sender_jid, sender_name, ts, text, msg_type, reply_to_id, is_from_me
		) VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, NULLIF(?, ''), ?)
	`, msg.ID, msg.ChatJID, msg.SenderJID, msg.SenderName, msg.Timestamp, msg.Text, msg.MsgType, msg.ReplyToID, isFromMe); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit save tx: %w", err)
	}
	return nil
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
