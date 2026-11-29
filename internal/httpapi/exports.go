package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/driftywinds/boond/internal/domain"
)

func (s *Server) exportRaindrops(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cid, err := parseID(r, "collectionId")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	format := strings.ToLower(pathParam(r, "format"))
	if format != "html" && format != "csv" && format != "txt" && format != "zip" {
		s.fail(w, r, domain.NewError(http.StatusUnprocessableEntity, "file_invalid", "unsupported export format"))
		return
	}
	ids := parseIDList(r.URL.Query().Get("ids"))
	items, err := s.store.ExportRaindrops(r.Context(), u.ID, cid, r.URL.Query().Get("search"), r.URL.Query().Get("sort"), ids)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	paths, err := s.store.CollectionPaths(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	htmlBody, csvBody, err := s.exportBuffers(items, paths)
	if err != nil {
		s.fail(w, r, domain.Internal(err))
		return
	}
	filename := fmt.Sprintf("raindrops-%d-%s.%s", cid, time.Now().UTC().Format("20060102"), format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	switch format {
	case "html":
		if int64(htmlBody.Len()) > s.cfg.ExportMaxBytes {
			s.fail(w, r, domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "export too large"))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(htmlBody.Bytes())
	case "csv":
		if int64(csvBody.Len()) > s.cfg.ExportMaxBytes {
			s.fail(w, r, domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "export too large"))
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = w.Write(csvBody.Bytes())
	case "txt":
		var b strings.Builder
		for _, item := range items {
			b.WriteString(item.Link)
			b.WriteByte('\n')
			if int64(b.Len()) > s.cfg.ExportMaxBytes {
				s.fail(w, r, domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "export too large"))
				return
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(b.String()))
	case "zip":
		var z bytes.Buffer
		zw := zip.NewWriter(&z)
		add := func(name string, data []byte) error {
			f, err := zw.Create(name)
			if err != nil {
				return err
			}
			_, err = f.Write(data)
			return err
		}
		if err := add("bookmarks.html", htmlBody.Bytes()); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if err := add("bookmarks.csv", csvBody.Bytes()); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		manifest, _ := json.Marshal(map[string]any{"count": len(items)})
		if err := add("manifest.json", manifest); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if err := zw.Close(); err != nil {
			s.fail(w, r, domain.Internal(err))
			return
		}
		if int64(z.Len()) > s.cfg.ExportMaxBytes {
			s.fail(w, r, domain.NewError(http.StatusRequestEntityTooLarge, "file_size_limit", "export too large"))
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(z.Bytes())
	}
}

func (s *Server) exportBuffers(items []*domain.Raindrop, paths map[int64]string) (*bytes.Buffer, *bytes.Buffer, error) {
	var h bytes.Buffer
	h.WriteString("<!DOCTYPE NETSCAPE-Bookmark-file-1>\n<META HTTP-EQUIV=\"Content-Type\" CONTENT=\"text/html; charset=UTF-8\">\n<TITLE>Bookmarks</TITLE>\n<H1>Bookmarks</H1>\n<DL><p>\n")
	byFolder := map[string][]*domain.Raindrop{}
	for _, item := range items {
		folder := paths[item.CollectionID]
		if folder == "" {
			folder = "Unsorted"
		}
		byFolder[folder] = append(byFolder[folder], item)
	}
	folders := make([]string, 0, len(byFolder))
	for f := range byFolder {
		folders = append(folders, f)
	}
	sort.Strings(folders)
	for _, folder := range folders {
		h.WriteString("  <DT><H3>")
		h.WriteString(html.EscapeString(folder))
		h.WriteString("</H3>\n  <DL><p>\n")
		for _, item := range byFolder[folder] {
			h.WriteString(`    <DT><A HREF="`)
			h.WriteString(html.EscapeString(item.Link))
			h.WriteString(`" ADD_DATE="`)
			h.WriteString(strconv.FormatInt(item.Created.Unix(), 10))
			h.WriteString(`" LAST_MODIFIED="`)
			h.WriteString(strconv.FormatInt(item.LastUpdate.Unix(), 10))
			h.WriteString(`" TAGS="`)
			h.WriteString(html.EscapeString(strings.Join(item.Tags, ",")))
			h.WriteString(`">`)
			title := item.Title
			if title == "" {
				title = item.Link
			}
			h.WriteString(html.EscapeString(title))
			h.WriteString("</A>\n")
			if item.Note != "" {
				h.WriteString("    <DD>")
				h.WriteString(html.EscapeString(item.Note))
				h.WriteByte('\n')
			}
		}
		h.WriteString("  </DL><p>\n")
	}
	h.WriteString("</DL><p>\n")

	var c bytes.Buffer
	c.WriteString("\xEF\xBB\xBF")
	cw := csv.NewWriter(&c)
	_ = cw.Write([]string{"id", "title", "note", "excerpt", "url", "folder", "tags", "created", "cover", "highlights"})
	for _, item := range items {
		highlights, _ := json.Marshal(item.Highlights)
		_ = cw.Write([]string{
			strconv.FormatInt(item.ID, 10), item.Title, item.Note, item.Excerpt, item.Link,
			paths[item.CollectionID], strings.Join(item.Tags, ","),
			item.Created.UTC().Format(time.RFC3339), item.Cover, string(highlights),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return nil, nil, err
	}
	return &h, &c, nil
}

func parseIDList(raw string) []int64 {
	if raw == "" {
		return nil
	}
	var out []int64
	for _, p := range strings.Split(raw, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}
