package store

import (
	"context"
	"strings"
)

// CleanupExpired removes short-lived auth artifacts. It is safe to run while the
// server is serving; each statement is bounded by the table's expiry index.
func (s *Store) CleanupExpired(ctx context.Context) error {
	statements := []string{
		`DELETE FROM sessions WHERE expires_at < now() OR (revoked_at IS NOT NULL AND revoked_at < now()-interval '30 days')`,
		`DELETE FROM jwt_replay WHERE expires_at < now()`,
		`DELETE FROM tfa_challenges WHERE expires_at < now()-interval '1 day'`,
		`DELETE FROM email_tokens WHERE expires_at < now()-interval '7 days' OR (used_at IS NOT NULL AND used_at < now()-interval '30 days')`,
		`DELETE FROM oauth_codes WHERE expires_at < now()-interval '1 day'`,
		`DELETE FROM oauth_tokens WHERE revoked_at IS NOT NULL AND revoked_at < now()-interval '30 days'`,
		`DELETE FROM audit_logs WHERE created_at < now()-interval '365 days'`,
	}
	for _, statement := range statements {
		if _, err := s.DB.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

// RewriteMediaURLs moves absolute /media URLs from a previous deployment host
// onto the current media origin. It is idempotent: rows already pointing at the
// current host do not match the regex.
func (s *Store) RewriteMediaURLs(ctx context.Context, mediaBase string) (int64, error) {
	if mediaBase == "" {
		return 0, nil
	}
	mediaBase = strings.TrimRight(mediaBase, "/")
	statements := []struct {
		query string
	}{
		{`UPDATE users SET avatar = regexp_replace(avatar, '^https?://[^/]+/media(/.*)$', $1 || '\1')
			WHERE avatar ~ '^https?://[^/]+/media/'`},
		{`UPDATE raindrops SET cover = regexp_replace(cover, '^https?://[^/]+/media(/.*)$', $1 || '\1')
			WHERE cover ~ '^https?://[^/]+/media/'`},
		{`UPDATE collections
			SET cover = regexp_replace(cover::text, '"https?://[^/]+/media/', '"' || $1 || '/', 'g')::jsonb
			WHERE cover::text ~ '"https?://[^/]+/media/'`},
		{`UPDATE raindrops
			SET media = regexp_replace(media::text, '"https?://[^/]+/media/', '"' || $1 || '/', 'g')::jsonb
			WHERE media::text ~ '"https?://[^/]+/media/'`},
	}
	var total int64
	for _, statement := range statements {
		tag, err := s.DB.Exec(ctx, statement.query, mediaBase)
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
	}
	return total, nil
}
