package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/boond-dev/server/internal/domain"
)

func (s *Server) highlightsList(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cid := int64(0)
	if raw := pathParam(r, "collectionId"); raw != "" {
		id, err := parseID(r, "collectionId")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		cid = id
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perpage, _ := strconv.Atoi(r.URL.Query().Get("perpage"))
	nested := r.URL.Query().Get("nested") == "true"
	items, total, err := s.store.ListHighlights(r.Context(), u.ID, cid, page, perpage, nested)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items, "count": total})
}

func (s *Server) exportHighlights(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.store.GetRaindrop(r.Context(), u.ID, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	format := strings.TrimPrefix(pathParam(r, "format"), ".")
	if format == "" {
		if strings.HasSuffix(r.URL.Path, ".csv") {
			format = "csv"
		} else {
			format = "txt"
		}
	}
	filename := fmt.Sprintf("highlights-%d.%s", id, format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"text", "note", "color", "created"})
		for _, h := range item.Highlights {
			_ = cw.Write([]string{csvSafe(h.Text), csvSafe(h.Note), csvSafe(h.Color), h.Created.UTC().Format("2006-01-02T15:04:05.000Z")})
		}
		cw.Flush()
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for _, h := range item.Highlights {
		_, _ = fmt.Fprintln(w, h.Text)
		if h.Note != "" {
			_, _ = fmt.Fprintf(w, "Note: %s\n", h.Note)
		}
		_, _ = fmt.Fprintln(w)
	}
}

func (s *Server) mergeCollections(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		To  int64   `json:"to"`
		IDs []int64 `json:"ids"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if len(body.IDs) == 0 || len(body.IDs) > 100 || body.To == 0 {
		s.fail(w, r, domain.Validation("body", "to and 1–100 ids are required"))
		return
	}
	moved, err := s.store.MergeCollections(r.Context(), u.ID, body.To, body.IDs)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "modified": moved})
}
