package database

import (
	"database/sql"
	"strings"
	"testing"

	"linkding-go/internal/config"
	"linkding-go/internal/models"
)

func openTestDB(t *testing.T) (*DB, int64) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		DataDir:           dir,
		DBPath:            dir + "/test.db",
		SuperuserName:     "admin",
		SuperuserPassword: "secret",
		InitialToken:      "testtoken",
	}
	db, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	u, err := db.GetFirstUser()
	if err != nil {
		t.Fatalf("GetFirstUser failed: %v", err)
	}
	return db, u.ID
}

func TestBookmarksCRUDCountsAndBatchTags(t *testing.T) {
	db, uid := openTestDB(t)

	b1, err := db.CreateBookmark(uid, models.CreateBookmarkPayload{
		URL:      "https://example.com/1",
		Title:    "First",
		Unread:   true,
		TagNames: []string{"go", "web"},
	})
	if err != nil {
		t.Fatalf("CreateBookmark 1: %v", err)
	}
	b2, err := db.CreateBookmark(uid, models.CreateBookmarkPayload{
		URL:        "https://example.com/2",
		Title:      "Second",
		IsArchived: true,
		TagNames:   []string{"archive-tag"},
	})
	if err != nil {
		t.Fatalf("CreateBookmark 2: %v", err)
	}

	all, unread, archived, err := db.GetBookmarkCounts(uid)
	if err != nil {
		t.Fatalf("GetBookmarkCounts: %v", err)
	}
	if all != 1 || unread != 1 || archived != 1 {
		t.Fatalf("unexpected counts: all=%d unread=%d archived=%d", all, unread, archived)
	}

	activeList, err := db.ListBookmarks(uid, "", "off", "off", false, "added_desc", 10, 0)
	if err != nil {
		t.Fatalf("ListBookmarks active: %v", err)
	}
	if activeList.Count != 1 || len(activeList.Results) != 1 || activeList.Results[0].ID != b1.ID {
		t.Fatalf("unexpected active list: %+v", activeList)
	}
	if len(activeList.Results[0].TagNames) != 2 {
		t.Fatalf("expected 2 tags, got %v", activeList.Results[0].TagNames)
	}

	archList, err := db.ListBookmarks(uid, "", "off", "off", true, "added_desc", 10, 0)
	if err != nil {
		t.Fatalf("ListBookmarks archived: %v", err)
	}
	if archList.Count != 1 || len(archList.Results) != 1 || archList.Results[0].ID != b2.ID {
		t.Fatalf("unexpected archived list: %+v", archList)
	}

	if err := db.ArchiveBookmark(uid, 9999, true); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
	if err := db.DeleteTag(uid, 9999); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows for DeleteTag, got %v", err)
	}
}

func TestImportNetscapeHTML(t *testing.T) {
	db, uid := openTestDB(t)

	htmlData := `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<DL><p>
    <DT><A HREF="https://golang.org" TAGS="go,dev">Go &amp; Docs</A>
    <DD>Official Go website
    <DT><A HREF="javascript:alert(1)" TAGS="bad">XSS</A>
</DL><p>`

	n, err := db.ImportNetscapeHTML(uid, strings.NewReader(htmlData), true)
	if err != nil {
		t.Fatalf("ImportNetscapeHTML: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected 1 imported bookmark, got %d", n)
	}

	res, err := db.ListBookmarks(uid, "", "off", "off", false, "added_desc", 10, 0)
	if err != nil || len(res.Results) != 1 {
		t.Fatalf("ListBookmarks after import: %v, len=%d", err, len(res.Results))
	}
	b := res.Results[0]
	if b.Description != "Official Go website" {
		t.Fatalf("expected description to be imported, got %q", b.Description)
	}
	if !b.Shared {
		t.Fatalf("expected bookmark to be shared")
	}
}
