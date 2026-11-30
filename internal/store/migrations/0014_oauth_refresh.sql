ALTER TABLE oauth_tokens ADD COLUMN IF NOT EXISTS refresh_expires_at TIMESTAMPTZ;
ALTER TABLE oauth_tokens ADD COLUMN IF NOT EXISTS family_id TEXT;
UPDATE oauth_tokens SET refresh_expires_at=created_at+interval '30 days' WHERE refresh_expires_at IS NULL;
