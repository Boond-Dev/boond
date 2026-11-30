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

	"github.com/boond-dev/server/internal/domain"
)

func csvSafe(v string) string {
	trimmed := strings.TrimLeft(v, "\t\r\n ")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + v
	}
	return v
}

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
	collections, err := s.store.ExportCollections(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	htmlBody, csvBody, err := s.exportBuffers(items, collections)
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

type exportFolder struct {
	Collection *domain.Collection
	ID         int64
	Title      string
	ParentID   int64
	Sort       float64
	Created    domain.Time
	LastUpdate domain.Time
	Parent     *exportFolder
	Children   []*exportFolder
	Bookmarks  []*domain.Raindrop
	Synthetic  bool
}

func buildExportTree(items []*domain.Raindrop, collections []*domain.Collection) (*exportFolder, map[int64]*exportFolder) {
	root := &exportFolder{Synthetic: true}
	index := map[int64]*exportFolder{}

	for _, c := range collections {
		n := &exportFolder{
			Collection: c, ID: c.ID, Title: c.Title, Sort: c.Sort,
			Created: c.Created, LastUpdate: c.LastUpdate,
		}
		if c.ParentID != nil {
			n.ParentID = *c.ParentID
		}
		index[c.ID] = n
	}
	for _, c := range collections {
		n := index[c.ID]
		if c.ParentID != nil {
			if p := index[*c.ParentID]; p != nil {
				n.Parent = p
				p.Children = append(p.Children, n)
				continue
			}
		}
		root.Children = append(root.Children, n)
	}

	synthetic := map[int64]*exportFolder{}
	for _, item := range items {
		n := index[item.CollectionID]
		if n == nil {
			n = synthetic[item.CollectionID]
			if n == nil {
				title := "Unsorted"
				if item.CollectionID == -99 {
					title = "Trash"
				} else if item.CollectionID > 0 {
					title = fmt.Sprintf("Collection %d", item.CollectionID)
				}
				n = &exportFolder{ID: item.CollectionID, Title: title, Synthetic: true}
				synthetic[item.CollectionID] = n
				root.Children = append(root.Children, n)
			}
		}
		n.Bookmarks = append(n.Bookmarks, item)
	}

	var sortTree func(*exportFolder)
	sortTree = func(n *exportFolder) {
		sort.SliceStable(n.Children, func(i, j int) bool {
			if n.Children[i].Sort != n.Children[j].Sort {
				return n.Children[i].Sort < n.Children[j].Sort
			}
			return n.Children[i].ID < n.Children[j].ID
		})
		for _, child := range n.Children {
			sortTree(child)
		}
	}
	sortTree(root)
	return root, index
}

func (s *Server) exportBuffers(items []*domain.Raindrop, collections []*domain.Collection) (*bytes.Buffer, *bytes.Buffer, error) {
	tree, _ := buildExportTree(items, collections)

	var h bytes.Buffer
	h.WriteString("<!DOCTYPE NETSCAPE-Bookmark-file-1>\n<META HTTP-EQUIV=\"Content-Type\" CONTENT=\"text/html; charset=UTF-8\">\n<TITLE>Bookmarks</TITLE>\n<H1>Bookmarks</H1>\n<DL><p>\n")
	var writeFolder func(*exportFolder)
	writeFolder = func(n *exportFolder) {
		h.WriteString(`  <DT><H3 ADD_DATE="`)
		h.WriteString(strconv.FormatInt(n.Created.Unix(), 10))
		h.WriteString(`" LAST_MODIFIED="`)
		h.WriteString(strconv.FormatInt(n.LastUpdate.Unix(), 10))
		h.WriteString(`">`)
		h.WriteString(html.EscapeString(n.Title))
		h.WriteString("</H3>\n  <DL><p>\n")
		for _, item := range n.Bookmarks {
			writeExportBookmark(&h, item)
		}
		for _, child := range n.Children {
			writeFolder(child)
		}
		h.WriteString("  </DL><p>\n")
	}
	for _, child := range tree.Children {
		writeFolder(child)
	}
	h.WriteString("</DL><p>\n")

	var c bytes.Buffer
	c.WriteString("\xEF\xBB\xBF")
	cw := csv.NewWriter(&c)
	_ = cw.Write([]string{"id", "title", "note", "excerpt", "url", "folder", "tags", "created", "cover", "highlights", "important", "last_update"})
	for _, item := range items {
		folder := "Unsorted"
		if n := treeForCollection(tree, item.CollectionID); n != nil {
			folder = exportFolderPath(n)
		}
		highlights, _ := json.Marshal(item.Highlights)
		_ = cw.Write([]string{
			strconv.FormatInt(item.ID, 10), csvSafe(item.Title), csvSafe(item.Note), csvSafe(item.Excerpt), item.Link,
			csvSafe(folder), csvSafe(strings.Join(item.Tags, ",")),
			item.Created.UTC().Format(time.RFC3339), item.Cover, string(highlights),
			strconv.FormatBool(item.Important), item.LastUpdate.UTC().Format(time.RFC3339),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return nil, nil, err
	}
	return &h, &c, nil
}

func writeExportBookmark(h *bytes.Buffer, item *domain.Raindrop) {
	h.WriteString(`    <DT><A HREF="`)
	h.WriteString(html.EscapeString(item.Link))
	h.WriteString(`" ADD_DATE="`)
	h.WriteString(strconv.FormatInt(item.Created.Unix(), 10))
	h.WriteString(`" LAST_MODIFIED="`)
	h.WriteString(strconv.FormatInt(item.LastUpdate.Unix(), 10))
	h.WriteString(`" TAGS="`)
	h.WriteString(html.EscapeString(strings.Join(item.Tags, ",")))
	if item.Cover != "" {
		h.WriteString(`" DATA-COVER="`)
		h.WriteString(html.EscapeString(item.Cover))
	}
	h.WriteString(`" DATA-IMPORTANT="`)
	h.WriteString(strconv.FormatBool(item.Important))
	h.WriteString(`"`)
	if item.Note != "" {
		h.WriteString(` DATA-NOTE="`)
		h.WriteString(html.EscapeString(item.Note))
		h.WriteString(`"`)
	}
	h.WriteString(`>`)
	title := item.Title
	if title == "" {
		title = item.Link
	}
	h.WriteString(html.EscapeString(title))
	h.WriteString("</A>\n")
	if item.Excerpt != "" {
		h.WriteString("    <DD>")
		h.WriteString(html.EscapeString(item.Excerpt))
		h.WriteByte('\n')
	}
}

func treeForCollection(root *exportFolder, collectionID int64) *exportFolder {
	var found *exportFolder
	var walk func(*exportFolder)
	walk = func(n *exportFolder) {
		if found != nil {
			return
		}
		if n.ID == collectionID && !n.Synthetic {
			found = n
			return
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(root)
	return found
}

func exportFolderPath(n *exportFolder) string {
	if n == nil {
		return "Unsorted"
	}
	parts := []string{}
	for cur := n; cur != nil && cur.Synthetic == false; cur = cur.Parent {
		parts = append([]string{cur.Title}, parts...)
	}
	if len(parts) == 0 {
		return n.Title
	}
	return strings.Join(parts, "/")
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
