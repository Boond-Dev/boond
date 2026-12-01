package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/boond-dev/server/internal/config"
	"github.com/boond-dev/server/internal/store"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	public, _ := url.Parse("http://localhost:8080")
	cfg := config.Config{
		PublicURL: public, APIURL: public, AppURL: public, MediaURL: public,
		CookieName: "boond_session", AllowedOrigins: []string{"http://localhost:8080"},
		MaxBodyBytes: 32 << 20, RateLimitPerMin: 1000,
	}
	return New(cfg, &store.Store{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHealth(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRoutesRequireAuth(t *testing.T) {
	s := testServer(t)
	paths := []string{
		"/v1/user", "/v1/user/stats", "/v1/collections", "/v1/collections/all",
		"/v1/collection/1000001", "/v1/raindrops/0", "/v1/raindrop/1000000001",
		"/v1/tags", "/v1/tags/0", "/v1/filters/0", "/rest/v1/user",
		"/v1/highlights", "/v1/highlights/1000001",
		"/v1/backup/0123456789abcdef01234567.html", "/v1/backups",
		"/v1/oauth/connections", "/v1/collection/1000001/lastAction",
	}
	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAdminLoginPage(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Admin console") {
		t.Fatalf("admin page status=%d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/admin/api/users", nil)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin api status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRenderRequiresConfiguration(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/render?url=https%3A%2F%2Fexample.com", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("render status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestExtensionOriginsAllowed(t *testing.T) {
	s := testServer(t)
	s.cfg.AllowedOrigins = append(s.cfg.AllowedOrigins, "chrome-extension://*", "moz-extension://*")
	for _, origin := range []string{
		"chrome-extension://abcdefghijklmnop",
		"moz-extension://11111111-1111-1111-1111-111111111111",
	} {
		if !s.originAllowed(origin) {
			t.Fatalf("extension origin rejected: %s", origin)
		}
		req := httptest.NewRequest(http.MethodOptions, "/v1/raindrop/1", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "DELETE")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != origin {
			t.Fatalf("preflight %s: status=%d headers=%v", origin, rec.Code, rec.Header())
		}
	}
	if s.originAllowed("https://evil.example") {
		t.Fatal("unlisted website origin accepted")
	}
}

func TestCoversArePublic(t *testing.T) {
	s := testServer(t)
	for _, path := range []string{"/v1/collections/covers", "/v1/collections/covers/"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Icons8 Flat Color") {
			t.Fatalf("%s: status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestIcons8CoverAsset(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/collections/covers?q=bookmark", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "i8-bookmark") ||
		!strings.Contains(rec.Body.String(), "/v1/icons/cover/i8/i8-bookmark") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/icons/cover/i8/i8-bookmark", nil)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" ||
		rec.Header().Get("Cross-Origin-Resource-Policy") != "cross-origin" ||
		!strings.Contains(rec.Body.String(), "<svg") {
		t.Fatalf("asset status=%d type=%q corp=%q body=%s", rec.Code,
			rec.Header().Get("Content-Type"), rec.Header().Get("Cross-Origin-Resource-Policy"), rec.Body.String())
	}
}

func TestSvgPackAssetCORS(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/icons/cover/bx/bx-home", nil)
	req.Header.Set("Origin", "http://localhost:8080")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" ||
		rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8080" ||
		!strings.Contains(rec.Body.String(), "#9aa0a6") {
		t.Fatalf("asset status=%d type=%q cors=%q body=%s", rec.Code,
			rec.Header().Get("Content-Type"), rec.Header().Get("Access-Control-Allow-Origin"), rec.Body.String())
	}
}

func TestAIRejected(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodPost, "/rest/v2/ai/mcp", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
