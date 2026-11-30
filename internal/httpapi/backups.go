package httpapi

import (
	"archive/zip"
	"bytes"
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
	b, err := s.store.CreateBackup(r.Context(), u.ID, []string{"html", "csv", "zip"})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	items, err := s.store.ExportRaindrops(r.Context(), u.ID, 0, "", "sort", nil)
	if err != nil {
		_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, 0, err.Error())
		s.fail(w, r, err)
		return
	}
	collections, err := s.store.ExportCollections(r.Context(), u.ID)
	if err != nil {
		_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, 0, err.Error())
		s.fail(w, r, err)
		return
	}
	htmlBody, csvBody, err := s.exportBuffers(items, collections)
	if err != nil {
		_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, 0, err.Error())
		s.fail(w, r, domain.Internal(err))
		return
	}
	manifest, err := buildBackupManifest(u, items, collections)
	if err != nil {
		_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, 0, err.Error())
		s.fail(w, r, domain.Internal(err))
		return
	}
	zipBody, err := backupZip(map[string][]byte{
		"backup.html": htmlBody.Bytes(),
		"backup.csv":  csvBody.Bytes(),
		"backup.json": manifest,
	})
	if err != nil {
		_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, 0, err.Error())
		s.fail(w, r, domain.Internal(err))
		return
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
			_ = s.store.FinishBackup(r.Context(), u.ID, b.ID, total, err.Error())
			s.fail(w, r, domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "backup too large"))
			return
		}
		total += n
	}
	if err := s.store.FinishBackup(r.Context(), u.ID, b.ID, total, ""); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeBackupAccepted(w, r, b.ID)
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
	f, size, err := s.blobs.Open(key)
	if err != nil {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	defer f.Close()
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
	_, _ = io.Copy(w, io.LimitReader(f, size))
}
