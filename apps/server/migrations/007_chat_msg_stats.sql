CREATE TABLE IF NOT EXISTS chat_msg_stats (
  chat_jid  TEXT PRIMARY KEY,
  msg_count INTEGER NOT NULL DEFAULT 0,
  min_ts    INTEGER NOT NULL DEFAULT 0,
  max_ts    INTEGER NOT NULL DEFAULT 0
);

CREATE TRIGGER IF NOT EXISTS messages_stats_ai AFTER INSERT ON messages BEGIN
  INSERT INTO chat_msg_stats (chat_jid, msg_count, min_ts, max_ts)
  VALUES (new.chat_jid, 1, new.ts, new.ts)
  ON CONFLICT(chat_jid) DO UPDATE SET
    msg_count = chat_msg_stats.msg_count + 1,
    min_ts = CASE WHEN chat_msg_stats.min_ts = 0 OR new.ts < chat_msg_stats.min_ts THEN new.ts ELSE chat_msg_stats.min_ts END,
    max_ts = CASE WHEN new.ts > chat_msg_stats.max_ts THEN new.ts ELSE chat_msg_stats.max_ts END;
END;

CREATE TRIGGER IF NOT EXISTS messages_stats_ad AFTER DELETE ON messages BEGIN
  UPDATE chat_msg_stats
  SET msg_count = MAX(0, msg_count - 1)
  WHERE chat_jid = old.chat_jid;
END;

DELETE FROM chat_msg_stats;
INSERT INTO chat_msg_stats (chat_jid, msg_count, min_ts, max_ts)
SELECT chat_jid, COUNT(*), COALESCE(MIN(ts), 0), COALESCE(MAX(ts), 0)
FROM messages
GROUP BY chat_jid;
