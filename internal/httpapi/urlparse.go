package httpapi

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/domain"
	"github.com/driftywinds/boond/internal/platform"
)

func (s *Server) parseURL(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	raw := strings.TrimSpace(r.URL.Query().Get("url"))
	if raw == "" {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "error": "invalid_url", "errorMessage": "url is required"})
		return
	}
	norm, err := platform.NormalizeURL(raw)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "error": "invalid_url", "errorMessage": err.Error()})
		return
	}
	title := norm.Domain
	if u, err := url.Parse(norm.Link); err == nil {
		if base := strings.TrimPrefix(u.Path, "/"); base != "" {
			title = strings.ReplaceAll(base, "-", " ")
			title = strings.ReplaceAll(title, "_", " ")
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true, "item": map[string]any{
		"title": title, "excerpt": "", "media": []any{}, "type": "link",
		"parser": "local", "meta": map[string]any{"possibleArticle": false, "canonical": norm.Link, "tags": []string{}},
	}})
}

func (s *Server) iframeable(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	raw := strings.TrimSpace(r.URL.Query().Get("url"))
	norm, err := platform.NormalizeURL(raw)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	u, _ := url.Parse(norm.Link)
	if !publicHost(u.Hostname()) {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return http.ErrUseLastResponse
			}
			if !publicHost(req.URL.Hostname()) {
				return fmt.Errorf("private redirect")
			}
			return nil
		},
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodHead, norm.Link, nil)
	req.Header.Set("User-Agent", "Boond/0.1 (+https://github.com/driftywinds/boond)")
	res, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusMethodNotAllowed {
		req, _ = http.NewRequestWithContext(ctx, http.MethodGet, norm.Link, nil)
		req.Header.Set("Range", "bytes=0-4096")
		res2, err := client.Do(req)
		if err == nil {
			_ = res2.Body.Close()
			res = res2
		}
	}
	if res.StatusCode >= 400 {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	if strings.Contains(strings.ToLower(res.Header.Get("X-Frame-Options")), "deny") ||
		strings.Contains(strings.ToLower(res.Header.Get("X-Frame-Options")), "sameorigin") {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	csp := strings.ToLower(res.Header.Get("Content-Security-Policy"))
	if strings.Contains(csp, "frame-ancestors 'none'") {
		writeJSON(w, http.StatusOK, map[string]any{"result": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": true})
}

func publicHost(host string) bool {
	if host == "" {
		return false
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return false
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return false
		}
	}
	return true
}

func (s *Server) cacheFile(w http.ResponseWriter, r *http.Request) {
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
	if item.Cache == nil || item.Cache.Status != "ready" || s.blobs == nil {
		s.fail(w, r, domain.NewError(http.StatusNotFound, "cache_not_ready", "cache is not ready"))
		return
	}
	if r.URL.Query().Get("json") == "1" {
		link := strings.TrimRight(s.cfg.APIURL.String(), "/") + fmt.Sprintf("/v1/raindrop/%d/cache", item.ID)
		writeJSON(w, http.StatusOK, map[string]any{"result": true, "link": link})
		return
	}
	key := fmt.Sprintf("cache/%d/%d.html", item.User.ID, item.ID)
	f, size, err := s.blobs.Open(key)
	if err != nil {
		s.fail(w, r, domain.NewError(http.StatusNotFound, "cache_not_ready", "cache is not ready"))
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.URL.Query().Has("download") {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="archive-%d.html"`, item.ID))
	}
	http.ServeContent(w, r, "archive.html", time.Time{}, io.NewSectionReader(f, 0, size))
}
