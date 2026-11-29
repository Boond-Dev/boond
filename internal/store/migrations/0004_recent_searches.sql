-- +goose Up
CREATE TABLE IF NOT EXISTS recent_searches (
    user_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_ref BIGINT NOT NULL DEFAULT 0,
    query          TEXT NOT NULL,
    searched_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, collection_ref, query),
    CHECK (char_length(query) BETWEEN 1 AND 500)
);

CREATE INDEX IF NOT EXISTS recent_searches_user_idx ON recent_searches (user_id, searched_at DESC);

-- +goose Down
DROP TABLE IF EXISTS recent_searches;
