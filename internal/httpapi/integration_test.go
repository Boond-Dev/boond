//go:build integration

package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/driftywinds/boond/internal/auth"
	"github.com/driftywinds/boond/internal/config"
	"github.com/driftywinds/boond/internal/store"
	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

func integrationServer(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()
	cache, _ := os.UserCacheDir()
	root := filepath.Join(cache, "boond-http-pg")
	_ = os.RemoveAll(root)
	_ = os.MkdirAll(root, 0o755)
	port := uint32(55440)
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Port(port).Database("boond").Username("boond").Password("boond").
		RuntimePath(filepath.Join(root, "runtime")).
		DataPath(filepath.Join(root, "data")).
		BinariesPath(filepath.Join(root, "bin")).
		StartTimeout(120 * time.Second))
	if err := pg.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pg.Stop() })
	st, err := store.Open(context.Background(), fmt.Sprintf("postgres://boond:boond@localhost:%d/boond?sslmode=disable", port))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	public, _ := url.Parse("http://localhost:8080")
	media, _ := url.Parse("http://localhost:8080/media")
	cfg := config.Config{
		PublicURL: public, APIURL: public, AppURL: public, MediaURL: media,
		CookieName: "boond_session", AllowedOrigins: []string{"http://localhost:8080"},
		SessionTTL: 24 * time.Hour, MaxBodyBytes: 32 << 20, RateLimitPerMin: 10000,
		StoragePath: t.TempDir(), MaxUploadBytes: 10 << 20, UserQuotaBytes: 100 << 20,
	}
	ts := httptest.NewServer(New(cfg, st, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
	t.Cleanup(ts.Close)
	return ts, st
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) status(method, path string, body any) int {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rdr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:8080")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func (c *client) do(method, path string, body any, want int) map[string]any {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rdr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:8080")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, res.StatusCode, want, raw)
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

