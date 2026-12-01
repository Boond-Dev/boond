//go:build integration

package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/boond-dev/server/internal/auth"
	"github.com/boond-dev/server/internal/domain"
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
	if _, n, err := st.ListRaindrops(ctx, u.ID, c.ID, "Example", "score", 0, 50, false); err != nil || n != 1 {
		t.Fatalf("score search count=%d err=%v", n, err)
	}
	for query, want := range map[string]int{"#Read": 1, "#missing": 0, "type:link": 1, "-Example": 0, "important:true": 0} {
		_, n, err := st.ListRaindrops(ctx, u.ID, c.ID, query, "-created", 0, 50, false)
		if err != nil {
			t.Fatalf("search %q: %v", query, err)
		}
		if n != want {
			t.Errorf("search %q count=%d want=%d", query, n, want)
		}
	}

	stats, err := st.Stats(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Items[0].Count != 1 {
		t.Fatalf("stats: %+v", stats)
	}

	tags, err := st.ListTags(ctx, u.ID, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("tags: %+v", tags)
	}

	filters, err := st.Filters(ctx, u.ID, 0, "", false)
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

func TestIntegrationConcurrentGroupSave(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "groupsave", "groupsave@example.com", "Groups", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	groups := []domain.Group{{ID: "g1", Title: "First"}, {ID: "g2", Title: "Second"}}
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			errs <- st.ReplaceGroups(ctx, u.ID, groups)
		}()
	}
	for i := 0; i < 8; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent group save: %v", err)
		}
	}
}

