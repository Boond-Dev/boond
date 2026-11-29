package store

import (
	"context"

	"github.com/driftywinds/boond/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Store) MergeCollections(ctx context.Context, userID, to int64, ids []int64) (int, error) {
	if to <= 0 {
		return 0, domain.Validation("to", "destination is required")
	}
	dest, err := s.GetCollection(ctx, userID, to)
	if err != nil {
		return 0, err
	}
	if dest.Access.Level < 3 {
		return 0, domain.Forbidden("no write access to destination")
	}
	moved := 0
	err = s.InTx(ctx, func(tx pgx.Tx) error {
		var maxOrder float64
		_ = tx.QueryRow(ctx, `SELECT coalesce(max(order_index),0) FROM raindrops
			WHERE collection_id=$1 AND deleted_at IS NULL`, to).Scan(&maxOrder)
		for _, source := range ids {
			if source == to || source <= 0 {
				continue
			}
			c, err := s.GetCollection(ctx, userID, source)
			if err != nil {
				return err
			}
			if c.Access.Level != 4 {
				return domain.Forbidden("only the owner can merge a collection")
			}
			idsRows, err := tx.Query(ctx, `WITH RECURSIVE tree AS (
				SELECT id FROM collections WHERE id=$1
				UNION ALL SELECT c.id FROM collections c JOIN tree t ON c.parent_id=t.id
			) SELECT id FROM tree`, source)
			if err != nil {
				return err
			}
			var sourceIDs []int64
			for idsRows.Next() {
				var id int64
				if err := idsRows.Scan(&id); err != nil {
					idsRows.Close()
					return err
				}
				sourceIDs = append(sourceIDs, id)
			}
			idsRows.Close()
			if len(sourceIDs) == 0 {
				continue
			}
			tag, err := tx.Exec(ctx, `UPDATE raindrops SET collection_id=$2,
				order_index=order_index+$3, updated_at=now()
				WHERE collection_id = ANY($1) AND deleted_at IS NULL`, sourceIDs, to, maxOrder+1)
			if err != nil {
				return err
			}
			moved += int(tag.RowsAffected())
			if _, err := tx.Exec(ctx, `DELETE FROM collections WHERE id = ANY($1)`, sourceIDs); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE collections SET count=(SELECT count(*) FROM raindrops
			WHERE collection_id=$1 AND deleted_at IS NULL), updated_at=now(),
			version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, to); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE users SET last_action=nextval('last_action_seq'), updated_at=now() WHERE id=$1`, userID)
		return err
	})
	if err != nil {
		return 0, err
	}
	return moved, s.RefreshStats(ctx, userID)
}
