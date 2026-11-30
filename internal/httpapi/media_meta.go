package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/boond-dev/server/internal/archive"
	"github.com/boond-dev/server/internal/domain"
	"github.com/go-chi/chi/v5"
	xhtml "golang.org/x/net/html"
)

type iconCacheEntry struct {
	data        []byte
	contentType string
	expires     time.Time
}

func (s *Server) favicon(w http.ResponseWriter, r *http.Request) {
	if !s.limit(r, "favicon:"+s.clientIP(r), 60, time.Minute) {
		s.fail(w, r, domain.NewError(http.StatusTooManyRequests, "rate_limit", "too many favicon requests"))
		return
	}
	domainName := strings.TrimSpace(chi.URLParam(r, "domain"))
	domainName = strings.TrimSuffix(strings.ToLower(domainName), ".")
	if domainName == "" || strings.ContainsAny(domainName, "/\\") {
		s.fail(w, r, domain.Validation("domain", "invalid domain"))
		return
	}
	if entry, ok := s.getIconCache(domainName); ok {
		s.writeIcon(w, r, entry)
		return
	}

	root := "https://" + domainName
	body, contentType, err := archive.Fetch(r.Context(), root+"/favicon.ico", 1<<20, 8*time.Second)
	if err != nil || !looksLikeImage(body) {
		body, contentType, err = s.discoverFavicon(r, root)
	}
	if err != nil || len(body) == 0 || !looksLikeImage(body) {
		s.fail(w, r, domain.NotFound("favicon not found"))
		return
	}
	if contentType == "" || contentType == "text/html" {
		contentType = detectIconType(body)
	}
	entry := iconCacheEntry{data: body, contentType: contentType, expires: time.Now().Add(7 * 24 * time.Hour)}
	s.setIconCache(domainName, entry)
	s.writeIcon(w, r, entry)
}

func (s *Server) discoverFavicon(r *http.Request, root string) ([]byte, string, error) {
	body, _, err := archive.Fetch(r.Context(), root, 1<<20, 8*time.Second)
	if err != nil {
		return nil, "", err
	}
	doc, err := xhtml.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	base, _ := url.Parse(root)
	var iconURL string
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if iconURL != "" {
			return
		}
		if n.Type == xhtml.ElementNode && strings.EqualFold(n.Data, "link") {
			rel, href := "", ""
			for _, a := range n.Attr {
				switch strings.ToLower(a.Key) {
				case "rel":
					rel = strings.ToLower(a.Val)
				case "href":
					href = a.Val
				}
			}
			if href != "" && strings.Contains(rel, "icon") {
				ref, err := url.Parse(href)
				if err == nil {
					iconURL = base.ResolveReference(ref).String()
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if iconURL == "" {
		iconURL = root + "/favicon.ico"
	}
	return archive.Fetch(r.Context(), iconURL, 1<<20, 8*time.Second)
}

func (s *Server) getIconCache(domainName string) (iconCacheEntry, bool) {
	s.iconMu.Lock()
	defer s.iconMu.Unlock()
	entry, ok := s.iconCache[domainName]
	if !ok || time.Now().After(entry.expires) {
		delete(s.iconCache, domainName)
		return iconCacheEntry{}, false
	}
	return entry, true
}

func (s *Server) setIconCache(domainName string, entry iconCacheEntry) {
	s.iconMu.Lock()
	defer s.iconMu.Unlock()
	if len(s.iconCache) > 512 {
		for key := range s.iconCache {
			delete(s.iconCache, key)
			break
		}
	}
	s.iconCache[domainName] = entry
}

func (s *Server) writeIcon(w http.ResponseWriter, r *http.Request, entry iconCacheEntry) {
	sum := sha256.Sum256(entry.data)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	if match := r.Header.Get("If-None-Match"); match != "" && match == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", entry.contentType)
	w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Content-Disposition", `attachment; filename="favicon"`)
	_, _ = w.Write(entry.data)
}

func looksLikeImage(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	return bytes.HasPrefix(data, []byte("\x89PNG")) ||
		bytes.HasPrefix(data, []byte("\xff\xd8")) ||
		bytes.HasPrefix(data, []byte("GIF8")) ||
		bytes.HasPrefix(data, []byte("\x00\x00\x01\x00")) ||
		(bytes.HasPrefix(data, []byte("RIFF")) && len(data) > 12 && bytes.Equal(data[8:12], []byte("WEBP")))
}

func detectIconType(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG")):
		return "image/png"
	case bytes.HasPrefix(data, []byte("\xff\xd8")):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("GIF8")):
		return "image/gif"
	case bytes.HasPrefix(data, []byte("\x00\x00\x01\x00")):
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}

func (s *Server) render(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	target := strings.TrimSpace(r.URL.Query().Get("url"))
	if target == "" {
		if encoded := strings.TrimPrefix(chi.URLParam(r, "*"), "/"); encoded != "" {
			if decoded, err := url.PathUnescape(encoded); err == nil {
				target = decoded
			}
		}
	}
	if target == "" {
		s.fail(w, r, domain.Validation("url", "url is required"))
		return
	}
	if _, err := archive.ValidatePublicURL(target); err != nil {
		s.fail(w, r, domain.Validation("url", "url must be a public http(s) URL"))
		return
	}
	if s.cfg.RenderURL == "" {
		s.fail(w, r, domain.Unsupported("render is not configured"))
		return
	}
	renderURL := s.cfg.RenderURL
	if strings.Contains(renderURL, "{url}") {
		renderURL = strings.ReplaceAll(renderURL, "{url}", url.QueryEscape(target))
	} else {
		renderURL += "?url=" + url.QueryEscape(target)
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, renderURL, nil)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	req.Header.Set("Accept", "image/*")
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		s.fail(w, r, domain.NewError(http.StatusBadGateway, "render_failed", "render failed"))
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		s.fail(w, r, domain.NewError(http.StatusBadGateway, "render_failed", "render failed"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	contentType := res.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = detectIconType(body)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(body)
}
