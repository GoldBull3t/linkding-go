package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"linkding-go/internal/config"
	"linkding-go/internal/database"
	"linkding-go/internal/models"
)

func setupTestAPI(t *testing.T) (*database.DB, *AuthMiddleware, *BookmarkAPIHandler, *TagAPIHandler, string) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		DataDir:           dir,
		DBPath:            dir + "/api_test.db",
		SuperuserName:     "admin",
		SuperuserPassword: "secret",
		InitialToken:      "tok123",
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return db, NewAuthMiddleware(db), NewBookmarkAPIHandler(db), NewTagAPIHandler(db), "tok123"
}

func TestBookmarkAPIBugFixes(t *testing.T) {
	db, auth, bHandler, tHandler, token := setupTestAPI(t)

	mux := http.NewServeMux()
	mux.Handle("/api/bookmarks/", auth.RequireAuth(bHandler))
	mux.Handle("/api/bookmarks", auth.RequireAuth(bHandler))
	mux.Handle("/api/tags/", auth.RequireAuth(tHandler))

	// Configure auto-tagging rules
	u, _ := db.GetFirstUser()
	prof := db.DefaultUserProfile()
	prof.AutoTaggingRules = "github.com code oss"
	_ = db.SaveUserProfile(u.ID, prof)

	// 1. Reject javascript: URL
	req := httptest.NewRequest(http.MethodPost, "/api/bookmarks/?disable_scraping=true", strings.NewReader(`{"url":"javascript:alert(1)","title":"XSS"}`))
	req.Header.Set("Authorization", "Token "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for javascript: URL, got %d", rec.Code)
	}

	// 2. Create bookmark with auto-tagging
	req = httptest.NewRequest(http.MethodPost, "/api/bookmarks/?disable_scraping=true", strings.NewReader(`{"url":"https://github.com/example/repo","title":"Repo","unread":true}`))
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created models.Bookmark
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if len(created.TagNames) != 2 {
		t.Fatalf("expected auto-tags [code oss], got %v", created.TagNames)
	}

	// 3. Create archived bookmark
	req = httptest.NewRequest(http.MethodPost, "/api/bookmarks/?disable_scraping=true", strings.NewReader(`{"url":"https://example.com/arch","title":"Archived Item","is_archived":true}`))
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	// 4. Filter ?is_archived=yes on /api/bookmarks/
	req = httptest.NewRequest(http.MethodGet, "/api/bookmarks/?is_archived=yes&limit=10", nil)
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var archResp models.PaginatedResponse[models.Bookmark]
	_ = json.Unmarshal(rec.Body.Bytes(), &archResp)
	if archResp.Count != 1 || archResp.Results[0].Title != "Archived Item" {
		t.Fatalf("expected 1 archived item, got %+v", archResp)
	}

	// 5. Counts endpoint
	req = httptest.NewRequest(http.MethodGet, "/api/bookmarks/counts/", nil)
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for counts, got %d", rec.Code)
	}
	var counts map[string]int
	_ = json.Unmarshal(rec.Body.Bytes(), &counts)
	if counts["all"] != 1 || counts["unread"] != 1 || counts["archived"] != 1 {
		t.Fatalf("unexpected counts: %+v", counts)
	}

	// 6. Bulk mark_as_read (frontend action name)
	bulkBody, _ := json.Marshal(map[string]any{
		"action":       "mark_as_read",
		"bookmark_ids": []int64{created.ID},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/bookmarks/bulk/", bytes.NewReader(bulkBody))
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for bulk mark_as_read, got %d: %s", rec.Code, rec.Body.String())
	}

	// 7. 404 on non-existent archive & tag delete
	req = httptest.NewRequest(http.MethodPost, "/api/bookmarks/99999/archive/", nil)
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing bookmark archive, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/tags/99999/", nil)
	req.Header.Set("Authorization", "Token "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing tag delete, got %d", rec.Code)
	}
}
