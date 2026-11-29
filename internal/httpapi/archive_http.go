package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/driftywinds/boond/internal/archive"
)

type archiveJob struct {
	userID int64
	id     int64
	link   string
}

func (s *Server) scheduleArchive(userID, id int64, link string) {
	if s.blobs == nil || link == "" {
		return
	}
	s.archiveOnce.Do(func() {
		for i := 0; i < 4; i++ {
			go s.archiveWorker()
		}
	})
	s.archiveJobs <- archiveJob{userID: userID, id: id, link: link}
}

func (s *Server) archiveWorker() {
	for job := range s.archiveJobs {
		s.captureArchive(job)
	}
}

func (s *Server) captureArchive(job archiveJob) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	data, err := archive.Capture(ctx, job.link, archive.Options{
		MaxBytes: s.cfg.ArchiveMaxBytes, Timeout: 30 * time.Second,
	})
	if err != nil {
		status := "failed"
		switch {
		case errors.Is(err, archive.ErrInvalidOrigin):
			status = "invalid-origin"
		case errors.Is(err, archive.ErrTimeout):
			status = "invalid-timeout"
		case errors.Is(err, archive.ErrTooLarge):
			status = "invalid-size"
		}
		_ = s.store.SetArchiveStatus(context.Background(), job.userID, job.id, status, 0, "")
		return
	}
	item, err := s.store.GetRaindrop(ctx, job.userID, job.id)
	if err != nil {
		return
	}
	key := fmt.Sprintf("cache/%d/%d.html", item.User.ID, item.ID)
	n, err := s.blobs.Put(key, bytes.NewReader(data), s.cfg.ArchiveMaxBytes)
	if err != nil {
		_ = s.store.SetArchiveStatus(context.Background(), job.userID, job.id, "invalid-size", 0, "")
		return
	}
	_ = s.store.SetArchiveStatus(context.Background(), job.userID, job.id, "ready", n, key)
}
