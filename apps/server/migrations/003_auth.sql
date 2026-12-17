CREATE TABLE IF NOT EXISTS admin_passkeys (
  id              TEXT PRIMARY KEY,
  label           TEXT NOT NULL,
  credential_json TEXT NOT NULL,
  created_at      INTEGER NOT NULL,
  last_used_at    INTEGER
);

CREATE TABLE IF NOT EXISTS admin_sessions (
  token_hash   TEXT PRIMARY KEY,
  passkey_id   TEXT,
  user_agent   TEXT NOT NULL DEFAULT '',
  ip_addr      TEXT NOT NULL DEFAULT '',
  created_at   INTEGER NOT NULL,
  expires_at   INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires ON admin_sessions(expires_at);

CREATE TABLE IF NOT EXISTS admin_invites (
  token_hash TEXT PRIMARY KEY,
  note       TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  used_at    INTEGER
);
