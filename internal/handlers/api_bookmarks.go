package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"linkding-go/internal/database"
	"linkding-go/internal/models"
	"linkding-go/internal/scraper"
)

func isValidHTTPURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}

func evaluateAutoTags(rulesStr, targetURL string) []string {
	if rulesStr == "" || targetURL == "" {
		return []string{}
	}
	lowerURL := strings.ToLower(targetURL)
	seen := make(map[string]struct{})
	var tags []string
	for _, line := range strings.Split(rulesStr, "\n") {
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		if strings.Contains(lowerURL, strings.ToLower(parts[0])) {
			for _, rawTag := range parts[1:] {
				tag := strings.TrimPrefix(rawTag, "#")
				if tag == "" {
					continue
				}
				if _, ok := seen[tag]; !ok {
					seen[tag] = struct{}{}
					tags = append(tags, tag)
				}
			}
		}
	}
	if tags == nil {
		return []string{}
	}
	return tags
}

type BookmarkAPIHandler struct {
	db *database.DB
}

func NewBookmarkAPIHandler(db *database.DB) *BookmarkAPIHandler {
	return &BookmarkAPIHandler{db: db}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// ServeHTTP routes /api/bookmarks/* requests
func (h *BookmarkAPIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/bookmarks")
	path = strings.Trim(path, "/")

	// GET /api/bookmarks/check/
	if path == "check" && r.Method == http.MethodGet {
		h.handleCheck(w, r, user)
		return
	}

	// GET /api/bookmarks/counts/
	if path == "counts" && r.Method == http.MethodGet {
		h.handleCounts(w, r, user)
		return
	}

	// GET /api/bookmarks/archived/
	if path == "archived" && r.Method == http.MethodGet {
		h.handleList(w, r, user, true)
		return
	}

	// POST /api/bookmarks/bulk/
	if path == "bulk" && r.Method == http.MethodPost {
		h.handleBulk(w, r, user)
		return
	}

	// /api/bookmarks or /api/bookmarks/
	if path == "" {
		switch r.Method {
		case http.MethodGet:
			isArchParam := strings.ToLower(r.URL.Query().Get("is_archived"))
			isArchived := isArchParam == "yes" || isArchParam == "true" || isArchParam == "1"
			h.handleList(w, r, user, isArchived)
		case http.MethodPost:
			h.handleCreate(w, r, user)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method not allowed"})
		}
		return
	}

	// /api/bookmarks/<id>/...
	parts := strings.Split(path, "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
		return
	}

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			h.handleGet(w, r, user, id)
		case http.MethodPut, http.MethodPatch:
			h.handleUpdate(w, r, user, id)
		case http.MethodDelete:
			h.handleDelete(w, r, user, id)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method not allowed"})
		}
		return
	}

	if len(parts) == 2 {
		subAction := parts[1]
		if (subAction == "archive" || subAction == "unarchive") && r.Method == http.MethodPost {
			err := h.db.ArchiveBookmark(user.ID, id, subAction == "archive")
			if errors.Is(err, sql.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
				return
			}
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
}

func (h *BookmarkAPIHandler) handleCounts(w http.ResponseWriter, r *http.Request, user *models.User) {
	all, unread, archived, err := h.db.GetBookmarkCounts(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{
		"all":      all,
		"unread":   unread,
		"archived": archived,
	})
}

func (h *BookmarkAPIHandler) handleList(w http.ResponseWriter, r *http.Request, user *models.User, isArchived bool) {
	q := r.URL.Query().Get("q")
	unread := r.URL.Query().Get("unread")
	shared := r.URL.Query().Get("shared")
	sort := r.URL.Query().Get("sort")

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	res, err := h.db.ListBookmarks(user.ID, q, unread, shared, isArchived, sort, limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}

	// Build next / prev URLs matching DRF format while preserving query params
	if offset+limit < res.Count {
		params := r.URL.Query()
		params.Set("limit", strconv.Itoa(limit))
		params.Set("offset", strconv.Itoa(offset+limit))
		nextURL := r.URL.Path + "?" + params.Encode()
		res.Next = &nextURL
	}
	if offset > 0 {
		prevOffset := offset - limit
		if prevOffset < 0 {
			prevOffset = 0
		}
		params := r.URL.Query()
		params.Set("limit", strconv.Itoa(limit))
		params.Set("offset", strconv.Itoa(prevOffset))
		prevURL := r.URL.Path + "?" + params.Encode()
		res.Previous = &prevURL
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *BookmarkAPIHandler) handleCheck(w http.ResponseWriter, r *http.Request, user *models.User) {
	targetURL := r.URL.Query().Get("url")
	if targetURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Missing url parameter"})
		return
	}

	existing, _ := h.db.GetBookmarkByURL(user.ID, targetURL)
	meta := scraper.ScrapeMetadata(targetURL)

	var autoTags []string
	if profile, err := h.db.GetUserProfile(user.ID); err == nil && profile != nil {
		autoTags = evaluateAutoTags(profile.AutoTaggingRules, targetURL)
	}
	if autoTags == nil {
		autoTags = []string{}
	}

	resp := models.CheckResponse{
		Bookmark: existing,
		Metadata: meta,
		AutoTags: autoTags,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *BookmarkAPIHandler) handleCreate(w http.ResponseWriter, r *http.Request, user *models.User) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload models.CreateBookmarkPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Invalid JSON"})
		return
	}

	if payload.URL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"url": "This field is required."})
		return
	}
	if !isValidHTTPURL(payload.URL) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"url": "URL must start with http:// or https://"})
		return
	}

	// Apply auto-tagging rules if user has them configured
	if profile, err := h.db.GetUserProfile(user.ID); err == nil && profile != nil {
		autoTags := evaluateAutoTags(profile.AutoTaggingRules, payload.URL)
		if len(autoTags) > 0 {
			seen := make(map[string]struct{}, len(payload.TagNames))
			for _, t := range payload.TagNames {
				seen[t] = struct{}{}
			}
			for _, at := range autoTags {
				if _, ok := seen[at]; !ok {
					payload.TagNames = append(payload.TagNames, at)
					seen[at] = struct{}{}
				}
			}
		}
	}

	// Auto-fill title/description/preview from web metadata if not provided
	if (payload.Title == "" || payload.PreviewImageURL == nil) && r.URL.Query().Get("disable_scraping") != "true" {
		meta := scraper.ScrapeMetadata(payload.URL)
		if payload.Title == "" {
			if meta.Title != "" {
				payload.Title = meta.Title
			} else {
				payload.Title = payload.URL
			}
		}
		if payload.Description == "" && meta.Description != "" {
			payload.Description = meta.Description
		}
		if payload.PreviewImageURL == nil && meta.PreviewImage != nil && isValidHTTPURL(*meta.PreviewImage) {
			payload.PreviewImageURL = meta.PreviewImage
		}
	}

	b, err := h.db.CreateBookmark(user.ID, payload)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, b)
}

