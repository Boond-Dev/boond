package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image/png"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/domain"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

func (s *Server) tfaLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if s.isForm(r) {
		_ = r.ParseForm()
		req.Code = r.FormValue("code")
	} else if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	token := pathParam(r, "challenge")
	claims, err := auth.VerifyToken(s.cfg.JWTSecret, "boond-tfa", token)
	if err != nil {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	ch, err := s.store.GetTFAChallenge(r.Context(), claims.ID)
	if err != nil || ch.Used != nil || time.Now().After(ch.Expires) {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	if ch.Locked != nil && ch.Locked.After(time.Now()) {
		s.fail(w, r, domain.NewError(http.StatusTooManyRequests, "tfa_locked", "too many attempts"))
		return
	}
	u, err := s.store.GetUserByID(r.Context(), ch.UserID)
	if err != nil {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	if !s.verifyTFA(r, u, req.Code) {
		s.store.FailTFAChallenge(r.Context(), ch.JTI)
		s.fail(w, r, domain.Unauthorized("invalid code"))
		return
	}
	if err := s.store.ConsumeTFAChallenge(r.Context(), ch.JTI); err != nil {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	if err := s.issueSession(w, r, u.ID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	if s.isForm(r) {
		http.Redirect(w, r, s.safeAppRedirect(ch.Redirect), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) tfaDisableAtLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if s.isForm(r) {
		_ = r.ParseForm()
		req.Code = r.FormValue("code")
	} else if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	token := pathParam(r, "challenge")
	claims, err := auth.VerifyToken(s.cfg.JWTSecret, "boond-tfa", token)
	if err != nil {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	ch, err := s.store.GetTFAChallenge(r.Context(), claims.ID)
	if err != nil || ch.Used != nil || time.Now().After(ch.Expires) {
		s.fail(w, r, domain.Unauthorized("invalid challenge"))
		return
	}
	u, err := s.store.GetUserByID(r.Context(), ch.UserID)
	if err != nil || !s.verifyTFA(r, u, req.Code) {
		s.store.FailTFAChallenge(r.Context(), ch.JTI)
		s.fail(w, r, domain.Unauthorized("invalid code"))
		return
	}
	_ = s.store.ConsumeTFAChallenge(r.Context(), ch.JTI)
	if err := s.store.DisableTFA(r.Context(), u.ID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	if s.isForm(r) {
		http.Redirect(w, r, s.cfg.AppURL.String(), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) tfaSetup(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if u.TFA.Enabled {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "enabled": true})
		return
	}
	pending := u.TOTPPending
	if pending == "" {
		key, err := totp.Generate(totp.GenerateOpts{Issuer: "Boond", AccountName: u.Email})
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		sealed, err := auth.Seal(s.cfg.JWTSecret, key.Secret())
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if err := s.store.SetTFAPending(r.Context(), u.ID, sealed); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		pending = sealed
		u.TOTPPending = sealed
	}
	secret, err := auth.Open(s.cfg.JWTSecret, pending)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	uri := fmt.Sprintf("otpauth://totp/Boond:%s?secret=%s&issuer=Boond", url.QueryEscape(u.Email), secret)
	img, err := qrPNG(uri)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"result": true, "secret": secret,
		"qrCode": "data:image/png;base64," + base64.StdEncoding.EncodeToString(img),
	})
}

func qrPNG(uri string) ([]byte, error) {
	key, err := otp.NewKeyFromURL(uri)
	if err != nil {
		return nil, err
	}
	img, err := key.Image(240, 240)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (s *Server) tfaEnable(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if u.TOTPPending == "" {
		s.fail(w, r, domain.Validation("code", "no pending 2FA setup"))
		return
	}
	secret, err := auth.Open(s.cfg.JWTSecret, u.TOTPPending)
	if err != nil || !totp.Validate(req.Code, secret) {
		s.fail(w, r, domain.Unauthorized("invalid code"))
		return
	}
	var codes []string
	var hashes []string
	for i := 0; i < 10; i++ {
		code, err := auth.NewRecoveryCode()
		if err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		codes = append(codes, code)
		hashes = append(hashes, recoveryHash(code))
	}
	sealed, _ := auth.Seal(s.cfg.JWTSecret, secret)
	if err := s.store.EnableTFA(r.Context(), u.ID, sealed, hashes); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	fresh, err := s.store.GetUserByID(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"result": true, "user": fresh, "recoveryCode": codes[0], "recoveryCodes": codes,
	})
}

func (s *Server) tfaDisable(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	if !u.TFA.Enabled || !s.verifyTFA(r, u, req.Code) {
		s.fail(w, r, domain.Unauthorized("invalid code"))
		return
	}
	if err := s.store.DisableTFA(r.Context(), u.ID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func (s *Server) verifyTFA(r *http.Request, u *domain.User, code string) bool {
	code = strings.TrimSpace(code)
	if code == "" {
		return false
	}
	if u.TOTPSecret != "" {
		if secret, err := auth.Open(s.cfg.JWTSecret, u.TOTPSecret); err == nil && totp.Validate(code, secret) {
			return true
		}
	}
	ok, _ := s.store.UseRecoveryCode(r.Context(), u.ID, recoveryHash(code))
	return ok
}

func recoveryHash(code string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}

func (s *Server) jwtHandoff(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	done := r.URL.Query().Get("done_uri")
	if done == "" || !s.doneURIAllowed(done) {
		s.fail(w, r, domain.Validation("done_uri", "invalid done_uri"))
		return
	}
	token, _, err := auth.MintToken(s.cfg.JWTSecret, "boond-login", u.ID, "", 60*time.Second)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	http.Redirect(w, r, done+sepQuery(done)+"token="+url.QueryEscape(token), http.StatusFound)
}

func (s *Server) jwtExchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.fail(w, r, domain.Validation("body", "invalid JSON body"))
		return
	}
	claims, err := auth.VerifyToken(s.cfg.JWTSecret, "boond-login", req.Token)
	if err != nil {
		s.fail(w, r, domain.Unauthorized("invalid token"))
		return
	}
	if err := s.store.MarkJWTUsed(r.Context(), claims.UserID, claims.ID, claims.ExpiresAt.Time); err != nil {
		s.fail(w, r, domain.Unauthorized("token already used"))
		return
	}
	u, err := s.store.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		s.fail(w, r, domain.Unauthorized("invalid token"))
		return
	}
	if err := s.issueSession(w, r, u.ID); err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "user": u})
}

func (s *Server) doneURIAllowed(raw string) bool {
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	for _, allowed := range s.cfg.JWTDoneURIs {
		a, err := url.Parse(allowed)
		if err != nil {
			continue
		}
		if strings.EqualFold(u.Scheme, a.Scheme) && strings.EqualFold(u.Host, a.Host) {
			return true
		}
	}
	return false
}
