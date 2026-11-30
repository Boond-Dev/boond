package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/domain"
)

var backupIDRe = regexp.MustCompile(`^[0-9a-f]{24}$`)

func (s *Server) backupsList(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.store.ListBackups(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) backupGenerate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if strings.EqualFold(r.Header.Get("Purpose"), "prefetch") || strings.EqualFold(r.Header.Get("Sec-Purpose"), "prefetch") {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if s.blobs == nil {
		s.fail(w, r, domain.Internal(errors.New("storage is not configured")))
		return
	}
	if latest, err := s.store.LatestBackup(r.Context(), u.ID); err == nil && time.Since(latest.Created.Time) < 10*time.Minute {
		s.writeBackupAccepted(w, r, latest.ID)
		return
	}
	b, err := s.createBackup(r.Context(), u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if u.Email != "" {
		link := strings.TrimRight(s.cfg.AppURL.String(), "/") + "/settings/backups"
		s.sendEmail(u.Email, "Your Boond backup is ready", "Your backup is ready to download:\n\n"+link)
	}
	s.writeBackupAccepted(w, r, b.ID)
}

func (s *Server) createBackup(ctx context.Context, u *domain.User) (*domain.Backup, error) {
	if s.blobs == nil {
		return nil, domain.Internal(errors.New("storage is not configured"))
	}
	b, err := s.store.CreateBackup(ctx, u.ID, []string{"html", "csv", "zip"})
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*domain.Backup, error) {
		_ = s.store.FinishBackup(ctx, u.ID, b.ID, 0, err.Error())
		return nil, err
	}
	items, err := s.store.ExportRaindrops(ctx, u.ID, 0, "", "sort", nil)
	if err != nil {
		return fail(err)
	}
	collections, err := s.store.ExportCollections(ctx, u.ID)
	if err != nil {
		return fail(err)
	}
	htmlBody, csvBody, err := s.exportBuffers(items, collections)
	if err != nil {
		return fail(err)
	}
	manifest, err := buildBackupManifest(u, items, collections)
	if err != nil {
		return fail(err)
	}
	zipBody, err := backupZip(map[string][]byte{
		"backup.html": htmlBody.Bytes(),
		"backup.csv":  csvBody.Bytes(),
		"backup.json": manifest,
	})
	if err != nil {
		return fail(err)
	}
	var total int64
	for _, part := range []struct {
		name string
		data []byte
	}{
		{"backup.html", htmlBody.Bytes()},
		{"backup.csv", csvBody.Bytes()},
		{"backup.zip", zipBody},
	} {
		key := fmt.Sprintf("backups/%d/%s/%s", u.ID, b.ID, part.name)
		n, err := s.blobs.Put(key, strings.NewReader(string(part.data)), s.cfg.ExportMaxBytes)
		if err != nil {
			return fail(domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "backup too large"))
		}
		total += n
	}
	if err := s.store.FinishBackup(ctx, u.ID, b.ID, total, ""); err != nil {
		return nil, err
	}
	if s.s3 != nil {
		if err := s.s3.UploadBackup(ctx, u.ID, b.ID, zipBody); err != nil {
			s.log.Error("upload backup to s3", "user_id", u.ID, "backup_id", b.ID, "error", err)
		}
	}
	return b, nil
}

func backupZip(parts map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"backup.json", "backup.html", "backup.csv"} {
		data, ok := parts[name]
		if !ok {
			continue
		}
		f, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Server) writeBackupAccepted(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "jobId": id})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("We will send you an email with the export file when it is ready.\n"))
}

func (s *Server) backupDownload(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id := pathParam(r, "id")
	format := strings.ToLower(pathParam(r, "format"))
	if !backupIDRe.MatchString(id) {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	if format != "html" && format != "csv" && format != "zip" {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	b, err := s.store.GetBackup(r.Context(), u.ID, id)
	if err != nil || b.Status != "ready" {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	if s.blobs == nil {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	key := fmt.Sprintf("backups/%d/%s/backup.%s", u.ID, id, format)
	var body io.Reader
	var size int64
	if f, n, err := s.blobs.Open(key); err == nil {
		defer f.Close()
		body, size = f, n
	} else if format == "zip" && s.s3 != nil {
		data, err := s.s3.DownloadBackup(r.Context(), u.ID, id)
		if err != nil {
			s.fail(w, r, domain.NotFound("backup not found"))
			return
		}
		body, size = bytes.NewReader(data), int64(len(data))
	} else {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="boond-backup-`+id+`.`+format+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	switch format {
	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	case "zip":
		w.Header().Set("Content-Type", "application/zip")
	}
	_, _ = io.Copy(w, io.LimitReader(body, size))
}
