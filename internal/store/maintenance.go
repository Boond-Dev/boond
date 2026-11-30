package store

import (
	"context"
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
