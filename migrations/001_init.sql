PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS chats (
  jid             TEXT PRIMARY KEY,
  name            TEXT,
  is_group        INTEGER NOT NULL DEFAULT 0,
  last_message_at INTEGER
);

CREATE TABLE IF NOT EXISTS messages (
  id          TEXT NOT NULL,
  chat_jid    TEXT NOT NULL,
  sender_jid  TEXT,
  sender_name TEXT,
  ts          INTEGER NOT NULL,
  text        TEXT,
  msg_type    TEXT NOT NULL,
  reply_to_id TEXT,
  is_from_me  INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (id, chat_jid)
);
CREATE INDEX IF NOT EXISTS idx_msg_chat_ts ON messages(chat_jid, ts DESC);
CREATE INDEX IF NOT EXISTS idx_msg_ts      ON messages(ts DESC);

-- Full-text search (external content)
CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
  text, content='messages', content_rowid='rowid', tokenize='unicode61 remove_diacritics 2'
);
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

-- Chat yang diizinkan (disinkronkan dari config.yaml saat startup)
CREATE TABLE IF NOT EXISTS allowed_chats (
  jid   TEXT PRIMARY KEY,
  label TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY, value TEXT NOT NULL
);
INSERT OR IGNORE INTO settings(key, value) VALUES ('max_age_days', '90');

-- SEMUA query API WAJIB lewat view ini. Dilarang query tabel `messages` langsung.
CREATE VIEW IF NOT EXISTS readable_messages AS
SELECT m.rowid AS rid, m.*
FROM messages m
JOIN allowed_chats a ON a.jid = m.chat_jid
WHERE m.ts >= CAST(strftime('%s','now') AS INTEGER)
              - (SELECT CAST(value AS INTEGER) FROM settings WHERE key='max_age_days') * 86400;

CREATE TABLE IF NOT EXISTS audit_log (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  ts        INTEGER NOT NULL,
  token     TEXT NOT NULL,
  endpoint  TEXT NOT NULL,
  params    TEXT,
  n_results INTEGER,
  status    INTEGER
);
