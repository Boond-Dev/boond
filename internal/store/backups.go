package store

import (
	"context"
	"errors"
	"time"

	"github.com/boond-dev/server/internal/domain"
	"github.com/boond-dev/server/internal/platform"
	"github.com/jackc/pgx/v5"
)

func (s *Store) CreateBackup(ctx context.Context, userID int64, formats []string) (*domain.Backup, error) {
	id := platform.RandomHex(12)
	var b domain.Backup
	var created time.Time
	err := s.DB.QueryRow(ctx, `INSERT INTO backups (id, user_id, status, formats)
		VALUES ($1,$2,'queued',$3) RETURNING id, created_at, status, formats, size`,
		id, userID, formats).Scan(&b.ID, &created, &b.Status, &b.Formats, &b.Size)
	if err != nil {
		return nil, err
	}
	b.Created = domain.NewTime(created)
	return &b, nil
}

func (s *Store) LatestBackup(ctx context.Context, userID int64) (*domain.Backup, error) {
	var b domain.Backup
	var created time.Time
	var errText *string
	err := s.DB.QueryRow(ctx, `SELECT id, created_at, status, formats, size, item_count, collection_count, highlight_count, coalesce(error,''), destination, remote_error
		FROM backups WHERE user_id=$1 ORDER BY created_at DESC LIMIT 1`, userID).
		Scan(&b.ID, &created, &b.Status, &b.Formats, &b.Size, &b.Items, &b.Collections, &b.Highlights, &errText, &b.Destination, &b.RemoteError)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NotFound("backup not found")
	}
	if err != nil {
		return nil, err
	}
	b.Created = domain.NewTime(created)
	if errText != nil {
		b.Error = *errText
	}
	return &b, nil
}

func (s *Store) ListBackups(ctx context.Context, userID int64) ([]domain.Backup, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, created_at, status, formats, size, item_count, collection_count, highlight_count, coalesce(error,''), destination, remote_error
		FROM backups WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Backup{}
	for rows.Next() {
		var b domain.Backup
		var created time.Time
		if err := rows.Scan(&b.ID, &created, &b.Status, &b.Formats, &b.Size, &b.Items, &b.Collections, &b.Highlights, &b.Error, &b.Destination, &b.RemoteError); err != nil {
			return nil, err
		}
		b.Created = domain.NewTime(created)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) FinishBackup(ctx context.Context, userID int64, id string, size int64, items, collections, highlights int, failure string) error {
	status := "ready"
	if failure != "" {
		status = "failed"
	}
	tag, err := s.DB.Exec(ctx, `UPDATE backups SET status=$3, size=$4, item_count=$5, collection_count=$6,
		highlight_count=$7, error=NULLIF($8,''), ready_at=now() WHERE id=$1 AND user_id=$2`, id, userID, status, size, items, collections, highlights, failure)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("backup not found")
	}
	return nil
}

func (s *Store) DeleteBackup(ctx context.Context, userID int64, id string) error {
	tag, err := s.DB.Exec(ctx, `DELETE FROM backups WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("backup not found")
	}
	return nil
}

func (s *Store) GetBackup(ctx context.Context, userID int64, id string) (*domain.Backup, error) {
	var b domain.Backup
	var created time.Time
	err := s.DB.QueryRow(ctx, `SELECT id, created_at, status, formats, size, item_count, collection_count, highlight_count, coalesce(error,''), destination, remote_error
		FROM backups WHERE id=$1 AND user_id=$2`, id, userID).
		Scan(&b.ID, &created, &b.Status, &b.Formats, &b.Size, &b.Items, &b.Collections, &b.Highlights, &b.Error, &b.Destination, &b.RemoteError)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.NotFound("backup not found")
	}
	if err != nil {
		return nil, err
	}
	b.Created = domain.NewTime(created)
	return &b, nil
}
