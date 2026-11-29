package httpapi

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"

	"github.com/driftywinds/boond/internal/domain"
	"github.com/driftywinds/boond/internal/platform"
)

type raindropPayload struct {
	Link         *string                 `json:"link"`
	Title        *string                 `json:"title"`
	Excerpt      *string                 `json:"excerpt"`
	Note         *string                 `json:"note"`
	Type         *string                 `json:"type"`
	Cover        *string                 `json:"cover"`
	Tags         *[]string               `json:"tags"`
	Media        *[]domain.Media         `json:"media"`
	Important    *bool                   `json:"important"`
	CollectionID *int64                  `json:"collectionId"`
	Collection   *domain.Ref             `json:"collection"`
	Order        *float64                `json:"order"`
	Removed      *bool                   `json:"removed"`
	Reminder     *domain.Reminder        `json:"reminder"`
	Created      *domain.Time            `json:"created"`
	PleaseParse  json.RawMessage         `json:"pleaseParse"`
	Highlights   []domain.HighlightInput `json:"highlights"`
}

func (p raindropPayload) input() domain.RaindropInput {
	in := domain.RaindropInput{
		Link: p.Link, Title: p.Title, Excerpt: p.Excerpt, Note: p.Note, Type: p.Type,
		Cover: p.Cover, Tags: p.Tags, Media: p.Media, Important: p.Important,
		CollectionID: p.CollectionID, Order: p.Order, Removed: p.Removed,
		Reminder: p.Reminder, Created: p.Created, Highlights: p.Highlights,
	}
	if p.Collection != nil && p.CollectionID == nil {
		id := p.Collection.ID
		in.CollectionID = &id
	}
	if len(p.PleaseParse) > 0 && string(p.PleaseParse) != "null" {
		in.PlayParse = true
	}
	return in
}

func (s *Server) listRaindrops(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	collectionID, err := parseID(r, "collectionId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	perpage, _ := strconv.Atoi(q.Get("perpage"))
	nested := q.Get("nested") == "true" || q.Get("nested") == "1"
	items, count, err := s.store.ListRaindrops(r.Context(), u.ID, collectionID, q.Get("search"), q.Get("sort"), page, perpage, nested)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if q.Get("search") != "" && !s.store.RecentSearchRecent(r.Context(), u.ID, collectionID, q.Get("search")) {
		_ = s.store.RecordRecentSearch(r.Context(), u.ID, collectionID, q.Get("search"))
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items, "count": count})
}

func (s *Server) getRaindrop(w http.ResponseWriter, r *http.Request) {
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
	if _, ok := r.URL.Query()["html"]; ok {
		item.HTML = html.EscapeString(item.Excerpt)
	}
	writeOK(w, item)
}

func (s *Server) createRaindrop(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var p raindropPayload
	if err := decodeJSON(r, &p); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	item, err := s.store.CreateRaindrop(r.Context(), u.ID, p.input())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "item": item})
}

func (s *Server) updateRaindrop(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p raindropPayload
	if err := decodeJSON(r, &p); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	item, err := s.store.UpdateRaindrop(r.Context(), u.ID, id, p.input())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "item": item})
}

func (s *Server) deleteRaindrop(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteRaindrop(r.Context(), u.ID, id); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) batchUpdateRaindrops(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cid, err := parseID(r, "collectionId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.decodeMap(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var ids []int64
	if raw, ok := m["ids"]; ok {
		_ = json.Unmarshal(raw, &ids)
		delete(m, "ids")
	}
	if raw, ok := m["set"]; ok {
		var set map[string]json.RawMessage
		if json.Unmarshal(raw, &set) == nil {
			for k, v := range set {
				m[k] = v
			}
		}
		delete(m, "set")
	}
	body, _ := json.Marshal(m)
	var p raindropPayload
	if err := json.Unmarshal(body, &p); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	danger := r.URL.Query().Get("dangerAll") == "true" || r.URL.Query().Get("dangerAll") == "1"
	n, err := s.store.BatchUpdateRaindrops(r.Context(), u.ID, cid, ids, danger, r.URL.Query().Get("search"), p.input())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "modified": n})
}

func (s *Server) batchDeleteRaindrops(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cid, err := parseID(r, "collectionId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	danger := r.URL.Query().Get("dangerAll") == "true" || r.URL.Query().Get("dangerAll") == "1"
	n, err := s.store.BatchDeleteRaindrops(r.Context(), u.ID, cid, body.IDs, danger, r.URL.Query().Get("search"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "modified": n})
}

func (s *Server) raindropsLinks(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	body, err := s.store.Links(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write([]byte(body))
}

func (s *Server) recentSearches(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.store.RecentSearches(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) clearRecentSearches(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	n, err := s.store.ClearRecentSearches(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "modified": n})
}

func (s *Server) suggest(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "item": map[string]any{
		"collections": []any{}, "tags": []string{}, "new_tags": []string{},
	}})
}

func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src * data:; style-src 'unsafe-inline'; frame-ancestors 'self'")
	_, _ = fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>%s</title><article style="max-width:48rem;margin:2rem auto;font-family:system-ui"><h1>%s</h1><p>%s</p><a href="%s" rel="noopener">Open original</a></article>`,
		html.EscapeString(item.Title), html.EscapeString(item.Title), html.EscapeString(item.Excerpt), html.EscapeString(item.Link))
}

func (s *Server) urlExists(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var urls []string
	if r.Method == http.MethodGet {
		if v := r.URL.Query().Get("url"); v != "" {
			urls = []string{v}
		}
	} else {
		var body struct {
			URLs []string `json:"urls"`
		}
		if err := decodeJSON(r, &body); err == nil {
			urls = body.URLs
		}
	}
	if len(urls) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "ids": []int64{}, "duplicates": []any{}})
		return
	}
	if len(urls) > 1000 {
		urls = urls[:1000]
	}
	matches, err := s.store.FindURLs(r.Context(), u.ID, urls)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	inputByKey := map[string]string{}
	for _, raw := range urls {
		if n, err := platform.NormalizeURL(raw); err == nil {
			inputByKey[n.DuplicateKey] = raw
		}
	}
	ids := []int64{}
	dups := []map[string]any{}
	for _, m := range matches {
		ids = append(ids, m.ID)
		link := m.Link
		if v, ok := inputByKey[m.Key]; ok {
			link = v
		}
		dups = append(dups, map[string]any{"link": link, "_id": m.ID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "ids": ids, "duplicates": dups})
}
