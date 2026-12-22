-- migrate:no-tx
PRAGMA foreign_keys = OFF;
--> statement-breakpoint
BEGIN IMMEDIATE;

CREATE TABLE IF NOT EXISTS accounts (
  id           TEXT PRIMARY KEY,
  name         TEXT NOT NULL UNIQUE COLLATE NOCASE,
  color        TEXT NOT NULL DEFAULT '',
  phone        TEXT NOT NULL DEFAULT '',
  push_name    TEXT NOT NULL DEFAULT '',
  session_path TEXT NOT NULL DEFAULT '',
  paused       INTEGER NOT NULL DEFAULT 0,
  created_at   INTEGER NOT NULL DEFAULT 0,
  updated_at   INTEGER NOT NULL DEFAULT 0
);

INSERT OR IGNORE INTO accounts (id, name, color, phone, push_name, session_path, paused, created_at, updated_at)
VALUES ('default', 'Default', 'emerald', '', '', '', 0, CAST(strftime('%s','now') AS INTEGER), CAST(strftime('%s','now') AS INTEGER));

DROP VIEW IF EXISTS readable_messages;
DROP TRIGGER IF EXISTS messages_ai;
DROP TRIGGER IF EXISTS messages_ad;
DROP TRIGGER IF EXISTS messages_au;
DROP TRIGGER IF EXISTS messages_stats_ai;
DROP TRIGGER IF EXISTS messages_stats_ad;

CREATE TABLE chats_new (
  account_id      TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  jid             TEXT NOT NULL,
  name            TEXT,
  is_group        INTEGER NOT NULL DEFAULT 0,
  last_message_at INTEGER,
  PRIMARY KEY (account_id, jid)
);
INSERT INTO chats_new (account_id, jid, name, is_group, last_message_at)
SELECT 'default', jid, name, is_group, last_message_at FROM chats;
DROP TABLE chats;
ALTER TABLE chats_new RENAME TO chats;

CREATE TABLE allowed_chats_new (
  account_id             TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  jid                    TEXT NOT NULL,
  label                  TEXT NOT NULL,
  max_age_days           INTEGER NOT NULL DEFAULT 0,
  download_media         INTEGER NOT NULL DEFAULT 0,
  auto_whitelist_members INTEGER NOT NULL DEFAULT 0,
  added_at               INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (account_id, jid),
  UNIQUE (account_id, label)
);
INSERT INTO allowed_chats_new (account_id, jid, label, max_age_days, download_media, auto_whitelist_members, added_at)
SELECT 'default', jid, label, max_age_days, download_media, auto_whitelist_members, added_at FROM allowed_chats;
DROP TABLE allowed_chats;
ALTER TABLE allowed_chats_new RENAME TO allowed_chats;

CREATE TABLE messages_new (
  account_id       TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  id               TEXT NOT NULL,
  chat_jid         TEXT NOT NULL,
  sender_jid       TEXT,
  sender_name      TEXT,
  ts               INTEGER NOT NULL,
  text             TEXT,
  msg_type         TEXT NOT NULL,
  reply_to_id      TEXT,
  is_from_me       INTEGER NOT NULL DEFAULT 0,
  media_filename   TEXT,
  media_mimetype   TEXT,
  media_size       INTEGER,
  media_local_path TEXT,
  urls             TEXT,
  edited_at        INTEGER NOT NULL DEFAULT 0,
  is_pinned        INTEGER NOT NULL DEFAULT 0,
  reactions        TEXT,
  is_forwarded     INTEGER NOT NULL DEFAULT 0,
  forwarding_score INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (account_id, id, chat_jid)
);
INSERT INTO messages_new (
  account_id, id, chat_jid, sender_jid, sender_name, ts, text, msg_type, reply_to_id, is_from_me,
  media_filename, media_mimetype, media_size, media_local_path, urls,
  edited_at, is_pinned, reactions, is_forwarded, forwarding_score
)
SELECT
  'default', id, chat_jid, sender_jid, sender_name, ts, text, msg_type, reply_to_id, is_from_me,
  media_filename, media_mimetype, media_size, media_local_path, urls,
  edited_at, is_pinned, reactions, is_forwarded, forwarding_score
