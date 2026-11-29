-- +goose Up
CREATE TABLE IF NOT EXISTS backups (
    id         CHAR(24) PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status     TEXT NOT NULL CHECK (status IN ('queued','ready','failed')),
    formats    TEXT[] NOT NULL DEFAULT '{html,csv}',
    size       BIGINT NOT NULL DEFAULT 0,
    error      TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ready_at   TIMESTAMPTZ,
    CHECK (id ~ '^[0-9a-f]{24}$')
);

CREATE INDEX IF NOT EXISTS backups_user_created_idx ON backups (user_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS backups;
