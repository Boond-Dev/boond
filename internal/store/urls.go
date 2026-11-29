package store

import (
	"context"

	"github.com/driftywinds/boond/internal/platform"
)

type URLMatch struct {
	ID   int64
	Link string
	Key  string
}

func (s *Store) FindURLs(ctx context.Context, userID int64, urls []string) ([]URLMatch, error) {
	if len(urls) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(urls))
	for _, raw := range urls {
		n, err := platform.NormalizeURL(raw)
		if err != nil {
			continue
		}
		keys = append(keys, n.DuplicateKey)
	}
	if len(keys) == 0 {
		return nil, nil
	}
	ids, err := s.AccessibleCollectionIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT id, link, duplicate_key FROM raindrops
		WHERE deleted_at IS NULL AND collection_id <> -99
		  AND (owner_id=$1 OR collection_id = ANY($2))
		  AND duplicate_key = ANY($3)
		ORDER BY created_at ASC, id ASC`, userID, ids, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []URLMatch
	for rows.Next() {
		var id int64
		var link, key string
		if err := rows.Scan(&id, &link, &key); err != nil {
			return nil, err
		}
		out = append(out, URLMatch{ID: id, Link: link, Key: key})
	}
	return out, rows.Err()
}