func (h *BookmarkAPIHandler) handleGet(w http.ResponseWriter, r *http.Request, user *models.User, id int64) {
	b, err := h.db.GetBookmarkByID(user.ID, id)
	if err != nil || b == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *BookmarkAPIHandler) handleUpdate(w http.ResponseWriter, r *http.Request, user *models.User, id int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload models.UpdateBookmarkPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Invalid JSON"})
		return
	}

	if payload.URL != nil && *payload.URL != "" && !isValidHTTPURL(*payload.URL) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"url": "URL must start with http:// or https://"})
		return
	}

	b, err := h.db.UpdateBookmark(user.ID, id, payload)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, b)
}

func (h *BookmarkAPIHandler) handleDelete(w http.ResponseWriter, r *http.Request, user *models.User, id int64) {
	if err := h.db.DeleteBookmark(user.ID, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BookmarkAPIHandler) handleBulk(w http.ResponseWriter, r *http.Request, user *models.User) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload struct {
		Action      string  `json:"action"`
		BookmarkIDs []int64 `json:"bookmark_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.BookmarkIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Invalid bulk request payload"})
		return
	}

	var err error
	switch payload.Action {
	case "archive":
		err = h.db.BulkArchive(user.ID, payload.BookmarkIDs, true)
	case "unarchive":
		err = h.db.BulkArchive(user.ID, payload.BookmarkIDs, false)
	case "mark_read", "mark_as_read":
		err = h.db.BulkSetUnread(user.ID, payload.BookmarkIDs, false)
	case "mark_unread", "mark_as_unread":
		err = h.db.BulkSetUnread(user.ID, payload.BookmarkIDs, true)
	case "delete":
		err = h.db.BulkDelete(user.ID, payload.BookmarkIDs)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Unknown action"})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"success": true, "count": len(payload.BookmarkIDs)})
}


