package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/driftywinds/boond/internal/domain"
)

func (s *Server) listTags(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	collectionID := int64(0)
	if raw := pathParam(r, "collectionId"); raw != "" {
		id, err := parseID(r, "collectionId")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		collectionID = id
	}
	nested := r.URL.Query().Get("nested") == "true" || r.URL.Query().Get("nested") == "1"
	items, err := s.store.ListTags(r.Context(), u.ID, collectionID, nested)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if r.URL.Query().Get("tagsSort") == "_id" {
		// Already name-ordered as a tiebreaker; sort lexically for this mode.
		for i := 0; i < len(items); i++ {
			for j := i + 1; j < len(items); j++ {
				if strings.ToLower(items[j].ID) < strings.ToLower(items[i].ID) {
					items[i], items[j] = items[j], items[i]
				}
			}
		}
	}
	writeItems(w, items)
}

func (s *Server) recentTags(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.store.RecentTags(r.Context(), u.ID, 20)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) renameTags(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Tags    []string `json:"tags"`
		Tag     string   `json:"tag"`
		Replace string   `json:"replace"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	names := body.Tags
	if body.Tag != "" {
		names = append(names, body.Tag)
	}
	collectionID := int64(0)
	if raw := pathParam(r, "collectionId"); raw != "" {
		id, err := parseID(r, "collectionId")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		collectionID = id
	}
	if err := s.store.RenameTags(r.Context(), u.ID, collectionID, names, body.Replace); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) deleteTags(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Tags []string `json:"tags"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	collectionID := int64(0)
	if raw := pathParam(r, "collectionId"); raw != "" {
		id, err := parseID(r, "collectionId")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		collectionID = id
	}
	if err := s.store.DeleteTags(r.Context(), u.ID, collectionID, body.Tags); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) legacyTagDelete(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	name := r.URL.Query().Get("tag")
	if err := s.store.DeleteTags(r.Context(), u.ID, 0, []string{name}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) filters(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	collectionID := int64(0)
	if raw := pathParam(r, "collectionId"); raw != "" {
		id, err := parseID(r, "collectionId")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		collectionID = id
	}
	nested := r.URL.Query().Get("nested") == "true" || r.URL.Query().Get("nested") == "1"
	f, err := s.store.Filters(r.Context(), u.ID, collectionID, r.URL.Query().Get("search"), nested)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) mergeTags(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Tags    []string `json:"tags"`
		Replace string   `json:"replace"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	// Kept for symmetry with the documented merge endpoint; the handler for
	// PUT /tags/{collectionId} accepts multiple tags already.
	s.fail(w, r, domain.Unsupported("use PUT /tags/{collectionId}"))
}

var _ = json.Marshal
