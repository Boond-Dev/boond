package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// PurgeDeletedUsers hard-deletes accounts whose tombstone is older than the
// retention cutoff. Collection/raindrop rows cascade; references that do not
// cascade are cleared first so shared collections remain valid.
func (s *Store) PurgeDeletedUsers(ctx context.Context, cutoff time.Time) ([]int64, error) {
	rows, err := s.DB.Query(ctx, `SELECT id FROM users
		WHERE deleted_at IS NOT NULL AND deleted_at <= $1 ORDER BY id`, cutoff)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	purged := make([]int64, 0, len(ids))
	for _, id := range ids {
		err := s.InTx(ctx, func(tx pgx.Tx) error {
			// These rows reference the user without ON DELETE CASCADE.
			if _, err := tx.Exec(ctx, `DELETE FROM collection_shares WHERE user_id=$1 OR created_by=$1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM collection_invites WHERE created_by=$1 OR accepted_by=$1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE raindrops SET creator_id=owner_id
				WHERE creator_id=$1 AND owner_id<>$1`, id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
			return err
		})
		if err != nil {
			return purged, err
		}
		purged = append(purged, id)
	}
	return purged, nil
}
