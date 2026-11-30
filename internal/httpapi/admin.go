package httpapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/config"
	"github.com/driftywinds/boond/internal/domain"
	"github.com/go-chi/chi/v5"
)

func (s *Server) adminRoutes(r chi.Router) {
	r.Get("/", s.adminIndex)
	r.Get("/login", s.adminLoginPage)
	r.Post("/login", s.adminLogin)
	r.Get("/logout", s.adminLogout)
	r.Get("/api/users", s.adminListUsers)
	r.Post("/api/users", s.adminCreateUser)
	r.Put("/api/users/{id}", s.adminUpdateUser)
	r.Delete("/api/users/{id}", s.adminDeleteUser)
	r.Get("/api/settings", s.adminGetSettings)
	r.Put("/api/settings", s.adminSaveSettings)
	r.Get("/api/backups", s.adminListBackups)
	r.Get("/api/backups/{id}/download", s.adminDownloadBackup)
	r.Delete("/api/backups/{id}", s.adminDeleteBackup)
	r.Get("/api/dump", s.adminDump)
}

func (s *Server) adminIndex(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	if u == nil {
		s.adminLoginPage(w, r)
		return
	}
	if !u.Admin {
		// A normal user may already have a session cookie. Send them to the
		// admin login instead of showing a bare 403, so they can authenticate
		// with an administrator account and replace that session.
		http.Redirect(w, r, "/admin/login?error=notadmin", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	page := strings.ReplaceAll(adminPanelHTML, "__ADMIN_USER__", htmlEscape(u.Name))
	_, _ = w.Write([]byte(page))
}

func (s *Server) adminLoginPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(adminLoginHTML))
}

func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/login?error=invalid", http.StatusSeeOther)
		return
	}
	login := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	u, err := s.store.GetUserByLogin(r.Context(), login)
	if err != nil || !u.Admin || !auth.VerifyPassword(u.PasswordHash, password) {
		http.Redirect(w, r, "/admin/login?error=invalid", http.StatusSeeOther)
		return
	}
	if u.TFA.Enabled {
		// Complete the normal TFA login in the app, then the existing admin
		// session is accepted by /admin.
		http.Redirect(w, r, "/admin/login?error=tfa", http.StatusSeeOther)
		return
	}
	if err := s.issueSession(w, r, u.ID); err != nil {
		http.Error(w, "could not create session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Server) adminLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.cfg.CookieName); err == nil && c.Value != "" {
		_ = s.store.RevokeSession(r.Context(), c.Value)
	}
	s.clearSessionCookie(w)
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*domain.User, bool) {
	u := userFrom(r.Context())
	if u == nil || !u.Admin {
		s.fail(w, r, domain.Unauthorized("admin access required"))
		return nil, false
	}
	return u, true
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	items, err := s.store.AdminListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items})
}

type adminUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Password string `json:"password"`
	Admin    *bool  `json:"admin"`
}

