package store

import (
	"context"

	"github.com/driftywinds/boond/internal/domain"
)

func (s *Store) SetArchiveStatus(ctx context.Context, userID, id int64, status string, size int64, key string) error {
	switch status {
	case "ready", "failed", "retry", "invalid-origin", "invalid-timeout", "invalid-size":
	default:
		status = "failed"
	}
	r, err := s.GetRaindrop(ctx, userID, id)
	if err != nil {
		return err
	}
	if !s.canWriteRaindrop(ctx, userID, r) {
		return domain.Forbidden("no write access")
	}
	if status == "ready" {
		_, err = s.DB.Exec(ctx, `UPDATE raindrops SET cache_status=$2, cache_size=$3,
			cache_created_at=now(), updated_at=now() WHERE id=$1`, id, status, size)
	} else {
		_, err = s.DB.Exec(ctx, `UPDATE raindrops SET cache_status=$2, cache_size=NULL,
			cache_created_at=NULL, updated_at=now() WHERE id=$1`, id, status)
	}
	return err
}
