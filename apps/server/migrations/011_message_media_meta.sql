-- Store encrypted WhatsApp media pointer metadata (direct_path, media_key, hashes)
-- on messages so media can be backfilled later when download_media is enabled.
-- Intentionally omitted from readable_messages view so AI queries never see CDN pointers.

ALTER TABLE messages ADD COLUMN media_meta TEXT;
