package httpapi

import (
	"context"
	"fmt"
	"time"
)

// StartBackgroundWorkers starts timers that should run once for the process.
// It is separated from New so tests and handlers never spawn workers.
func (s *Server) StartBackgroundWorkers(ctx context.Context) {
	go s.limiterCleanupLoop(ctx)
	if s.cfg.AutoBackup {
		go s.autoBackupLoop(ctx)
	}
}

func (s *Server) limiterCleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			s.limiter.mu.Lock()
			for key, w := range s.limiter.windows {
				if now.Sub(w.start) > 2*time.Hour {
					delete(s.limiter.windows, key)
				}
			}
			s.limiter.mu.Unlock()
		}
	}
}

func (s *Server) autoBackupLoop(ctx context.Context) {
	s.autoBackupSweep(ctx)
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.autoBackupSweep(ctx)
		}
	}
}

func (s *Server) autoBackupSweep(ctx context.Context) {
	ids, err := s.store.ListUserIDs(ctx)
	if err != nil {
		s.log.Error("automatic backup: list users", "error", err)
		return
	}
	for _, id := range ids {
		user, err := s.store.GetUserByID(ctx, id)
		if err != nil {
			continue
		}
		latest, err := s.store.LatestBackup(ctx, id)
		if err == nil && latest.Status == "ready" && time.Since(latest.Created.Time) < s.cfg.BackupInterval {
			// Never let an empty/stale backup suppress a backup for a user who
			// now has bookmarks (for example, data imported after the last run).
			if latest.Items == 0 {
				if n, countErr := s.store.CountLiveRaindrops(ctx, id); countErr == nil && n > 0 {
					s.log.Info("automatic backup: refreshing empty backup", "user_id", id, "bookmarks", n)
				} else {
					continue
				}
			} else {
				continue
			}
		}
		b, err := s.createBackup(ctx, user)
		if err != nil {
			s.log.Error("automatic backup failed", "user_id", id, "error", err)
			continue
		}
		s.log.Info("automatic backup ready", "user_id", id, "backup_id", b.ID)
		if user.Email != "" {
			s.sendEmail(user.Email, "Your Boond backup is ready", "An automatic backup is ready in Settings → Backups.")
		}
		s.pruneBackups(ctx, id)
	}
}

func (s *Server) pruneBackups(ctx context.Context, userID int64) {
	if s.cfg.BackupRetention < 1 {
		return
	}
	items, err := s.store.ListBackups(ctx, userID)
	if err != nil {
		return
	}
	for i, b := range items {
		if i < s.cfg.BackupRetention {
			continue
		}
		for _, ext := range []string{"html", "csv", "zip"} {
			_ = s.blobs.Delete(fmt.Sprintf("backups/%d/%s/backup.%s", userID, b.ID, ext))
		}
		if b.Destination != "" && b.Destination != "local" {
			if client, err := s.s3ForBackupDestination(ctx, userID, b.Destination); err == nil && client != nil {
				_ = client.DeleteBackup(ctx, userID, b.ID)
			}
		}
		_ = s.store.DeleteBackup(ctx, userID, b.ID)
	}
}
