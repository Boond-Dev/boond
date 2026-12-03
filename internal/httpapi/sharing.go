package httpapi

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/boond-dev/server/internal/domain"
)

func (s *Server) sharingList(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if id <= 0 {
		s.fail(w, r, domain.Validation("id", "system collections cannot be shared"))
		return
	}
	items, err := s.store.SharingList(r.Context(), u.ID, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items})
}

func (s *Server) sharingInvite(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var body struct {
		Role   string   `json:"role"`
		Emails []string `json:"emails"`
		Link   bool     `json:"link"`
		Rotate bool     `json:"rotate"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if body.Role == "" {
		body.Role = "member"
	}
	emails, tokens, token, err := s.store.CreateInvite(r.Context(), u.ID, id, body.Role, body.Emails, body.Rotate)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if token != "" {
		link := strings.TrimRight(s.cfg.AppURL.String(), "/") + "/join/" + url.PathEscape(token)
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "link": link, "role": body.Role})
		return
	}
	links := make([]string, 0, len(tokens))
	for i, inviteToken := range tokens {
		link := strings.TrimRight(s.cfg.AppURL.String(), "/") + "/join/" + url.PathEscape(inviteToken)
		links = append(links, link)
		if i < len(emails) {
			s.sendEmail(emails[i], "You were invited to a Boond collection", "Join the shared collection:\n\n"+link)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "emails": emails, "links": links, "role": body.Role})
}

func (s *Server) sharingUnshare(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.Unshare(r.Context(), u.ID, id); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) sharingUpdateUser(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	target, err := parseID(r, "userId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if body.Role == "" {
		// The Raindrop client removes a collaborator by PUT-ing an empty role.
		if err := s.store.RemoveShare(r.Context(), u.ID, id, target); err != nil {
			s.fail(w, r, err)
			return
		}
	} else if err := s.store.UpdateShareRole(r.Context(), u.ID, id, target, body.Role); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) sharingRemoveUser(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	target, err := parseID(r, "userId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.RemoveShare(r.Context(), u.ID, id, target); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) joinByToken(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	token := r.URL.Query().Get("token")
	if token == "" {
		s.fail(w, r, domain.Validation("token", "token is required"))
		return
	}
	cid, _, err := s.store.JoinByToken(r.Context(), u.ID, token)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "cId": cid})
}

func (s *Server) joinCollection(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &body); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	role, err := s.store.JoinCollection(r.Context(), u.ID, id, body.Token)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "role": role})
}
