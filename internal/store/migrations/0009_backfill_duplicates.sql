-- Backfill duplicate markers for existing raindrops. New writes are marked by
-- markDuplicateTx; this brings previously imported libraries into the duplicate
-- filter without changing their URLs.
WITH ranked AS (
    SELECT id,
           first_value(id) OVER (
               PARTITION BY owner_id, duplicate_key
               ORDER BY id
           ) AS first_id
    FROM raindrops
    WHERE deleted_at IS NULL
      AND collection_id <> -99
      AND duplicate_key <> ''
)
UPDATE raindrops r
SET duplicate_of = ranked.first_id
FROM ranked
WHERE r.id = ranked.id
  AND r.id <> ranked.first_id;
