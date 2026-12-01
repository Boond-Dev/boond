package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/boond-dev/server/internal/domain"
)

func TestExportHTMLNestedRoundTrip(t *testing.T) {
	parentID := func(id int64) *int64 { return &id }
	created := domain.NewTime(time.Unix(1700000000, 0))

	collections := []*domain.Collection{
		{ID: 100, Title: "ENTERTAINMENT", Sort: 1, Created: created, LastUpdate: created},
		{ID: 101, Title: "Tweets", ParentID: parentID(100), Sort: 1, Created: created, LastUpdate: created},
		{ID: 102, Title: "Fem/Satosugu", ParentID: parentID(101), Sort: 1, Created: created, LastUpdate: created},
		{ID: 103, Title: "Empty collection", ParentID: parentID(100), Sort: 2, Created: created, LastUpdate: created},
	}
	items := []*domain.Raindrop{
		{
			ID: 1, CollectionID: 101, Title: "Tweet", Link: "https://example.com/a",
			Excerpt: "description", Note: "private note", Cover: "https://example.com/cover.jpg",
			Important: true, Tags: []string{"one", "two"}, Created: created, LastUpdate: created,
		},
		{
			ID: 2, CollectionID: 102, Title: "Nested", Link: "https://example.com/b",
			Created: created, LastUpdate: created,
		},
	}

	htmlBody, csvBody, err := (&Server{}).exportBuffers(items, collections)
	if err != nil {
		t.Fatal(err)
	}

	root, err := parseNetscape(htmlBody.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(root.Folders) != 1 || root.Folders[0].Title != "ENTERTAINMENT" {
		t.Fatalf("roots=%v", root.Folders)
	}
	ent := root.Folders[0]
	if len(ent.Folders) != 2 {
		t.Fatalf("entertainment children=%d", len(ent.Folders))
	}
	tweets := ent.Folders[0]
	if tweets.Title != "Tweets" || len(tweets.Folders) != 1 || tweets.Folders[0].Title != "Fem/Satosugu" {
		t.Fatalf("nested tree=%#v", tweets)
	}
	if len(tweets.Bookmarks) != 1 {
		t.Fatalf("tweets bookmarks=%d", len(tweets.Bookmarks))
	}
	bm := tweets.Bookmarks[0]
	if bm.Excerpt != "description" || bm.Note != "private note" || bm.Cover != "https://example.com/cover.jpg" || !bm.Important {
		t.Fatalf("bookmark metadata=%#v", bm)
	}
	createdAt := normalizeImportTime(bm.Created)
	parsed, err := time.Parse(time.RFC3339, createdAt)
	if err != nil || !parsed.Equal(created.Time) {
		t.Fatalf("bookmark created time lost: %q / %v", bm.Created, createdAt)
	}
	if ent.Folders[1].Title != "Empty collection" || len(ent.Folders[1].Bookmarks) != 0 {
		t.Fatalf("empty collection lost: %#v", ent.Folders[1])
	}

	csvRoot, err := parseImportCSV(csvBody.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var walk func(*importNode, int)
	depth := 0
	walk = func(n *importNode, d int) {
		if d > depth {
			depth = d
		}
		for _, f := range n.Folders {
			walk(f, d+1)
		}
	}
	walk(csvRoot, 0)
	if depth < 3 {
		t.Fatalf("CSV folder depth=%d, want >= 3", depth)
	}
}

func TestBackupManifestAndZip(t *testing.T) {
	created := domain.NewTime(time.Unix(1700000000, 0))
	parent := int64(100)
	user := &domain.User{ID: 7, Name: "owner", Email: "owner@example.com", Config: map[string]any{"lang": "en"}}
	collections := []*domain.Collection{
		{ID: 100, Title: "Root", Created: created, LastUpdate: created},
		{ID: 101, Title: "Child", ParentID: &parent, Created: created, LastUpdate: created},
	}
	items := []*domain.Raindrop{
		{ID: 1, CollectionID: 101, Link: "https://example.com/a", Title: "A", Excerpt: "description",
			Note: "note", Cover: "https://example.com/c.jpg", Important: true, Tags: []string{"x"},
			Canonical: "https://example.com/a", DuplicateKey: "example.com/a", Created: created, LastUpdate: created},
	}
	raw, err := buildBackupManifest(user, items, collections)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest["schema"] != backupSchema || !strings.HasPrefix(manifest["checksum"].(string), "sha256:") {
		t.Fatalf("manifest header=%v", manifest)
	}
	if len(manifest["collections"].([]any)) != 2 || len(manifest["raindrops"].([]any)) != 1 {
		t.Fatalf("manifest counts=%v", manifest["counts"])
	}
	first := manifest["raindrops"].([]any)[0].(map[string]any)
	if first["canonical"] != "https://example.com/a" || first["note"] != "note" || first["cover"] != "https://example.com/c.jpg" {
		t.Fatalf("raindrop metadata=%v", first)
	}

	restored, err := parseBackupJSON(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Folders) != 1 || restored.Folders[0].Title != "Root" || len(restored.Folders[0].Folders) != 1 {
		t.Fatalf("restored tree=%#v", restored.Folders)
	}
	if len(restored.Folders[0].Folders[0].Bookmarks) != 1 {
		t.Fatalf("restored bookmarks=%#v", restored.Folders[0].Folders[0])
	}
	restoredBM := restored.Folders[0].Folders[0].Bookmarks[0]
	if restoredBM.Note != "note" || restoredBM.Excerpt != "description" || restoredBM.Cover != "https://example.com/c.jpg" || !restoredBM.Important {
		t.Fatalf("restored metadata=%#v", restoredBM)
	}

	zipBody, err := backupZip(map[string][]byte{"backup.html": []byte("html"), "backup.csv": []byte("csv"), "backup.json": raw})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBody), int64(len(zipBody)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["backup.json"] || !names["backup.html"] || !names["backup.csv"] {
		t.Fatalf("zip files=%v", names)
	}
	rc, err := zr.Open("backup.json")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(rc)
	rc.Close()
	if !bytes.Contains(body, []byte(`"schema": "boond.backup.v1"`)) {
		t.Fatalf("manifest not in zip: %s", body)
	}
}
