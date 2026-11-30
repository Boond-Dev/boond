-- Security hardening: persistent 2FA throttling/replay state, and non-empty
-- scopes for pre-existing OAuth tokens.
ALTER TABLE users ADD COLUMN IF NOT EXISTS tfa_failed_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS tfa_locked_until TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS tfa_last_step BIGINT NOT NULL DEFAULT 0;

UPDATE oauth_tokens
SET scope = ARRAY['raindrops','collections','tags','filters','highlights','import','backups','user']
WHERE scope IS NULL OR cardinality(scope) = 0;
