package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// markDuplicateTx points a raindrop at the oldest existing raindrop with the
// same normalized URL for the same owner. This powers the duplicate filter and
// the duplicate badge without changing the original URL/canonical fields.
func (s *Store) markDuplicateTx(ctx context.Context, tx pgx.Tx, ownerID, id int64, key string) error {
	if key == "" {
		_, err := tx.Exec(ctx, `UPDATE raindrops SET duplicate_of=NULL WHERE id=$1`, id)
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE raindrops r
		SET duplicate_of=(
			SELECT d.id FROM raindrops d
			WHERE d.owner_id=$1 AND d.duplicate_key=$2 AND d.id<>$3
			  AND d.deleted_at IS NULL AND d.collection_id<>-99
			ORDER BY d.id ASC LIMIT 1
		)
		WHERE r.id=$3`, ownerID, key, id)
	return err
}