func TestIntegrationHTTPSharingPublic(t *testing.T) {
	ts, st := integrationServer(t)
	hash, _ := auth.HashPassword("password123")
	owner, err := st.CreateUser(context.Background(), "owner", "owner@example.com", "Owner", hash, 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(context.Background(), `UPDATE users SET email_confirmed=TRUE WHERE id=$1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(context.Background(), "viewer", "viewer@example.com", "Viewer", hash, 100<<20); err != nil {
		t.Fatal(err)
	}
	ownerClient := newClient(t, ts.URL)
	ownerClient.do("POST", "/v1/auth/email/login", map[string]any{"email": "owner", "password": "password123"}, http.StatusOK)
	created := ownerClient.do("POST", "/v1/collection", map[string]any{"title": "Public Work"}, http.StatusOK)
	cid := int64(created["item"].(map[string]any)["_id"].(float64))
	ownerClient.do("PUT", fmt.Sprintf("/v1/collection/%d", cid), map[string]any{"public": true}, http.StatusOK)
	ownerClient.do("POST", "/v1/raindrop", map[string]any{
		"link": "https://example.com/public", "title": "Public drop", "collectionId": cid,
	}, http.StatusOK)

	// Public page and RSS are anonymous.
	res, err := http.Get(ts.URL + "/p/owner/public-work")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(page), "Public drop") {
		t.Fatalf("public page status=%d body=%s", res.StatusCode, page)
	}
	res, err = http.Get(ts.URL + "/p/owner/public-work/feed")
	if err != nil {
		t.Fatal(err)
	}
	feed, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(feed), "<rss") {
		t.Fatalf("feed status=%d body=%s", res.StatusCode, feed)
	}

	invite := ownerClient.do("POST", fmt.Sprintf("/v1/collection/%d/sharing", cid), map[string]any{"role": "viewer"}, http.StatusOK)
	link, _ := invite["link"].(string)
	if !strings.Contains(link, "/join/") {
		t.Fatalf("invite link=%q", link)
	}
	token := link[strings.LastIndex(link, "/")+1:]
	viewerClient := newClient(t, ts.URL)
	viewerClient.do("POST", "/v1/auth/email/login", map[string]any{"email": "viewer", "password": "password123"}, http.StatusOK)
	joined := viewerClient.do("GET", "/v1/collaborators/join?token="+url.QueryEscape(token), nil, http.StatusOK)
	if int64(joined["cId"].(float64)) != cid {
		t.Fatalf("joined=%+v", joined)
	}
	all := viewerClient.do("GET", "/v1/collections/all", nil, http.StatusOK)
	if len(all["items"].([]any)) == 0 {
		t.Fatalf("shared collection not listed: %+v", all)
	}
	if code := viewerClient.status("POST", "/v1/raindrop", map[string]any{
		"link": "https://example.com/nope", "collectionId": cid,
	}); code != http.StatusForbidden {
		t.Fatalf("viewer write status=%d", code)
	}
}

func TestIntegrationHTTPUploads(t *testing.T) {
	ts, st := integrationServer(t)
	hash, _ := auth.HashPassword("password123")
	if _, err := st.CreateUser(context.Background(), "uploader", "uploader@example.com", "Uploader", hash, 100<<20); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, ts.URL)
	c.do("POST", "/v1/auth/email/login", map[string]any{"email": "uploader", "password": "password123"}, http.StatusOK)
	created := c.do("POST", "/v1/collection", map[string]any{"title": "Files"}, http.StatusOK)
	cid := fmt.Sprint(int64(created["item"].(map[string]any)["_id"].(float64)))
	png := mustPNG(t)

	item := c.upload("/v1/raindrop/file", "file", "pixel.png", png, map[string]string{"collectionId": cid})
	fileMeta, _ := item["item"].(map[string]any)["file"].(map[string]any)
	if fileMeta == nil {
		t.Fatalf("missing file metadata: %+v", item)
	}
	id := int64(item["item"].(map[string]any)["_id"].(float64))
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/v1/raindrop/%d/file", ts.URL, id), nil)
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !bytes.Equal(got, png) {
		t.Fatalf("file status=%d bytes=%d", res.StatusCode, len(got))
	}

	avatar := c.upload("/v1/user/avatar", "avatar", "avatar.png", png, nil)
	avatarURL, _ := avatar["item"].(string)
	u, _ := url.Parse(avatarURL)
	res, err = http.Get(ts.URL + u.Path)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("avatar status=%d", res.StatusCode)
	}

	cover := c.upload("/v1/collection/"+cid+"/cover", "cover", "cover.png", png, nil)
	coverArr, _ := cover["item"].(map[string]any)["cover"].([]any)
	if len(coverArr) != 1 {
		t.Fatalf("cover=%+v", cover)
	}
}

func mustPNG(t *testing.T) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/p9sAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (c *client) upload(path, field, filename string, data []byte, fields map[string]string) map[string]any {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	part, _ := mw.CreateFormFile(field, filename)
	_, _ = part.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPut, c.base+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", "http://localhost:8080")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		c.t.Fatalf("upload %s: status=%d body=%s", path, res.StatusCode, raw)
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

func TestIntegrationHTTPFlow(t *testing.T) {
	ts, st := integrationServer(t)
	hash, err := auth.HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(context.Background(), "carol", "carol@example.com", "Carol", hash, 100<<20); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, ts.URL)

	// Unauthenticated API calls are 401, not 404.
	c.do("GET", "/v1/user", nil, http.StatusUnauthorized)

	// Login sets an HttpOnly session cookie.
	c.do("POST", "/v1/auth/email/login", map[string]any{"email": "carol", "password": "correct horse battery"}, http.StatusOK)
	user := c.do("GET", "/v1/user", nil, http.StatusOK)
	if user["user"].(map[string]any)["email"] != "carol@example.com" {
		t.Fatalf("unexpected user: %+v", user)
	}

	// Cookie writes need a matching Origin (CSRF).
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/collection", strings.NewReader(`{"title":"Work"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("CSRF status=%d", res.StatusCode)
	}

	created := c.do("POST", "/v1/collection", map[string]any{"title": "Work"}, http.StatusOK)
	cid := int64(created["item"].(map[string]any)["_id"].(float64))

	drop := c.do("POST", "/v1/raindrop", map[string]any{
		"link": "https://example.com/one", "title": "One", "collectionId": cid,
		"tags": []string{"Read"},
	}, http.StatusOK)
	did := int64(drop["item"].(map[string]any)["_id"].(float64))

	list := c.do("GET", fmt.Sprintf("/v1/raindrops/%d", cid), nil, http.StatusOK)
	if list["count"].(float64) != 1 {
		t.Fatalf("count=%v", list["count"])
	}
	tags := c.do("GET", "/v1/tags", nil, http.StatusOK)
	if len(tags["items"].([]any)) != 1 {
		t.Fatalf("tags=%+v", tags)
	}
	stats := c.do("GET", "/v1/user/stats", nil, http.StatusOK)
	if stats["items"].([]any)[0].(map[string]any)["count"].(float64) != 1 {
		t.Fatalf("stats=%+v", stats)
	}

	// Links stream is plain text and includes the original link.
	req, _ = http.NewRequest(http.MethodGet, ts.URL+"/v1/raindrops/links", nil)
	res, err = c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	parts := strings.Split(strings.TrimSpace(string(raw)), "</-rl-/>")
	decoded := ""
	if len(parts) == 2 {
		decoded, _ = url.PathUnescape(parts[1])
	}
	if res.StatusCode != http.StatusOK || !strings.Contains(decoded, "https://example.com/one") {
		t.Fatalf("links status=%d body=%s decoded=%s", res.StatusCode, raw, decoded)
	}

	c.do("PUT", fmt.Sprintf("/v1/collection/%d", cid), map[string]any{"title": "Work 2"}, http.StatusOK)
	c.do("DELETE", fmt.Sprintf("/v1/raindrop/%d", did), nil, http.StatusOK)
	trash := c.do("GET", "/v1/raindrops/-99", nil, http.StatusOK)
	if trash["count"].(float64) != 1 {
		t.Fatalf("trash=%+v", trash)
	}
}
