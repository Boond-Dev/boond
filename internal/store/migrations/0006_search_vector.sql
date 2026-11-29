-- +goose Up
ALTER TABLE raindrops ADD COLUMN IF NOT EXISTS search_vector tsvector
    GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(excerpt, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(note, '')), 'C') ||
        setweight(to_tsvector('simple', coalesce(link, '')), 'D')
    ) STORED;

CREATE INDEX IF NOT EXISTS raindrops_search_vector_idx ON raindrops USING GIN (search_vector);

-- +goose Down
DROP INDEX IF EXISTS raindrops_search_vector_idx;
ALTER TABLE raindrops DROP COLUMN IF EXISTS search_vector;
