CREATE TABLE IF NOT EXISTS user_s3_backups (
    user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    endpoint         TEXT NOT NULL,
    region           TEXT NOT NULL DEFAULT 'us-east-1',
    bucket           TEXT NOT NULL,
    prefix           TEXT NOT NULL DEFAULT '',
    access_key       TEXT NOT NULL,
    secret_key       TEXT NOT NULL,
    path_style       BOOLEAN NOT NULL DEFAULT FALSE,
    sse              TEXT NOT NULL DEFAULT '',
    enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_test_at     TIMESTAMPTZ,
    last_test_ok     BOOLEAN,
    last_test_error  TEXT NOT NULL DEFAULT ''
);

ALTER TABLE backups ADD COLUMN IF NOT EXISTS destination TEXT NOT NULL DEFAULT 'local';
ALTER TABLE backups ADD COLUMN IF NOT EXISTS remote_error TEXT NOT NULL DEFAULT '';
