package store

import (
	"context"
	"strings"
	"time"
)

type RecentSearch struct {
	ID             string `json:"_id"`
	CollectionRef  int64  `json:"collectionRef"`
	CollectionName string `json:"collectionName,omitempty"`
}

func (s *Store) RecordRecentSearch(ctx context.Context, userID, collectionID int64, query string) error {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 500 {
		return nil
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO recent_searches (user_id, collection_ref, query, searched_at)
		VALUES ($1,$2,$3,now())
		ON CONFLICT (user_id, collection_ref, query) DO UPDATE SET searched_at=now()`,
		userID, collectionID, query)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `DELETE FROM recent_searches WHERE user_id=$1 AND (collection_ref, query) NOT IN (
		SELECT collection_ref, query FROM recent_searches WHERE user_id=$1
		ORDER BY searched_at DESC LIMIT 20)`, userID)
	return err
}

func (s *Store) RecentSearches(ctx context.Context, userID int64) ([]RecentSearch, error) {
	rows, err := s.DB.Query(ctx, `SELECT rs.query, rs.collection_ref, coalesce(c.title,'')
		FROM recent_searches rs LEFT JOIN collections c ON c.id=rs.collection_ref
		WHERE rs.user_id=$1 ORDER BY rs.searched_at DESC LIMIT 20`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RecentSearch{}
	for rows.Next() {
		var r RecentSearch
		if err := rows.Scan(&r.ID, &r.CollectionRef, &r.CollectionName); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ClearRecentSearches(ctx context.Context, userID int64) (int, error) {
	tag, err := s.DB.Exec(ctx, `DELETE FROM recent_searches WHERE user_id=$1`, userID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// RecordRecentSearchDebounced keeps the client from writing on every keystroke.
func (s *Store) RecentSearchRecent(ctx context.Context, userID, collectionID int64, query string) bool {
	var at time.Time
	err := s.DB.QueryRow(ctx, `SELECT searched_at FROM recent_searches
		WHERE user_id=$1 AND collection_ref=$2 AND query=$3`, userID, collectionID, query).Scan(&at)
	return err == nil && time.Since(at) < 10*time.Second
}