FROM messages;
DROP TABLE messages;
ALTER TABLE messages_new RENAME TO messages;

CREATE INDEX IF NOT EXISTS idx_msg_chat_ts ON messages(account_id, chat_jid, ts DESC);
CREATE INDEX IF NOT EXISTS idx_msg_ts ON messages(ts DESC);
CREATE INDEX IF NOT EXISTS idx_msg_chat_type_ts ON messages(account_id, chat_jid, msg_type, ts DESC);

CREATE TABLE chat_directory_new (
  account_id            TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  jid                   TEXT NOT NULL,
  name                  TEXT,
  phone                 TEXT,
  is_group              INTEGER NOT NULL DEFAULT 0,
  participant_count     INTEGER NOT NULL DEFAULT 0,
  last_message_at       INTEGER,
  anchor_msg_id         TEXT,
  anchor_sender_jid     TEXT,
  anchor_ts             INTEGER,
  anchor_from_me        INTEGER NOT NULL DEFAULT 0,
  source                TEXT NOT NULL DEFAULT 'unknown',
  updated_at            INTEGER NOT NULL DEFAULT 0,
  gap_cursor_msg_id     TEXT,
  gap_cursor_sender_jid TEXT,
  gap_cursor_ts         INTEGER NOT NULL DEFAULT 0,
  gap_cursor_from_me    INTEGER NOT NULL DEFAULT 0,
  gap_target_ts         INTEGER NOT NULL DEFAULT 0,
  gap_synced_anchor_id  TEXT,
  PRIMARY KEY (account_id, jid)
);
INSERT INTO chat_directory_new (
  account_id, jid, name, phone, is_group, participant_count, last_message_at,
  anchor_msg_id, anchor_sender_jid, anchor_ts, anchor_from_me, source, updated_at,
  gap_cursor_msg_id, gap_cursor_sender_jid, gap_cursor_ts, gap_cursor_from_me, gap_target_ts, gap_synced_anchor_id
)
SELECT
  'default', jid, name, phone, is_group, participant_count, last_message_at,
  anchor_msg_id, anchor_sender_jid, anchor_ts, anchor_from_me, source, updated_at,
  gap_cursor_msg_id, gap_cursor_sender_jid, gap_cursor_ts, gap_cursor_from_me, gap_target_ts, gap_synced_anchor_id
FROM chat_directory;
DROP TABLE chat_directory;
ALTER TABLE chat_directory_new RENAME TO chat_directory;
CREATE INDEX IF NOT EXISTS idx_chat_dir_phone ON chat_directory(account_id, phone);

CREATE TABLE chat_msg_stats_new (
  account_id TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  chat_jid   TEXT NOT NULL,
  msg_count  INTEGER NOT NULL DEFAULT 0,
  min_ts     INTEGER NOT NULL DEFAULT 0,
  max_ts     INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (account_id, chat_jid)
);
INSERT INTO chat_msg_stats_new (account_id, chat_jid, msg_count, min_ts, max_ts)
SELECT account_id, chat_jid, COUNT(*), COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0)
FROM messages
GROUP BY account_id, chat_jid;
DROP TABLE chat_msg_stats;
ALTER TABLE chat_msg_stats_new RENAME TO chat_msg_stats;

CREATE TABLE group_members_new (
  account_id TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
  group_jid  TEXT NOT NULL,
  member_jid TEXT NOT NULL,
  PRIMARY KEY (account_id, group_jid, member_jid)
);
INSERT INTO group_members_new (account_id, group_jid, member_jid)
SELECT 'default', group_jid, member_jid FROM group_members;
DROP TABLE group_members;
ALTER TABLE group_members_new RENAME TO group_members;
CREATE INDEX IF NOT EXISTS idx_group_members_member ON group_members(account_id, member_jid);

