-- v2 schema additions (additive & idempotent)

CREATE TABLE IF NOT EXISTS chat_directory (
  jid               TEXT PRIMARY KEY,
  name              TEXT,
  phone             TEXT,
  is_group          INTEGER NOT NULL DEFAULT 0,
  participant_count INTEGER NOT NULL DEFAULT 0,
  last_message_at   INTEGER,
  anchor_msg_id     TEXT,
  anchor_sender_jid TEXT,
  anchor_ts         INTEGER,
  anchor_from_me    INTEGER NOT NULL DEFAULT 0,
  source            TEXT NOT NULL DEFAULT 'unknown',
  updated_at        INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS api_tokens (
  name         TEXT PRIMARY KEY,
  sha256       TEXT NOT NULL,
  chats_json   TEXT NOT NULL DEFAULT '["*"]',
  max_age_days INTEGER NOT NULL DEFAULT 90,
  created_at   INTEGER NOT NULL DEFAULT 0,
  last_used_at INTEGER
);

CREATE TABLE IF NOT EXISTS sync_jobs (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  chat_jid         TEXT NOT NULL,
  status           TEXT NOT NULL,
  requested_chunks INTEGER NOT NULL DEFAULT 0,
  completed_chunks INTEGER NOT NULL DEFAULT 0,
  messages_added   INTEGER NOT NULL DEFAULT 0,
  oldest_ts        INTEGER,
  error_msg        TEXT,
  started_at       INTEGER NOT NULL,
  updated_at       INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sync_jobs_chat ON sync_jobs(chat_jid, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_ts ON audit_log(ts DESC);

CREATE TABLE IF NOT EXISTS group_members (
  group_jid  TEXT NOT NULL,
  member_jid TEXT NOT NULL,
  PRIMARY KEY (group_jid, member_jid)
);
CREATE INDEX IF NOT EXISTS idx_group_members_member ON group_members(member_jid);
