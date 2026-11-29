//go:build integration

package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/driftywinds/boond/internal/domain"
	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(cache, "boond-embedded-pg")
	_ = os.RemoveAll(root)
	_ = os.MkdirAll(root, 0o755)
	port := uint32(55439)
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Port(port).
		Database("boond").
		Username("boond").
		Password("boond").
		RuntimePath(filepath.Join(root, "runtime")).
		DataPath(filepath.Join(root, "data")).
		BinariesPath(filepath.Join(root, "bin")).
		StartTimeout(120 * time.Second))
	if err := pg.Start(); err != nil {
		t.Fatalf("start embedded postgres: %v", err)
	}
	t.Cleanup(func() { _ = pg.Stop() })

	url := fmt.Sprintf("postgres://boond:boond@localhost:%d/boond?sslmode=disable", port)
	st, err := Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

func TestIntegrationCoreFlow(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()

	u, err := st.CreateUser(ctx, "alice", "alice@example.com", "Alice", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 || u.Name != "alice" || !u.Pro || len(u.Groups) != 1 {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, err := st.GetUserByLogin(ctx, "alice@example.com"); err != nil {
		t.Fatal(err)
	}

	c, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Work")})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == 0 || c.Access.Level != 4 {
		t.Fatalf("unexpected collection: %+v", c)
	}
	reloaded, err := st.GetUserByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Groups) != 1 || len(reloaded.Groups[0].Collections) != 1 || reloaded.Groups[0].Collections[0] != c.ID {
		t.Fatalf("collection not added to default group: %+v", reloaded.Groups)
	}

	item, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{
		Link: strptr("https://example.com/a?utm_source=x"), Title: strptr("Example"),
		CollectionID: &c.ID, Tags: &[]string{"Read", "go"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.ID == 0 || item.CollectionID != c.ID || len(item.Tags) != 2 {
		t.Fatalf("unexpected raindrop: %+v", item)
	}

	list, count, err := st.ListRaindrops(ctx, u.ID, c.ID, "", "-created", 0, 40, false)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(list) != 1 {
		t.Fatalf("list count=%d len=%d", count, len(list))
	}

	stats, err := st.Stats(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Items[0].Count != 1 {
		t.Fatalf("stats: %+v", stats)
	}

	tags, err := st.ListTags(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("tags: %+v", tags)
	}

	filters, err := st.Filters(ctx, u.ID, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(filters.Types) != 1 || filters.Types[0].ID != "link" {
		t.Fatalf("filters: %+v", filters)
	}

	matches, err := st.FindURLs(ctx, u.ID, []string{"https://example.com/a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("matches: %+v", matches)
	}

	updated, err := st.UpdateRaindrop(ctx, u.ID, item.ID, domain.RaindropInput{
		Note: strptr("later"), Important: boolptr(true), Tags: &[]string{"Read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Note != "later" || !updated.Important || len(updated.Tags) != 1 {
		t.Fatalf("update failed: %+v", updated)
	}

	if err := st.DeleteRaindrop(ctx, u.ID, item.ID); err != nil {
		t.Fatal(err)
	}
	trash, _, err := st.ListRaindrops(ctx, u.ID, -99, "", "sort", 0, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 1 {
		t.Fatalf("trash len=%d", len(trash))
	}
	restored, err := st.UpdateRaindrop(ctx, u.ID, item.ID, domain.RaindropInput{Removed: boolptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	if restored.CollectionID != c.ID || restored.Removed {
		t.Fatalf("restore failed: %+v", restored)
	}
}

func boolptr(v bool) *bool { return &v }

func TestIntegrationDeleteCollectionTrashesItems(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "bob", "bob@example.com", "Bob", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Temp")})
	if err != nil {
		t.Fatal(err)
	}
	item, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{
		Link: strptr("https://example.org/x"), Title: strptr("X"),
		CollectionID: &c.ID, Tags: &[]string{"temporary"},
	})
	if err != nil {
		t.Fatal(err)
	}
	last, _, err := st.LastAction(ctx, u.ID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if last == "" {
		t.Fatal("empty lastAction")
	}
	if err := st.DeleteCollection(ctx, u.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetCollection(ctx, u.ID, c.ID); err == nil {
		t.Fatal("collection still exists")
	}
	trash, count, err := st.ListRaindrops(ctx, u.ID, -99, "", "sort", 0, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(trash) != 1 || trash[0].ID != item.ID {
		t.Fatalf("trash count=%d items=%+v", count, trash)
	}
	tags, err := st.ListTags(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("trashed item still counted in tags: %+v", tags)
	}
	if err := st.EmptyTrash(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	trash, count, err = st.ListRaindrops(ctx, u.ID, -99, "", "sort", 0, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 || len(trash) != 0 {
		t.Fatalf("trash not empty: count=%d items=%+v", count, trash)
	}
}

func strptr(s string) *string { return &s }
