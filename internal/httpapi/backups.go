package httpapi

import (
	"net/http"

	"github.com/driftywinds/boond/internal/domain"
)

func (s *Server) backupsList(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	_ = u
	writeItems(w, []any{})
}

func (s *Server) backupGenerate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	_ = u
	// The official client ignores the body. JSON clients can request a job id.
	if r.Header.Get("Accept") == "application/json" {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "jobId": ""})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("We will send you an email with the export file when it is ready.\n"))
}

func (s *Server) backupDownload(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	s.fail(w, r, domain.NotFound("backup not found"))
}
