package store

import (
	"context"
	"time"

	"github.com/driftywinds/boond/internal/platform"
)

func (s *Store) CreateSession(ctx context.Context, userID int64, token string, expires time.Time, ip, ua string) error {
	_, err := s.DB.Exec(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at, ip, user_agent)
		VALUES ($1,$2,$3,NULLIF($4,'')::inet,$5)`,
		userID, platform.TokenHash(token), expires, ip, ua)
	return err
}

func (s *Store) RevokeSession(ctx context.Context, token string) error {
	_, err := s.DB.Exec(ctx, `UPDATE sessions SET revoked_at=now()
		WHERE token_hash=$1 AND revoked_at IS NULL`, platform.TokenHash(token))
	return err
}

func (s *Store) RevokeAllSessions(ctx context.Context, userID int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE sessions SET revoked_at=now()
		WHERE user_id=$1 AND revoked_at IS NULL`, userID)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `UPDATE oauth_tokens SET revoked_at=now()
		WHERE user_id=$1 AND revoked_at IS NULL`, userID)
	return err
}

func (s *Store) TouchSession(ctx context.Context, token string) {
	_, _ = s.DB.Exec(ctx, `UPDATE sessions SET last_seen_at=now()
		WHERE token_hash=$1 AND last_seen_at < now() - interval '1 hour'`, platform.TokenHash(token))
}

func (s *Store) BearerUserID(ctx context.Context, token string) (int64, error) {
	var id int64
	err := s.DB.QueryRow(ctx, `SELECT user_id FROM oauth_tokens
		WHERE access_hash=$1 AND revoked_at IS NULL
		  AND (access_expires_at IS NULL OR access_expires_at > now())`,
		platform.TokenHash(token)).Scan(&id)
	return id, err
}
