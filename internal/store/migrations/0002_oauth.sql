-- +goose Up
ALTER TABLE oauth_clients ADD COLUMN IF NOT EXISTS icon TEXT NOT NULL DEFAULT '';
ALTER TABLE oauth_clients ADD COLUMN IF NOT EXISTS test_token TEXT;

ALTER TABLE oauth_tokens ADD COLUMN IF NOT EXISTS test_token TEXT;

CREATE TABLE IF NOT EXISTS oauth_codes (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code_hash            BYTEA NOT NULL UNIQUE,
    client_id            CHAR(24) NOT NULL REFERENCES oauth_clients(id) ON DELETE CASCADE,
    user_id              BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    redirect_uri         TEXT NOT NULL,
    scope                TEXT[] NOT NULL DEFAULT '{}',
    code_challenge       TEXT,
    code_challenge_method TEXT CHECK (code_challenge_method IN ('S256','plain')),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at           TIMESTAMPTZ NOT NULL,
    used_at              TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS oauth_codes_client_idx ON oauth_codes (client_id, expires_at);

-- +goose Down
DROP TABLE IF EXISTS oauth_codes;
ALTER TABLE oauth_tokens DROP COLUMN IF EXISTS test_token;
ALTER TABLE oauth_clients DROP COLUMN IF EXISTS test_token;
ALTER TABLE oauth_clients DROP COLUMN IF EXISTS icon;
