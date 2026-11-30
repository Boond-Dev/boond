package store

import (
	"context"
	"errors"
	"time"

	"github.com/boond-dev/server/internal/domain"
	"github.com/jackc/pgx/v5"
)

type AdminUser struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	FullName       string    `json:"fullName"`
	Email          string    `json:"email"`
	EmailConfirmed bool      `json:"emailConfirmed"`
	Admin          bool      `json:"admin"`
	Registered     time.Time `json:"registered"`
	Updated        time.Time `json:"updated"`
}

func (s *Store) AdminListUsers(ctx context.Context) ([]AdminUser, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, username::text, full_name, email::text,
		email_confirmed, is_admin, registered_at, updated_at
		FROM users WHERE deleted_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminUser{}
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.Name, &u.FullName, &u.Email, &u.EmailConfirmed, &u.Admin, &u.Registered, &u.Updated); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) AdminCountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.DB.QueryRow(ctx, `SELECT count(*) FROM users WHERE is_admin AND deleted_at IS NULL`).Scan(&n)
	return n, err
}

func (s *Store) AdminDeleteUser(ctx context.Context, id int64) error {
	tag, err := s.DB.Exec(ctx, `UPDATE users SET deleted_at=now(), updated_at=now(),
		last_action=nextval('last_action_seq') WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("user not found")
	}
	return nil
}

func (s *Store) AdminBackup(ctx context.Context, id string) (*domain.Backup, int64, error) {
	var b domain.Backup
	var created time.Time
	var userID int64
	err := s.DB.QueryRow(ctx, `SELECT id, user_id, created_at, status, formats, size, coalesce(error,''), destination, remote_error
		FROM backups WHERE id=$1`, id).Scan(&b.ID, &userID, &created, &b.Status, &b.Formats, &b.Size, &b.Error, &b.Destination, &b.RemoteError)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, domain.NotFound("backup not found")
	}
	if err != nil {
		return nil, 0, err
	}
	b.Created = domain.NewTime(created)
	return &b, userID, nil
}

func (s *Store) AdminDeleteBackup(ctx context.Context, id string) (int64, error) {
	var userID int64
	err := s.DB.QueryRow(ctx, `DELETE FROM backups WHERE id=$1 RETURNING user_id`, id).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.NotFound("backup not found")
	}
	return userID, err
}

func (s *Store) AdminListBackups(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.DB.Query(ctx, `SELECT b.id, b.user_id, u.username::text, b.created_at,
		b.status, b.formats, b.size, coalesce(b.error,'')
		FROM backups b JOIN users u ON u.id=b.user_id
		ORDER BY b.created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, username, status, formatErr string
		var userID, size int64
		var created time.Time
		var formats []string
		if err := rows.Scan(&id, &userID, &username, &created, &status, &formats, &size, &formatErr); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "userId": userID, "username": username,
			"created": domain.NewTime(created), "status": status,
			"formats": formats, "size": size, "error": formatErr,
		})
	}
	return out, rows.Err()
}
