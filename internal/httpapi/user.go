package httpapi

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strings"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/domain"
	"github.com/driftywinds/boond/internal/platform"
)

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "user": u})
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	m, err := s.decodeMap(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if raw, ok := m["fullName"]; ok {
		var v string
		if json.Unmarshal(raw, &v) != nil || strings.TrimSpace(v) == "" {
			s.fail(w, r, domain.Validation("fullName", "fullName is required"))
			return
		}
		u.FullName = strings.TrimSpace(v)
	}
	if raw, ok := m["name"]; ok {
		var v string
		if json.Unmarshal(raw, &v) != nil || !usernameRe.MatchString(v) {
			s.fail(w, r, domain.Validation("name", "invalid username"))
			return
		}
		u.Name = v
	}
	if raw, ok := m["email"]; ok {
		var v string
		if json.Unmarshal(raw, &v) != nil {
			s.fail(w, r, domain.Validation("email", "invalid email"))
			return
		}
		v = strings.ToLower(strings.TrimSpace(v))
		if _, err := mail.ParseAddress(v); err != nil {
			s.fail(w, r, domain.Validation("email", "invalid email"))
			return
		}
		if v != u.Email {
			u.Email = v
			u.EmailMD5 = platform.EmailMD5(v)
			u.EmailConfirmed = false
		}
	}
	if raw, ok := m["avatar"]; ok {
		var v string
		if json.Unmarshal(raw, &v) == nil {
			u.Avatar = v
		}
	}
	if raw, ok := m["config"]; ok {
		var cfg map[string]any
		if err := json.Unmarshal(raw, &cfg); err != nil {
			s.fail(w, r, domain.Validation("config", "invalid config"))
			return
		}
		if u.Config == nil {
			u.Config = map[string]any{}
		}
		for k, v := range cfg {
			u.Config[k] = v
		}
	}
	var groups *[]domain.Group
	if raw, ok := m["groups"]; ok {
		var g []domain.Group
		if err := json.Unmarshal(raw, &g); err != nil {
			s.fail(w, r, domain.Validation("groups", "invalid groups"))
			return
		}
		groups = &g
	}
	newPassword := ""
	if raw, ok := m["newpassword"]; ok {
		_ = json.Unmarshal(raw, &newPassword)
	}
	if newPassword != "" {
		var old string
		if raw, ok := m["oldpassword"]; ok {
			_ = json.Unmarshal(raw, &old)
		}
		if !auth.VerifyPassword(u.PasswordHash, old) {
			s.fail(w, r, domain.Validation("oldpassword", "oldpassword incorrect"))
			return
		}
		hash, err := auth.HashPassword(newPassword)
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		u.PasswordHash = hash
	}
	if err := s.store.SaveUser(r.Context(), u); err != nil {
		s.fail(w, r, err)
		return
	}
	if groups != nil {
		if err := s.store.ReplaceGroups(r.Context(), u.ID, *groups); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	fresh, err := s.store.GetUserByID(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "user": fresh})
}

func (s *Server) userStats(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	st, err := s.store.Stats(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) subscription(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"result": true, "plan": "boond", "status": "active", "pro": true,
		"gateway": map[string]any{}, "links": map[string]any{},
		"currentPeriodEnd": nil, "cancelAtPeriodEnd": false,
	})
}

func (s *Server) iapStub(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "valid": false})
}
