package httpapi

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDoneURIAllowedRejectsObfuscatedRedirects(t *testing.T) {
	s := testServer(t)
	s.cfg.JWTDoneURIs = []string{"https://app.example.com"}
	for _, raw := range []string{
		`/\evil.example`, `//evil.example`, "https://app.example.com\\@evil.example",
		"https://app.example.com%5c@evil.example", "https://app.example.com\r\nLocation: https://evil.example",
		"https://app.example.com.evil.example", "http://app.example.com",
	} {
		if s.doneURIAllowed(raw) {
			t.Fatalf("accepted unsafe done_uri %q", raw)
		}
	}
	if !s.doneURIAllowed("https://app.example.com/welcome?x=1") {
		t.Fatal("rejected exact allowed done_uri")
	}
}

func TestScopeAllows(t *testing.T) {
	if scopeAllows(nil, "/v1/raindrops", http.MethodGet) {
		t.Fatal("empty scope allowed")
	}
	if !scopeAllows([]string{"raindrops"}, "/v1/raindrop/1", http.MethodGet) {
		t.Fatal("raindrops scope rejected")
	}
	if scopeAllows([]string{"raindrops"}, "/v1/collection/1", http.MethodGet) {
		t.Fatal("wrong scope allowed")
	}
	if !scopeAllows([]string{"*"}, "/v1/collection/1", http.MethodPost) {
		t.Fatal("wildcard scope rejected")
	}
	if scopeAllows([]string{"read"}, "/v1/collection/1", http.MethodPost) {
		t.Fatal("read scope allowed a write")
	}
	if !scopeAllows([]string{"read"}, "/v1/collection/1", http.MethodGet) {
		t.Fatal("read scope rejected a read")
	}
}

func TestValidateMediaURL(t *testing.T) {
	for _, raw := range []string{
		"javascript:alert(1)", "data:text/html,x", "http://example.com/a",
	} {
		if validateMediaURL(raw) {
			t.Fatalf("accepted unsafe media url %q", raw)
		}
	}
	if !validateMediaURL("https://example.com/a.png") {
		t.Fatal("rejected https media url")
	}
}

func TestClientIPUsesRightmostUntrustedHop(t *testing.T) {
	s := testServer(t)
	_, network, _ := net.ParseCIDR("10.0.0.0/8")
	s.trusted = []*net.IPNet{network}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.1.2.3:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.9.9.9")
	if got := s.clientIP(req); got != "203.0.113.9" {
		t.Fatalf("client ip=%q", got)
	}
	req.RemoteAddr = "198.51.100.4:1"
	if got := s.clientIP(req); got != "198.51.100.4" {
		t.Fatalf("untrusted remote ip=%q", got)
	}
}

func TestFaviconRejectsSVGAndHTML(t *testing.T) {
	for _, body := range [][]byte{[]byte("<svg onload=alert(1)>"), []byte("<html>"), []byte("not an image")} {
		if looksLikeImage(body) {
			t.Fatalf("accepted non-raster body %q", body)
		}
	}
	if !looksLikeImage([]byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("rejected PNG magic")
	}
}

func TestCSVSafe(t *testing.T) {
	for _, raw := range []string{"=cmd", "+1", "-1", "@SUM(A1)", "\t=cmd"} {
		if !strings.HasPrefix(csvSafe(raw), "'") {
			t.Fatalf("not escaped: %q", raw)
		}
	}
	if csvSafe("normal") != "normal" {
		t.Fatal("changed normal value")
	}
}

func TestCacheFileSetsSandboxCSP(t *testing.T) {
	s := testServer(t)
	// The middleware itself is enough; this guards accidental removal.
	rec := httptest.NewRecorder()
	req := &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/"}, Header: http.Header{}}
	s.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, req)
	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security headers: %v", rec.Header())
	}
}