func TestIntegrationPurgeDeletedUser(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "purge", "purge@example.com", "Purge", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Gone")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{Link: strptr("https://example.com/purge"), CollectionID: &c.ID}); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteUser(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	// Simulate a tombstone older than the 24 hour retention.
	if _, err := st.DB.Exec(ctx, `UPDATE users SET deleted_at=now()-interval '25 hours' WHERE id=$1`, u.ID); err != nil {
		t.Fatal(err)
	}
	ids, err := st.PurgeDeletedUsers(ctx, time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != u.ID {
		t.Fatalf("purged=%v", ids)
	}
	if _, err := st.GetUserByID(ctx, u.ID); err == nil {
		t.Fatal("user still exists after purge")
	}
	var count int
	if err := st.DB.QueryRow(ctx, `SELECT count(*) FROM collections WHERE owner_id=$1`, u.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("collections remain: %d", count)
	}
}

func TestIntegrationReminderSweep(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "reminder", "reminder@example.com", "Reminder", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	past := domain.NewTime(time.Now().Add(-time.Minute))
	item, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{
		Link: strptr("https://example.com/remind"), Reminder: &domain.Reminder{Date: &past},
	})
	if err != nil {
		t.Fatal(err)
	}
	due, err := st.RunReminderSweep(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || due[0].ID != item.ID {
		t.Fatalf("due=%+v", due)
	}
	again, err := st.RunReminderSweep(ctx, 100)
	if err != nil || len(again) != 0 {
		t.Fatalf("second sweep=%+v err=%v", again, err)
	}
}

func TestIntegrationBatchUpdateAtomicAccess(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	a, _ := st.CreateUser(ctx, "batcha", "batcha@example.com", "A", "", 100<<20)
	b, _ := st.CreateUser(ctx, "batchb", "batchb@example.com", "B", "", 100<<20)
	ca, _ := st.CreateCollection(ctx, a.ID, domain.CollectionInput{Title: strptr("A")})
	cb, _ := st.CreateCollection(ctx, b.ID, domain.CollectionInput{Title: strptr("B")})
	itemA, _ := st.CreateRaindrop(ctx, a.ID, domain.RaindropInput{Link: strptr("https://example.com/a"), CollectionID: &ca.ID, Title: strptr("A")})
	itemB, _ := st.CreateRaindrop(ctx, b.ID, domain.RaindropInput{Link: strptr("https://example.com/b"), CollectionID: &cb.ID, Title: strptr("B")})
	important := true
	if _, err := st.BatchUpdateRaindrops(ctx, a.ID, ca.ID, []int64{itemA.ID, itemB.ID}, false, "", domain.RaindropInput{Important: &important}); err == nil {
		t.Fatal("expected access failure")
	}
	got, _ := st.GetRaindrop(ctx, a.ID, itemA.ID)
	if got.Important {
		t.Fatal("partial batch update applied")
	}
}

func TestIntegrationBatchCreateAtomicValidation(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "atomic", "atomic@example.com", "Atomic", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Batch")})
	bad := "ftp://example.com/file"
	_, err = st.CreateRaindrops(ctx, u.ID, []domain.RaindropInput{
		{Link: strptr("https://example.com/ok"), CollectionID: &c.ID},
		{Link: &bad, CollectionID: &c.ID},
	})
	if err == nil {
		t.Fatal("expected validation failure")
	}
	_, count, err := st.ListRaindrops(ctx, u.ID, c.ID, "", "-created", 0, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("partial batch inserted %d rows", count)
	}
}

func TestIntegrationSharingAndPublic(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	owner, err := st.CreateUser(ctx, "owner", "owner@example.com", "Owner", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	member, err := st.CreateUser(ctx, "member", "member@example.com", "Member", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(ctx, `UPDATE users SET email_confirmed=TRUE WHERE id=$1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateCollection(ctx, owner.ID, domain.CollectionInput{Title: strptr("Shared")})
	if err != nil {
		t.Fatal(err)
	}
	_, _, token, err := st.CreateInvite(ctx, owner.ID, c.ID, "member", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	joined, role, err := st.JoinByToken(ctx, member.ID, token)
	if err != nil {
		t.Fatal(err)
	}
	if joined != c.ID || role != "member" {
		t.Fatalf("joined=%d role=%s", joined, role)
	}
	shared, err := st.GetCollection(ctx, member.ID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if shared.Access.Level != 3 {
		t.Fatalf("access=%+v", shared.Access)
	}
	renamed, err := st.UpdateCollection(ctx, member.ID, c.ID, domain.CollectionInput{Title: strptr("Renamed by member")})
	if err != nil || renamed.Title != "Renamed by member" {
		t.Fatalf("member edit failed: %+v err=%v", renamed, err)
	}
	memberChild, err := st.CreateCollection(ctx, member.ID, domain.CollectionInput{
		Title: strptr("Member Child"), ParentID: &c.ID, ParentSet: true,
	})
	if err != nil {
		t.Fatalf("member create child: %v", err)
	}
	if memberChild.User.ID != owner.ID || memberChild.Access.Level != 3 {
		t.Fatalf("member child=%+v", memberChild)
	}
	if _, err := st.CreateRaindrop(ctx, member.ID, domain.RaindropInput{
		Link: strptr("https://example.com/shared"), CollectionID: &c.ID,
	}); err != nil {
		t.Fatal(err)
	}
	ownerList, _, err := st.ListRaindrops(ctx, owner.ID, c.ID, "", "-created", 0, 50, false)
	if err != nil || len(ownerList) != 1 {
		t.Fatalf("owner list len=%d err=%v", len(ownerList), err)
	}

	if err := st.UpdateShareRole(ctx, owner.ID, c.ID, member.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateRaindrop(ctx, member.ID, domain.RaindropInput{
		Link: strptr("https://example.com/nope"), CollectionID: &c.ID,
	}); err == nil {
		t.Fatal("viewer was able to write")
	}
	items, err := st.SharingList(ctx, owner.ID, c.ID)
	if err != nil || len(items) != 1 || items[0].Role != "viewer" {
		t.Fatalf("sharing=%+v err=%v", items, err)
	}
	own, err := st.SharingList(ctx, member.ID, c.ID)
	if err != nil || len(own) != 1 || own[0].Email != "member@example.com" {
		t.Fatalf("viewer should see own email: %+v err=%v", own, err)
	}

	public, err := st.UpdateCollection(ctx, owner.ID, c.ID, domain.CollectionInput{Public: boolptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if !public.Public {
		t.Fatal("not public")
	}
	data, err := st.FindPublicCollection(ctx, "owner", fmt.Sprintf("%s-%d", public.Slug, public.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.PublicItems(ctx, data, 0, 30, "-created", ""); err != nil {
		t.Fatal(err)
	}
	if len(data.Items) != 1 {
		t.Fatalf("public items=%d", len(data.Items))
	}
	child, err := st.CreateCollection(ctx, owner.ID, domain.CollectionInput{
		Title: strptr("Public child"), ParentID: &public.ID, ParentSet: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateRaindrop(ctx, owner.ID, domain.RaindropInput{
		Link: strptr("https://example.com/child"), CollectionID: &child.ID,
	}); err != nil {
		t.Fatal(err)
	}
	childData, err := st.FindPublicCollection(ctx, "owner", child.Slug)
	if err != nil {
		t.Fatalf("public child lookup: %v", err)
	}
	if err := st.PublicItems(ctx, childData, 0, 30, "-created", ""); err != nil || len(childData.Items) != 1 {
		t.Fatalf("public child items=%+v err=%v", childData.Items, err)
	}
	if err := st.Unshare(ctx, member.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetCollection(ctx, member.ID, c.ID); err == nil {
		t.Fatal("member still has access")
	}
}

func TestIntegrationScopedTagRename(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "tagger", "tagger@example.com", "Tagger", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("A")})
	b, _ := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("B")})
	for _, c := range []*domain.Collection{a, b} {
		if _, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{
			Link: strptr("https://example.com/" + c.Slug), CollectionID: &c.ID, Tags: &[]string{"old"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RenameTags(ctx, u.ID, a.ID, []string{"old"}, "new"); err != nil {
		t.Fatal(err)
	}
	tagsA, _ := st.ListTags(ctx, u.ID, a.ID, false)
	tagsB, _ := st.ListTags(ctx, u.ID, b.ID, false)
	if len(tagsA) != 1 || tagsA[0].ID != "new" {
		t.Fatalf("tags A=%+v", tagsA)
	}
	if len(tagsB) != 1 || tagsB[0].ID != "old" {
		t.Fatalf("tags B=%+v", tagsB)
	}
	if err := st.DeleteTags(ctx, u.ID, a.ID, []string{"new"}); err != nil {
		t.Fatal(err)
	}
	tagsA, _ = st.ListTags(ctx, u.ID, a.ID, false)
	if len(tagsA) != 0 {
		t.Fatalf("tags A after delete=%+v", tagsA)
	}
}

func TestIntegrationCollectionMoveAndReorder(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "mover", "mover@example.com", "Mover", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("A")})
	b, _ := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("B")})
	moved, err := st.UpdateCollection(ctx, u.ID, a.ID, domain.CollectionInput{ParentID: &b.ID, ParentSet: true})
	if err != nil {
		t.Fatal(err)
	}
	if moved.ParentID == nil || *moved.ParentID != b.ID {
		t.Fatalf("move failed: %+v", moved)
	}
	u2, _ := st.GetUserByID(ctx, u.ID)
	for _, cid := range u2.Groups[0].Collections {
		if cid == a.ID {
			t.Fatalf("child stayed in root group: %+v", u2.Groups)
		}
	}
	if _, err := st.UpdateCollection(ctx, u.ID, a.ID, domain.CollectionInput{ParentSet: true}); err != nil {
		t.Fatal(err)
	}
	u2, _ = st.GetUserByID(ctx, u.ID)
	found := false
	for _, cid := range u2.Groups[0].Collections {
		if cid == a.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("root not re-added to group: %+v", u2.Groups)
	}
	if _, err := st.UpdateCollection(ctx, u.ID, b.ID, domain.CollectionInput{Sort: floatPtr(0)}); err != nil {
		t.Fatal(err)
	}
	list, _ := st.ListCollections(ctx, u.ID)
	if len(list) != 2 || list[0].ID != b.ID {
		t.Fatalf("reorder failed: %+v", list)
	}
}

func floatPtr(v float64) *float64 { return &v }

func TestIntegrationCleanEmptyTree(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "cleaner", "cleaner@example.com", "Cleaner", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Empty parent")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Empty child"), ParentID: &parent.ID, ParentSet: true}); err != nil {
		t.Fatal(err)
	}
	n, err := st.CleanCollections(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("cleaned=%d", n)
	}
	list, err := st.ListCollections(ctx, u.ID)
	if err != nil || len(list) != 0 {
		t.Fatalf("remaining=%+v err=%v", list, err)
	}
}

func TestIntegrationNestedSharingAndTags(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	owner, err := st.CreateUser(ctx, "nestowner", "nest@example.com", "Nest Owner", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	member, err := st.CreateUser(ctx, "nestmember", "nestmember@example.com", "Nest Member", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := st.CreateCollection(ctx, owner.ID, domain.CollectionInput{Title: strptr("Parent")})
	if err != nil {
		t.Fatal(err)
	}
	child, err := st.CreateCollection(ctx, owner.ID, domain.CollectionInput{Title: strptr("Child"), ParentID: &parent.ID, ParentSet: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, token, err := st.CreateInvite(ctx, owner.ID, parent.ID, "member", nil, false); err != nil {
		t.Fatal(err)
	} else if _, _, err := st.JoinByToken(ctx, member.ID, token); err != nil {
		t.Fatal(err)
	}
	list, err := st.ListCollections(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	var sawParent, sawChild bool
	for _, c := range list {
		if c.ID == parent.ID {
			sawParent = true
			if !c.Access.Root || c.ParentID != nil {
				t.Fatalf("parent share not root: %+v", c)
			}
		}
		if c.ID == child.ID {
			sawChild = true
			if c.Access.Root || c.ParentID == nil {
				t.Fatalf("child incorrectly treated as root: %+v", c)
			}
		}
	}
	if !sawParent || !sawChild {
		t.Fatalf("missing shared tree: %+v", list)
	}
	if _, err := st.CreateRaindrop(ctx, owner.ID, domain.RaindropInput{
		Link: strptr("https://example.com/nested"), CollectionID: &child.ID, Tags: &[]string{"sharedtag"},
	}); err != nil {
		t.Fatal(err)
	}
	tags, err := st.ListTags(ctx, member.ID, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].ID != "sharedtag" {
		t.Fatalf("member tags=%+v", tags)
	}

	direct, err := st.CreateCollection(ctx, owner.ID, domain.CollectionInput{Title: strptr("Direct"), ParentID: &parent.ID, ParentSet: true})
	if err != nil {
		t.Fatal(err)
	}
	_, _, token, err := st.CreateInvite(ctx, owner.ID, direct.ID, "viewer", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.JoinByToken(ctx, member.ID, token); err != nil {
		t.Fatal(err)
	}
	directResp, err := st.GetCollection(ctx, member.ID, direct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !directResp.Access.Root || directResp.ParentID != nil || directResp.Access.Level != 3 {
		t.Fatalf("direct child share=%+v", directResp)
	}
}

func boolptr(v bool) *bool { return &v }

func TestIntegrationUserS3Destination(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	hash, _ := auth.HashPassword("password123")
	u, err := st.CreateUser(ctx, "s3user", "s3user@example.com", "S3 User", hash, 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	in := domain.UserS3Backup{
		Endpoint: "https://s3.example.com", Region: "us-east-1", Bucket: "backups",
		Prefix: "boond", AccessKey: "AKID", PathStyle: true, SSE: "AES256", Enabled: true,
	}
	if err := st.SaveUserS3(ctx, u.ID, in, "sealed-secret"); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetUserS3(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bucket != "backups" || got.SecretKey != "sealed-secret" || !got.PathStyle {
		t.Fatalf("got=%+v", got)
	}
	if err := st.SetUserS3Test(ctx, u.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteUserS3(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetUserS3(ctx, u.ID); err == nil {
		t.Fatal("expected not found after delete")
	}
}

func TestIntegrationAdminCounting(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	hash, _ := auth.HashPassword("password123")
	u, err := st.CreateUser(ctx, "countadmin", "countadmin@example.com", "Count Admin", hash, 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := st.CountAdmins(ctx); err != nil || n != 0 {
		t.Fatalf("initial count=%d err=%v", n, err)
	}
	if err := st.SetAdmin(ctx, u.ID, true); err != nil {
		t.Fatal(err)
	}
	if n, err := st.CountAdmins(ctx); err != nil || n != 1 {
		t.Fatalf("count=%d err=%v", n, err)
	}
}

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
	tags, err := st.ListTags(ctx, u.ID, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("trashed item still counted in tags: %+v", tags)
	}
	restored, err := st.UpdateRaindrop(ctx, u.ID, item.ID, domain.RaindropInput{Removed: boolptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	if restored.CollectionID != -1 || restored.Removed {
		t.Fatalf("orphaned restore=%+v", restored)
	}
	if err := st.DeleteRaindrop(ctx, u.ID, item.ID); err != nil {
		t.Fatal(err)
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

func TestIntegrationRewriteMediaURLs(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	u, err := st.CreateUser(ctx, "mediauser", "media@example.com", "Media", "", 100<<20)
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateCollection(ctx, u.ID, domain.CollectionInput{Title: strptr("Media")})
	if err != nil {
		t.Fatal(err)
	}
	item, err := st.CreateRaindrop(ctx, u.ID, domain.RaindropInput{
		Link: strptr("https://example.com/media"), Title: strptr("Media"),
		CollectionID: &c.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	oldBase := "https://boond.003274.xyz/media"
	if _, err := st.SetCollectionCover(ctx, u.ID, c.ID, oldBase+"/covers/collection/"+fmt.Sprint(u.ID)+"/"+fmt.Sprint(c.ID)+"/old.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetRaindropCover(ctx, u.ID, item.ID, oldBase+"/covers/raindrop/"+fmt.Sprint(u.ID)+"/"+fmt.Sprint(item.ID)+"/old.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(ctx, `UPDATE users SET avatar=$1 WHERE id=$2`, oldBase+"/avatars/"+fmt.Sprint(u.ID)+"/old.png", u.ID); err != nil {
		t.Fatal(err)
	}

	n, err := st.RewriteMediaURLs(ctx, "https://api.200144.xyz/media")
	if err != nil {
		t.Fatal(err)
	}
	if n < 3 {
		t.Fatalf("rewrote %d rows, want at least 3", n)
	}

	c2, err := st.GetCollection(ctx, u.ID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(c2.Cover) != 1 || c2.Cover[0] != "https://api.200144.xyz/media/covers/collection/"+fmt.Sprint(u.ID)+"/"+fmt.Sprint(c.ID)+"/old.png" {
		t.Fatalf("collection cover=%v", c2.Cover)
	}
	item2, err := st.GetRaindrop(ctx, u.ID, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item2.Cover != "https://api.200144.xyz/media/covers/raindrop/"+fmt.Sprint(u.ID)+"/"+fmt.Sprint(item.ID)+"/old.png" {
		t.Fatalf("raindrop cover=%q", item2.Cover)
	}
	var avatar string
	if err := st.DB.QueryRow(ctx, `SELECT avatar FROM users WHERE id=$1`, u.ID).Scan(&avatar); err != nil {
		t.Fatal(err)
	}
	if avatar != "https://api.200144.xyz/media/avatars/"+fmt.Sprint(u.ID)+"/old.png" {
		t.Fatalf("avatar=%q", avatar)
	}
}
