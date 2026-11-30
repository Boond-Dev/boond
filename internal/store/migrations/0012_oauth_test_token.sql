ALTER TABLE oauth_clients ADD COLUMN IF NOT EXISTS test_token_hash BYTEA;
ALTER TABLE oauth_clients ADD COLUMN IF NOT EXISTS test_token_expires_at TIMESTAMPTZ;
UPDATE oauth_clients SET test_token=NULL WHERE test_token IS NOT NULL;