CREATE TABLE chat_group_members_new (
  group_id   TEXT NOT NULL REFERENCES chat_groups(id) ON DELETE CASCADE,
  account_id TEXT NOT NULL DEFAULT 'default',
  chat_jid   TEXT NOT NULL,
  added_at   INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (group_id, account_id, chat_jid),
  FOREIGN KEY (account_id, chat_jid) REFERENCES allowed_chats(account_id, jid) ON DELETE CASCADE
);
INSERT INTO chat_group_members_new (group_id, account_id, chat_jid, added_at)
SELECT group_id, 'default', chat_jid, added_at FROM chat_group_members;
DROP TABLE chat_group_members;
ALTER TABLE chat_group_members_new RENAME TO chat_group_members;
CREATE INDEX IF NOT EXISTS idx_chat_group_members_chat ON chat_group_members(account_id, chat_jid);

CREATE TABLE sync_jobs_new (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  account_id       TEXT NOT NULL DEFAULT 'default' REFERENCES accounts(id) ON DELETE CASCADE,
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
INSERT INTO sync_jobs_new (
  id, account_id, chat_jid, status, requested_chunks, completed_chunks, messages_added, oldest_ts, error_msg, started_at, updated_at
)
SELECT
  id, 'default', chat_jid, status, requested_chunks, completed_chunks, messages_added, oldest_ts, error_msg, started_at, updated_at
FROM sync_jobs;
DROP TABLE sync_jobs;
ALTER TABLE sync_jobs_new RENAME TO sync_jobs;
CREATE INDEX IF NOT EXISTS idx_sync_jobs_chat ON sync_jobs(account_id, chat_jid, started_at DESC);

ALTER TABLE api_tokens ADD COLUMN accounts_json TEXT NOT NULL DEFAULT '[]';

CREATE TRIGGER IF NOT EXISTS messages_ai AFTER INSERT ON messages BEGIN
  INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;
CREATE TRIGGER IF NOT EXISTS messages_ad AFTER DELETE ON messages BEGIN
  INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
END;
CREATE TRIGGER IF NOT EXISTS messages_au AFTER UPDATE ON messages BEGIN
  INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
  INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;

CREATE TRIGGER IF NOT EXISTS messages_stats_ai AFTER INSERT ON messages BEGIN
  INSERT INTO chat_msg_stats (account_id, chat_jid, msg_count, min_ts, max_ts)
  VALUES (new.account_id, new.chat_jid, 1, new.ts, new.ts)
  ON CONFLICT(account_id, chat_jid) DO UPDATE SET
    msg_count = chat_msg_stats.msg_count + 1,
    min_ts = CASE WHEN chat_msg_stats.min_ts = 0 OR new.ts < chat_msg_stats.min_ts THEN new.ts ELSE chat_msg_stats.min_ts END,
    max_ts = CASE WHEN new.ts > chat_msg_stats.max_ts THEN new.ts ELSE chat_msg_stats.max_ts END;
END;

CREATE TRIGGER IF NOT EXISTS messages_stats_ad AFTER DELETE ON messages BEGIN
  UPDATE chat_msg_stats
  SET msg_count = MAX(0, msg_count - 1)
  WHERE account_id = old.account_id AND chat_jid = old.chat_jid;
END;

INSERT INTO messages_fts(messages_fts) VALUES ('rebuild');

CREATE VIEW readable_messages AS
SELECT m.rowid AS rid, m.*
FROM messages m
JOIN allowed_chats a ON a.account_id = m.account_id AND a.jid = m.chat_jid
WHERE (
  CASE
    WHEN a.max_age_days < 0 THEN 1
    WHEN a.max_age_days > 0 THEN m.ts >= CAST(strftime('%s','now') AS INTEGER) - a.max_age_days * 86400
    ELSE (
      CASE
        WHEN COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'max_age_days'), 90) <= 0 THEN 1
        ELSE m.ts >= CAST(strftime('%s','now') AS INTEGER) - COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'max_age_days'), 90) * 86400
      END
    )
  END
);

COMMIT;
--> statement-breakpoint
PRAGMA foreign_keys = ON;
