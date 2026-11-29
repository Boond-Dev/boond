package store

import (
	"context"
	"time"
)

type DueReminder struct {
	ID     int64
	UserID int64
	Title  string
	Link   string
	Due    time.Time
}

func (s *Store) RegisterPushDevice(ctx context.Context, userID int64, token, platform string) error {
	if platform == "" {
		platform = "android"
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO push_devices (user_id, token, platform)
		VALUES ($1,$2,$3)
		ON CONFLICT (user_id, token) DO UPDATE SET platform=excluded.platform, last_seen_at=now()`,
		userID, token, platform)
	return err
}

// RunReminderSweep marks due reminders delivered. Delivery itself is intentionally
// pluggable; without an FCM/SMTP implementation the reminder is logged and marked so
// it cannot retry forever.
func (s *Store) RunReminderSweep(ctx context.Context, limit int) ([]DueReminder, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.DB.Query(ctx, `SELECT id, owner_id, title, link, reminder_at
		FROM raindrops WHERE reminder_at IS NOT NULL AND reminder_sent_at IS NULL
		  AND reminder_at <= now() AND deleted_at IS NULL AND collection_id <> -99
		ORDER BY reminder_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	var out []DueReminder
	for rows.Next() {
		var r DueReminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.Link, &r.Due); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, r := range out {
		if _, err := s.DB.Exec(ctx, `UPDATE raindrops SET reminder_sent_at=now()
			WHERE id=$1 AND reminder_sent_at IS NULL`, r.ID); err != nil {
			return out, err
		}
	}
	return out, nil
}
