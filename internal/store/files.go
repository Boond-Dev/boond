package store

import (
	"context"
	"encoding/json"

	"github.com/boond-dev/server/internal/domain"
)

func (s *Store) SetRaindropFile(ctx context.Context, userID, id int64, f domain.File, link string) error {
	r, err := s.GetRaindrop(ctx, userID, id)
	if err != nil {
		return err
	}
	if !s.canWriteRaindrop(ctx, userID, r) {
		return domain.Forbidden("no write access")
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `UPDATE raindrops SET file_json=$2::jsonb, link=$3, canonical_url=$3,
		domain='file', updated_at=now() WHERE id=$1`,
		id, string(raw), link)
	if err != nil {
		return err
	}
	_, _ = s.DB.Exec(ctx, `UPDATE collections SET updated_at=now(), last_action=nextval('last_action_seq'),
		version=version+1 WHERE id=$1`, r.CollectionID)
	return nil
}

func (s *Store) SetRaindropCover(ctx context.Context, userID, id int64, cover string) (*domain.Raindrop, error) {
	r, err := s.GetRaindrop(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if !s.canWriteRaindrop(ctx, userID, r) {
		return nil, domain.Forbidden("no write access")
	}
	media := append([]domain.Media{{Link: cover, Type: "image"}}, r.Media...)
	raw, _ := json.Marshal(media)
	_, err = s.DB.Exec(ctx, `UPDATE raindrops SET cover=$2, media=$3::jsonb, updated_at=now() WHERE id=$1`,
		id, cover, string(raw))
	if err != nil {
		return nil, err
	}
	return s.GetRaindrop(ctx, userID, id)
}

func (s *Store) SetCollectionCover(ctx context.Context, userID, id int64, cover string) (*domain.Collection, error) {
	c, err := s.GetCollection(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if c.Access.Level != 4 {
		return nil, domain.Forbidden("only the owner can set a cover")
	}
	raw, _ := json.Marshal([]string{cover})
	_, err = s.DB.Exec(ctx, `UPDATE collections SET cover=$2::jsonb, updated_at=now(),
		version=version+1, last_action=nextval('last_action_seq') WHERE id=$1`, id, string(raw))
	if err != nil {
		return nil, err
	}
	return s.GetCollection(ctx, userID, id)
}

// ReserveFileUsage atomically checks and reserves quota. It returns false when
// the upload would exceed the user's quota.
func (s *Store) ReserveFileUsage(ctx context.Context, userID, delta int64) (bool, error) {
	if delta <= 0 {
		return true, nil
	}
	tag, err := s.DB.Exec(ctx, `UPDATE users SET files_used_bytes=files_used_bytes+$2,
		updated_at=now() WHERE id=$1 AND files_used_bytes+$2 <= files_quota_bytes`, userID, delta)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) AddFileUsage(ctx context.Context, userID, delta int64) error {
	if delta == 0 {
		return nil
	}
	_, err := s.DB.Exec(ctx, `UPDATE users SET files_used_bytes=greatest(0, files_used_bytes+$2),
		updated_at=now() WHERE id=$1`, userID, delta)
	return err
}

func (s *Store) TrashFiles(ctx context.Context, userID int64) ([]domain.File, error) {
	rows, err := s.DB.Query(ctx, `SELECT file_json FROM raindrops
		WHERE owner_id=$1 AND collection_id=-99 AND file_json IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.File
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var f domain.File
		if json.Unmarshal(raw, &f) == nil && f.Key != "" {
			out = append(out, f)
		}
	}
	return out, rows.Err()
}

func (s *Store) FileUsage(ctx context.Context, userID int64) (int64, int64, error) {
	var used, quota int64
	err := s.DB.QueryRow(ctx, `SELECT files_used_bytes, files_quota_bytes FROM users WHERE id=$1`, userID).Scan(&used, &quota)
	return used, quota, err
}
