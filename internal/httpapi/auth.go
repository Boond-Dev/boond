package httpapi

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/domain"
	"github.com/go-chi/chi/v5"
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Redirect string `json:"redirect"`
}

type signupRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Recaptcha string `json:"recaptcha"`
}

func (s *Server) isForm(r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	mt, _, _ := mime.ParseMediaType(ct)
	return mt == "application/x-www-form-urlencoded" || mt == "multipart/form-data"
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if s.isForm(r) {
		if err := r.ParseForm(); err != nil {
			s.fail(w, r, domain.Validation("form", "invalid form"))
			return
		}
		req.Email = r.FormValue("email")
		req.Password = r.FormValue("password")
		req.Redirect = r.FormValue("redirect")
	} else if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		s.loginFailure(w, r, req.Redirect, "Email and password are required", true)
		return
	}
	user, err := s.store.GetUserByLogin(r.Context(), req.Email)
	if err != nil {
		auth.DummyVerify(req.Password)
		s.loginFailure(w, r, req.Redirect, "Invalid email or password", true)
		return
	}
	if !auth.VerifyPassword(user.PasswordHash, req.Password) {
		s.loginFailure(w, r, req.Redirect, "Invalid email or password", true)
		return
	}
	if user.TFA.Enabled {
		token, jti, err := auth.MintToken(s.cfg.JWTSecret, "boond-tfa", user.ID, req.Redirect, 5*time.Minute)
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if err := s.store.CreateTFAChallenge(r.Context(), user.ID, jti, req.Redirect, time.Now().Add(5*time.Minute)); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if s.isForm(r) {
			http.Redirect(w, r, strings.TrimRight(s.cfg.AppURL.String(), "/")+"/account/tfa?challenge="+url.QueryEscape(token), http.StatusSeeOther)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "tfa": token})
		return
	}
	if err := s.issueSession(w, r, user.ID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	if s.isForm(r) {
		http.Redirect(w, r, s.safeAppRedirect(req.Redirect), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) loginFailure(w http.ResponseWriter, r *http.Request, redirect, message string, form bool) {
	if form && s.isForm(r) {
		target := s.safeAppRedirect("/account/login")
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		http.Redirect(w, r, target+sep+"error="+url.QueryEscape(message), http.StatusSeeOther)
		return
	}
	s.fail(w, r, domain.Unauthorized(message))
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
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
	if req.Email == "" || req.Email == "0" {
		s.fail(w, r, domain.NewError(http.StatusBadRequest, "email_required", "email is required"))
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		s.fail(w, r, domain.Validation("email", "invalid email"))
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 256 {
		s.fail(w, r, domain.Validation("password", "password must be 8–256 characters"))
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	user, err := s.store.CreateUser(r.Context(), req.Name, req.Email, req.Name, hash, s.cfg.UserQuotaBytes)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.cfg.AutoConfirmEmail {
		if err := s.store.SetEmailConfirmed(r.Context(), user.ID); err == nil {
			user, _ = s.store.GetUserByID(r.Context(), user.ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "user": user})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.cfg.CookieName); err == nil && c.Value != "" {
		_ = s.store.RevokeSession(r.Context(), c.Value)
	}
	if u := userFrom(r.Context()); u != nil {
		if r.URL.Query().Has("all") {
			_ = s.store.RevokeAllSessions(r.Context(), u.ID)
		}
	}
	s.clearSessionCookie(w)
	if r.URL.Query().Has("no_redirect") {
		writeJSON(w, http.StatusOK, map[string]any{"result": true})
		return
	}
	http.Redirect(w, r, s.cfg.AppURL.String()+"/account/login", http.StatusSeeOther)
}

func (s *Server) safeAppRedirect(raw string) string {
	if raw == "" {
		return s.cfg.AppURL.String()
	}
	u, err := url.Parse(raw)
	if err != nil {
		return s.cfg.AppURL.String()
	}
	if !u.IsAbs() {
		if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
			return s.cfg.AppURL.String()
		}
		return strings.TrimRight(s.cfg.AppURL.String(), "/") + raw
	}
	if sameOrigin(u.Scheme+"://"+u.Host, s.cfg.AppURL.String()) ||
		sameOrigin(u.Scheme+"://"+u.Host, s.cfg.PublicURL.String()) {
		return u.String()
	}
	return s.cfg.AppURL.String()
}

func (s *Server) fcmDevice(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Token) == "" {
		s.fail(w, r, domain.Validation("token", "token is required"))
		return
	}
	if err := s.store.RegisterPushDevice(r.Context(), u.ID, strings.TrimSpace(body.Token), body.Platform); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) connectProvider(w http.ResponseWriter, r *http.Request) {
	s.fail(w, r, domain.Unsupported("provider connection is not configured"))
}

func (s *Server) publicUser(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(pathParam(r, "name"))
	if name == "" {
		s.fail(w, r, domain.NotFound("not found"))
		return
	}
	u, err := s.store.GetUserByUsername(r.Context(), name)
	if err != nil {
		s.fail(w, r, domain.NotFound("not found"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "user": map[string]any{
		"_id": u.ID, "name": u.Name, "fullName": u.FullName, "email_MD5": u.EmailMD5,
		"avatar": u.Avatar, "pro": true, "registered": u.Registered,
	}})
}

func (s *Server) removeAccountPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><title>Delete account</title>
<body style="font-family:system-ui;max-width:40rem;margin:4rem auto">
<h1>Delete your Boond account?</h1><p>This schedules deletion after 24 hours. Sessions are revoked immediately.</p>
<form method="post" action="/v1/user/remove"><button type="submit">Delete account</button></form></body>`))
}

func (s *Server) removeAccount(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteUser(r.Context(), u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	_ = s.store.RevokeAllSessions(r.Context(), u.ID)
	s.clearSessionCookie(w)
	http.Redirect(w, r, s.cfg.AppURL.String(), http.StatusSeeOther)
}

func (s *Server) notImplementedHandler(message string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, domain.Unsupported(message))
	}
}

func (s *Server) decodeMap(r *http.Request) (map[string]json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := decodeJSON(r, &m); err != nil {
		return nil, domain.Validation("body", "invalid JSON body")
	}
	return m, nil
}

func jsonString(m map[string]json.RawMessage, key string) (string, bool) {
	raw, ok := m[key]
	if !ok {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	return s, true
}

func jsonBool(m map[string]json.RawMessage, key string) (bool, bool) {
	raw, ok := m[key]
	if !ok {
		return false, false
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, false
	}
	return v, true
}

func jsonInt64(m map[string]json.RawMessage, key string) (int64, bool) {
	raw, ok := m[key]
	if !ok {
		return 0, false
	}
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil {
		return 0, false
	}
	return v, true
}

func jsonFloat(m map[string]json.RawMessage, key string) (float64, bool) {
	raw, ok := m[key]
	if !ok {
		return 0, false
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return 0, false
	}
	return v, true
}

func pathParam(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

func (s *Server) issueSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, _, err := auth.NewSessionToken()
	if err != nil {
		return err
	}
	if err := s.store.CreateSession(r.Context(), userID, token, time.Now().Add(s.cfg.SessionTTL), clientIP(r), r.UserAgent()); err != nil {
		return err
	}
	s.writeSessionCookie(w, token)
	return nil
}