func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var req adminUserRequest
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !usernameRe.MatchString(req.Name) {
		s.fail(w, r, domain.Validation("name", "invalid username"))
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		s.fail(w, r, domain.Validation("email", "invalid email"))
		return
	}
	if len(req.Password) < 8 {
		s.fail(w, r, domain.Validation("password", "password must be at least 8 characters"))
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	u, err := s.store.CreateUser(r.Context(), req.Name, req.Email, req.FullName, hash, s.cfg.UserQuotaBytes)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Admin != nil && *req.Admin {
		_ = s.store.SetAdmin(r.Context(), u.ID, true)
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "item": u})
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		s.fail(w, r, domain.Validation("id", "invalid user id"))
		return
	}
	var req adminUserRequest
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	u, err := s.store.GetUserByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) != "" {
		if !usernameRe.MatchString(req.Name) {
			s.fail(w, r, domain.Validation("name", "invalid username"))
			return
		}
		u.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.Email) != "" {
		email := strings.ToLower(strings.TrimSpace(req.Email))
		if _, err := mail.ParseAddress(email); err != nil {
			s.fail(w, r, domain.Validation("email", "invalid email"))
			return
		}
		u.Email = email
	}
	if strings.TrimSpace(req.FullName) != "" {
		u.FullName = strings.TrimSpace(req.FullName)
	}
	if req.Admin != nil {
		if id == actor.ID && !*req.Admin {
			s.fail(w, r, domain.Validation("admin", "you cannot remove your own admin access"))
			return
		}
		u.Admin = *req.Admin
	}
	if err := s.store.SaveUser(r.Context(), u); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Password != "" {
		if len(req.Password) < 8 {
			s.fail(w, r, domain.Validation("password", "password must be at least 8 characters"))
			return
		}
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if err := s.store.SetPasswordHash(r.Context(), id, hash); err != nil {
			s.fail(w, r, err)
			return
		}
		_ = s.store.RevokeAllSessions(r.Context(), id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		s.fail(w, r, domain.Validation("id", "invalid user id"))
		return
	}
	if id == actor.ID {
		s.fail(w, r, domain.Validation("id", "you cannot delete your own account"))
		return
	}
	if err := s.store.AdminDeleteUser(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) adminGetSettings(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	overrides, err := s.store.Settings(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(config.EditableEnv))
	for _, key := range config.EditableEnv {
		items = append(items, map[string]any{
			"key": key, "value": os.Getenv(key), "overridden": overrides[key] != "",
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items})
}

func (s *Server) adminSaveSettings(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var values map[string]*string
	if err := decodeJSON(r, &values); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	for key, value := range values {
		if !config.IsEditableEnv(key) {
			s.fail(w, r, domain.Validation("key", "not editable: "+key))
			return
		}
		if value == nil {
			_ = s.store.DeleteSetting(r.Context(), key)
			continue
		}
		if err := s.store.SetSetting(r.Context(), key, *value); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "restartRequired": true})
}

func (s *Server) adminListBackups(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	items, err := s.store.AdminListBackups(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "items": items})
}

func (s *Server) adminDownloadBackup(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id := chi.URLParam(r, "id")
	b, userID, err := s.store.AdminBackup(r.Context(), id)
	if err != nil || b.Status != "ready" {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	key := fmt.Sprintf("backups/%d/%s/backup.zip", userID, id)
	var body []byte
	if s.blobs == nil {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	if f, _, err := s.blobs.Open(key); err == nil {
		defer f.Close()
		body, err = io.ReadAll(f)
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
	} else if s.s3 != nil {
		body, err = s.s3.DownloadBackup(r.Context(), userID, id)
		if err != nil {
			s.fail(w, r, domain.NotFound("backup not found"))
			return
		}
	} else {
		s.fail(w, r, domain.NotFound("backup not found"))
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="boond-backup-`+id+`.zip"`)
	_, _ = w.Write(body)
}

func (s *Server) adminDeleteBackup(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id := chi.URLParam(r, "id")
	userID, err := s.store.AdminDeleteBackup(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.blobs != nil {
		for _, ext := range []string{"html", "csv", "zip"} {
			_ = s.blobs.Delete(fmt.Sprintf("backups/%d/%s/backup.%s", userID, id, ext))
		}
	}
	if s.s3 != nil {
		_ = s.s3.DeleteBackup(r.Context(), userID, id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) adminDump(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	path, err := exec.LookPath("pg_dump")
	if err != nil {
		s.fail(w, r, domain.Unsupported("pg_dump is not installed in this image"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--dbname="+s.cfg.DatabaseURL, "--no-owner", "--no-acl")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	w.Header().Set("Content-Type", "application/sql")
	w.Header().Set("Content-Disposition", `attachment; filename="boond-`+time.Now().UTC().Format("20060102-150405")+`.sql"`)
	if err := cmd.Start(); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	if _, err := io.Copy(w, stdout); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return
	}
	if err := cmd.Wait(); err != nil {
		s.log.Error("pg_dump failed", "error", err, "stderr", stderr.String())
	}
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;")
	return r.Replace(s)
}
