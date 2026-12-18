ALTER TABLE chat_directory ADD COLUMN gap_cursor_msg_id TEXT;
ALTER TABLE chat_directory ADD COLUMN gap_cursor_sender_jid TEXT;
ALTER TABLE chat_directory ADD COLUMN gap_cursor_ts INTEGER NOT NULL DEFAULT 0;
ALTER TABLE chat_directory ADD COLUMN gap_cursor_from_me INTEGER NOT NULL DEFAULT 0;
ALTER TABLE chat_directory ADD COLUMN gap_target_ts INTEGER NOT NULL DEFAULT 0;
ALTER TABLE chat_directory ADD COLUMN gap_synced_anchor_id TEXT;

CREATE INDEX IF NOT EXISTS idx_chat_dir_phone ON chat_directory(phone);
