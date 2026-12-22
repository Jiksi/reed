CREATE TABLE IF NOT EXISTS chat_groups (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
  color      TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS chat_group_members (
  group_id TEXT NOT NULL REFERENCES chat_groups(id) ON DELETE CASCADE,
  chat_jid TEXT NOT NULL REFERENCES allowed_chats(jid) ON DELETE CASCADE,
  added_at INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (group_id, chat_jid)
);

CREATE INDEX IF NOT EXISTS idx_chat_group_members_chat ON chat_group_members(chat_jid);

ALTER TABLE api_tokens ADD COLUMN groups_json TEXT NOT NULL DEFAULT '[]';
