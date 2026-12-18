DROP VIEW IF EXISTS readable_messages;
CREATE VIEW readable_messages AS
SELECT m.rowid AS rid, m.*
FROM messages m
JOIN allowed_chats a ON a.jid = m.chat_jid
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
