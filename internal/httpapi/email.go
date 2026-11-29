package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/domain"
)

func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if u, err := s.store.GetUserByLogin(r.Context(), req.Email); err == nil {
		_, _ = s.store.CreateEmailToken(r.Context(), u.ID, "reset", u.Email, nil, time.Hour)
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) recoverPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if len(req.Password) < 8 {
		s.fail(w, r, domain.Validation("password", "password must be at least 8 characters"))
		return
	}
	tok, err := s.store.ConsumeEmailToken(r.Context(), req.Token, "reset")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	if err := s.store.SetPasswordHash(r.Context(), tok.UserID, hash); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	_ = s.store.RevokeAllSessions(r.Context(), tok.UserID)
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "email": tok.Email})
}

func (s *Server) confirmEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	tok, err := s.store.ConsumeEmailToken(r.Context(), req.Token, "confirm")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.SetEmailConfirmed(r.Context(), tok.UserID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) sendEmailConfirm(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if u.EmailConfirmed {
		writeJSON(w, http.StatusOK, map[string]any{"result": true})
		return
	}
	_, err := s.store.CreateEmailToken(r.Context(), u.ID, "confirm", u.Email, nil, 24*time.Hour)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}
