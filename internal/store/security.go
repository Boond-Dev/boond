package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/boond-dev/server/internal/domain"
)

// UpdateUserProfile updates only fields a user may change themselves. Quota,
// pro, password, admin, and TFA state are deliberately not part of this write.
func (s *Store) UpdateUserProfile(ctx context.Context, id int64, name, fullName, email, emailMD5 string, emailConfirmed bool, avatar string, config map[string]any) error {
	raw, err := json.Marshal(config)
	if err != nil {
		return err
	}
	tag, err := s.DB.Exec(ctx, `UPDATE users SET username=$2, full_name=$3, email=$4,
		email_md5=$5, email_confirmed=$6, avatar=$7, config=config || $8::jsonb,
		updated_at=now(), last_action=nextval('last_action_seq')
		WHERE id=$1 AND deleted_at IS NULL`,
		id, name, fullName, email, emailMD5, emailConfirmed, nullString(avatar), string(raw))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("user not found")
	}
	return nil
}

func (s *Store) TFAState(ctx context.Context, userID int64) (failures int, lockedUntil *time.Time, lastStep int64, err error) {
	err = s.DB.QueryRow(ctx, `SELECT tfa_failed_count, tfa_locked_until, tfa_last_step FROM users WHERE id=$1`, userID).
		Scan(&failures, &lockedUntil, &lastStep)
	return
}

func (s *Store) RecordTFAFailure(ctx context.Context, userID int64) {
	_, _ = s.DB.Exec(ctx, `UPDATE users SET tfa_failed_count=tfa_failed_count+1,
		tfa_locked_until=CASE WHEN tfa_failed_count+1 >= 10 THEN now()+interval '15 minutes' ELSE tfa_locked_until END
		WHERE id=$1`, userID)
}

func (s *Store) ClearTFAFailures(ctx context.Context, userID int64) {
	_, _ = s.DB.Exec(ctx, `UPDATE users SET tfa_failed_count=0, tfa_locked_until=NULL WHERE id=$1`, userID)
}

func (s *Store) AcceptTOTPStep(ctx context.Context, userID, step int64) (bool, error) {
	tag, err := s.DB.Exec(ctx, `UPDATE users SET tfa_last_step=$2
		WHERE id=$1 AND tfa_last_step < $2`, userID, step)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) ConsumeRecoveryCode(ctx context.Context, userID int64, hash string) (bool, error) {
	var count int
	err := s.DB.QueryRow(ctx, `WITH removed AS (
		UPDATE users SET tfa_recovery_hashes=array_remove(tfa_recovery_hashes, $2)
		WHERE id=$1 AND $2 = ANY(tfa_recovery_hashes)
		RETURNING 1
	) SELECT count(*) FROM removed`, userID, hash).Scan(&count)
	return count == 1, err
}
