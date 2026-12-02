package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"linkding-go/internal/config"
	"linkding-go/internal/models"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func Open(cfg *config.Config) (*DB, error) {
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	conn, err := sql.Open("sqlite", cfg.DBPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// For SQLite, limit idle and open connections to avoid memory/file descriptor bloat
	conn.SetMaxOpenConns(5)
	conn.SetMaxIdleConns(2)
	conn.SetConnMaxLifetime(1 * time.Hour)

	db := &DB{conn: conn}
	if err := db.initSchema(cfg); err != nil {
		conn.Close()
		return nil, err
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) initSchema(cfg *config.Config) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		api_token TEXT UNIQUE NOT NULL,
		date_joined DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS bookmarks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT NOT NULL,
		url_normalized TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		notes TEXT NOT NULL,
		is_archived BOOLEAN NOT NULL DEFAULT 0,
		unread BOOLEAN NOT NULL DEFAULT 0,
		shared BOOLEAN NOT NULL DEFAULT 0,
		date_added DATETIME NOT NULL,
		date_modified DATETIME NOT NULL,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_bookmarks_url_norm ON bookmarks(url_normalized);
	CREATE INDEX IF NOT EXISTS idx_bookmarks_user ON bookmarks(user_id);
	CREATE INDEX IF NOT EXISTS idx_bookmarks_archived ON bookmarks(is_archived);

	CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		date_added DATETIME NOT NULL,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		UNIQUE(name, user_id)
	);

	CREATE TABLE IF NOT EXISTS bookmark_tags (
		bookmark_id INTEGER NOT NULL REFERENCES bookmarks(id) ON DELETE CASCADE,
		tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
		PRIMARY KEY(bookmark_id, tag_id)
	);

	CREATE TABLE IF NOT EXISTS user_profiles (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		settings_json TEXT NOT NULL
	);
	`

	if _, err := db.conn.Exec(schema); err != nil {
		return fmt.Errorf("schema initialization failed: %w", err)
	}

	// Safe migration for existing databases
	_, _ = db.conn.Exec("ALTER TABLE bookmarks ADD COLUMN preview_image_url TEXT NOT NULL DEFAULT ''")

	// Ensure at least one user exists
	var count int
	if err := db.conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		token := cfg.InitialToken
		if token == "" {
			token = generateRandomToken(20)
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.SuperuserPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		_, err = db.conn.Exec(
			"INSERT INTO users (username, password_hash, api_token, date_joined) VALUES (?, ?, ?, ?)",
			cfg.SuperuserName, string(hash), token, time.Now().UTC(),
		)
		if err != nil {
			return fmt.Errorf("failed to create initial user: %w", err)
		}

		// Also write the initial API token to a file in data dir for easy discovery
		tokenFile := filepath.Join(cfg.DataDir, "api_token.txt")
		_ = os.WriteFile(tokenFile, []byte(token), 0600)
	}

	return nil
}

func generateRandomToken(bytesLen int) string {
	b := make([]byte, bytesLen)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NormalizeURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return strings.TrimSpace(rawURL)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	// Remove default ports
	if u.Scheme == "http" && strings.HasSuffix(u.Host, ":80") {
		u.Host = strings.TrimSuffix(u.Host, ":80")
	} else if u.Scheme == "https" && strings.HasSuffix(u.Host, ":443") {
		u.Host = strings.TrimSuffix(u.Host, ":443")
	}
	// Trim trailing slash on root
	if u.Path == "/" {
		u.Path = ""
	}
	return u.String()
}

func (db *DB) AuthenticateToken(token string) (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, username, password_hash, api_token, date_joined FROM users WHERE api_token = ?",
		token,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.APIToken, &user.DateJoined)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) AuthenticatePassword(username, password string) (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, username, password_hash, api_token, date_joined FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.APIToken, &user.DateJoined)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) GetUserByID(id int64) (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, username, password_hash, api_token, date_joined FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.APIToken, &user.DateJoined)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) GetFirstUser() (*models.User, error) {
	var user models.User
	err := db.conn.QueryRow(
		"SELECT id, username, password_hash, api_token, date_joined FROM users ORDER BY id ASC LIMIT 1",
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.APIToken, &user.DateJoined)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) RegenerateAPIToken(userID int64) (string, error) {
	newToken := generateRandomToken(20)
	_, err := db.conn.Exec("UPDATE users SET api_token = ? WHERE id = ?", newToken, userID)
	return newToken, err
}

func (db *DB) ChangePassword(userID int64, oldPassword, newPassword string) error {
	var hash string
	err := db.conn.QueryRow("SELECT password_hash FROM users WHERE id = ?", userID).Scan(&hash)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(oldPassword)); err != nil {
		return fmt.Errorf("current password is incorrect")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.conn.Exec("UPDATE users SET password_hash = ? WHERE id = ?", string(newHash), userID)
	return err
}

func (db *DB) DefaultUserProfile() *models.UserProfile {
	return &models.UserProfile{
		Theme:                 "auto",
		BookmarkDateDisplay:   "relative",
		BookmarkDescription:   "inline",
		BookmarkLinkTarget:    "_blank",
		DisplayURL:            true,
		PermanentNotes:        false,
		BookmarkActions:       []string{"view", "edit", "archive", "remove"},
		ItemsPerPage:          30,
		StickyPagination:      false,
		CollapseSidePanel:     false,
		HideBundles:           false,
		TagSearch:             "strict",
		EnableLegacySearch:    false,
		TagGrouping:           "alphabetical",
		AutoTaggingRules:      "",
		EnableFavicons:        true,
		EnablePreviewImages:   false,
		WebArchiveIntegration: "disabled",
		EnableSharing:         false,
		EnablePublicSharing:   false,
		DefaultUnread:         false,
		DefaultShared:         false,
		CustomCSS:             "",
		LandingPage:           "login",
		GuestProfile:          "standard",
		PrefetchOnHover:       false,
		SearchPreferences: models.SearchPreferences{
			Sort:   "added_desc",
			Shared: "off",
			Unread: "off",
		},
		Version: "1.47.0",
	}
}

func (db *DB) GetUserProfile(userID int64) (*models.UserProfile, error) {
	var jsonStr string
	err := db.conn.QueryRow("SELECT settings_json FROM user_profiles WHERE user_id = ?", userID).Scan(&jsonStr)
	if err == sql.ErrNoRows {
		return db.DefaultUserProfile(), nil
	} else if err != nil {
		return nil, err
	}

	profile := db.DefaultUserProfile()
	if err := json.Unmarshal([]byte(jsonStr), profile); err != nil {
		return db.DefaultUserProfile(), nil
	}
	return profile, nil
}

func (db *DB) SaveUserProfile(userID int64, profile *models.UserProfile) error {
	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	_, err = db.conn.Exec(
		"INSERT INTO user_profiles (user_id, settings_json) VALUES (?, ?) ON CONFLICT(user_id) DO UPDATE SET settings_json = excluded.settings_json",
		userID, string(data),
	)
	return err
}

func (db *DB) GetBookmarkByURL(userID int64, rawURL string) (*models.Bookmark, error) {
	normalized := NormalizeURL(rawURL)
	query := `
	SELECT id, url, url_normalized, title, description, notes, preview_image_url, is_archived, unread, shared, date_added, date_modified
	FROM bookmarks
	WHERE user_id = ? AND (url_normalized = ? OR url = ?)
	LIMIT 1
	`
	var b models.Bookmark
	var previewImg string
	err := db.conn.QueryRow(query, userID, normalized, rawURL).Scan(
		&b.ID, &b.URL, &b.URLNormalized, &b.Title, &b.Description, &b.Notes, &previewImg,
		&b.IsArchived, &b.Unread, &b.Shared, &b.DateAdded, &b.DateModified,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if previewImg != "" {
		b.PreviewImageURL = &previewImg
	}

	tags, err := db.getBookmarkTags(b.ID)
	if err != nil {
		return nil, err
	}
	b.TagNames = tags
	return &b, nil
}

func (db *DB) GetBookmarkByID(userID int64, id int64) (*models.Bookmark, error) {
	query := `
	SELECT id, url, url_normalized, title, description, notes, preview_image_url, is_archived, unread, shared, date_added, date_modified
	FROM bookmarks
	WHERE user_id = ? AND id = ?
	LIMIT 1
	`
	var b models.Bookmark
	var previewImg string
	err := db.conn.QueryRow(query, userID, id).Scan(
		&b.ID, &b.URL, &b.URLNormalized, &b.Title, &b.Description, &b.Notes, &previewImg,
		&b.IsArchived, &b.Unread, &b.Shared, &b.DateAdded, &b.DateModified,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if previewImg != "" {
		b.PreviewImageURL = &previewImg
	}

	tags, err := db.getBookmarkTags(b.ID)
	if err != nil {
		return nil, err
	}
	b.TagNames = tags
	return &b, nil
}

func (db *DB) getBookmarkTags(bookmarkID int64) ([]string, error) {
	rows, err := db.conn.Query(`
		SELECT t.name
		FROM tags t
		JOIN bookmark_tags bt ON bt.tag_id = t.id
		WHERE bt.bookmark_id = ?
		ORDER BY LOWER(t.name) ASC
	`, bookmarkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			tags = append(tags, name)
		}
	}
	return tags, nil
}

func (db *DB) ListBookmarks(userID int64, q string, unread, shared string, isArchived bool, sort string, limit, offset int) (*models.PaginatedResponse[models.Bookmark], error) {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	conditions := []string{"b.user_id = ?", "b.is_archived = ?"}
	args := []any{userID, isArchived}

	if unread == "yes" {
		conditions = append(conditions, "b.unread = 1")
	} else if unread == "no" {
		conditions = append(conditions, "b.unread = 0")
	}

	if shared == "yes" {
		conditions = append(conditions, "b.shared = 1")
	} else if shared == "no" {
		conditions = append(conditions, "b.shared = 0")
	}

	// Parse search query
	if strings.TrimSpace(q) != "" {
		terms := strings.Fields(q)
		for _, term := range terms {
			if strings.HasPrefix(term, "#") {
				tagName := strings.TrimPrefix(term, "#")
				conditions = append(conditions, "EXISTS (SELECT 1 FROM bookmark_tags bt JOIN tags t ON t.id = bt.tag_id WHERE bt.bookmark_id = b.id AND LOWER(t.name) = LOWER(?))")
				args = append(args, tagName)
			} else if strings.HasPrefix(term, "!") {
				tagName := strings.TrimPrefix(term, "!")
				conditions = append(conditions, "NOT EXISTS (SELECT 1 FROM bookmark_tags bt JOIN tags t ON t.id = bt.tag_id WHERE bt.bookmark_id = b.id AND LOWER(t.name) = LOWER(?))")
				args = append(args, tagName)
			} else {
				likePattern := "%" + strings.ToLower(term) + "%"
				conditions = append(conditions, "(LOWER(b.title) LIKE ? OR LOWER(b.description) LIKE ? OR LOWER(b.notes) LIKE ? OR LOWER(b.url) LIKE ?)")
				args = append(args, likePattern, likePattern, likePattern, likePattern)
			}
		}
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM bookmarks b " + whereClause
	var total int
	if err := db.conn.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	// Sort order
	orderBy := "b.date_added DESC"
	switch sort {
	case "added_asc":
		orderBy = "b.date_added ASC"
	case "modified_desc":
		orderBy = "b.date_modified DESC"
	case "modified_asc":
		orderBy = "b.date_modified ASC"
	case "title_asc":
		orderBy = "LOWER(b.title) ASC"
	case "title_desc":
		orderBy = "LOWER(b.title) DESC"
	}

	query := fmt.Sprintf(`
		SELECT b.id, b.url, b.url_normalized, b.title, b.description, b.notes, b.preview_image_url, b.is_archived, b.unread, b.shared, b.date_added, b.date_modified
		FROM bookmarks b
		%s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereClause, orderBy)

	queryArgs := append(args, limit, offset)
	rows, err := db.conn.Query(query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]models.Bookmark, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		var b models.Bookmark
		var previewImg string
		if err := rows.Scan(
			&b.ID, &b.URL, &b.URLNormalized, &b.Title, &b.Description, &b.Notes, &previewImg,
			&b.IsArchived, &b.Unread, &b.Shared, &b.DateAdded, &b.DateModified,
		); err != nil {
			return nil, err
		}
		if previewImg != "" {
			img := previewImg
			b.PreviewImageURL = &img
		}
		b.TagNames = make([]string, 0)
		results = append(results, b)
		ids = append(ids, b.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(ids) > 0 {
		tagsMap, err := db.getTagsForBookmarks(ids)
		if err != nil {
			return nil, err
		}
		for i := range results {
			if t, ok := tagsMap[results[i].ID]; ok {
				results[i].TagNames = t
			}
		}
	}

	return &models.PaginatedResponse[models.Bookmark]{
		Count:   total,
		Results: results,
	}, nil
}

func (db *DB) getTagsForBookmarks(bookmarkIDs []int64) (map[int64][]string, error) {
	result := make(map[int64][]string, len(bookmarkIDs))
	if len(bookmarkIDs) == 0 {
		return result, nil
	}
	placeholders, idArgs := buildInClause(bookmarkIDs)
	query := fmt.Sprintf(`
		SELECT bt.bookmark_id, t.name
		FROM bookmark_tags bt
		JOIN tags t ON t.id = bt.tag_id
		WHERE bt.bookmark_id IN (%s)
		ORDER BY LOWER(t.name) ASC
	`, placeholders)
	rows, err := db.conn.Query(query, idArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var bID int64
		var name string
		if err := rows.Scan(&bID, &name); err != nil {
			return nil, err
		}
		result[bID] = append(result[bID], name)
	}
	return result, rows.Err()
}

func (db *DB) GetBookmarkCounts(userID int64) (allCount, unreadCount, archivedCount int, err error) {
	err = db.conn.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN is_archived = 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_archived = 0 AND unread = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_archived = 1 THEN 1 ELSE 0 END), 0)
		FROM bookmarks
		WHERE user_id = ?
	`, userID).Scan(&allCount, &unreadCount, &archivedCount)
	return
}

func (db *DB) CreateBookmark(userID int64, p models.CreateBookmarkPayload) (*models.Bookmark, error) {
	norm := NormalizeURL(p.URL)

	// Check if already exists; if so, update instead (exact linkding behavior!)
	existing, err := db.GetBookmarkByURL(userID, p.URL)
	if err == nil && existing != nil {
		updatePayload := models.UpdateBookmarkPayload{
			Title:       &p.Title,
			Description: &p.Description,
			Notes:       &p.Notes,
			IsArchived:  &p.IsArchived,
			Unread:      &p.Unread,
			Shared:      &p.Shared,
			TagNames:    p.TagNames,
		}
		return db.UpdateBookmark(userID, existing.ID, updatePayload)
	}

	now := time.Now().UTC()
	tx, err := db.conn.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	previewImg := ""
	if p.PreviewImageURL != nil {
		previewImg = *p.PreviewImageURL
	}

	res, err := tx.Exec(`
		INSERT INTO bookmarks (url, url_normalized, title, description, notes, preview_image_url, is_archived, unread, shared, date_added, date_modified, user_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, p.URL, norm, p.Title, p.Description, p.Notes, previewImg, p.IsArchived, p.Unread, p.Shared, now, now, userID)
	if err != nil {
		return nil, err
	}

	bookmarkID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	if err := db.setBookmarkTagsTx(tx, userID, bookmarkID, p.TagNames); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return db.GetBookmarkByID(userID, bookmarkID)
}

func (db *DB) UpdateBookmark(userID int64, id int64, p models.UpdateBookmarkPayload) (*models.Bookmark, error) {
	existing, err := db.GetBookmarkByID(userID, id)
	if err != nil || existing == nil {
		return nil, fmt.Errorf("bookmark not found")
	}

	urlVal := existing.URL
	if p.URL != nil && *p.URL != "" {
		urlVal = *p.URL
	}
	normVal := NormalizeURL(urlVal)

	titleVal := existing.Title
	if p.Title != nil {
		titleVal = *p.Title
	}

	descVal := existing.Description
	if p.Description != nil {
		descVal = *p.Description
	}

	notesVal := existing.Notes
	if p.Notes != nil {
		notesVal = *p.Notes
	}

	archivedVal := existing.IsArchived
	if p.IsArchived != nil {
		archivedVal = *p.IsArchived
	}

	unreadVal := existing.Unread
	if p.Unread != nil {
		unreadVal = *p.Unread
	}

	sharedVal := existing.Shared
	if p.Shared != nil {
		sharedVal = *p.Shared
	}

	now := time.Now().UTC()
	tx, err := db.conn.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE bookmarks
		SET url = ?, url_normalized = ?, title = ?, description = ?, notes = ?, is_archived = ?, unread = ?, shared = ?, date_modified = ?
		WHERE id = ? AND user_id = ?
	`, urlVal, normVal, titleVal, descVal, notesVal, archivedVal, unreadVal, sharedVal, now, id, userID)
	if err != nil {
		return nil, err
	}

	if p.TagNames != nil {
		if err := db.setBookmarkTagsTx(tx, userID, id, p.TagNames); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return db.GetBookmarkByID(userID, id)
}

func (db *DB) setBookmarkTagsTx(tx *sql.Tx, userID int64, bookmarkID int64, tagNames []string) error {
	// Remove existing tags for this bookmark
	if _, err := tx.Exec("DELETE FROM bookmark_tags WHERE bookmark_id = ?", bookmarkID); err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, rawTag := range tagNames {
		tagName := strings.TrimSpace(rawTag)
		if tagName == "" {
			continue
		}

		// Insert tag if not exists
		_, _ = tx.Exec("INSERT OR IGNORE INTO tags (name, date_added, user_id) VALUES (?, ?, ?)", tagName, now, userID)

		var tagID int64
		if err := tx.QueryRow("SELECT id FROM tags WHERE name = ? AND user_id = ?", tagName, userID).Scan(&tagID); err != nil {
			continue
		}

		_, _ = tx.Exec("INSERT OR IGNORE INTO bookmark_tags (bookmark_id, tag_id) VALUES (?, ?)", bookmarkID, tagID)
	}

	return nil
}

func (db *DB) DeleteBookmark(userID int64, id int64) error {
	_, err := db.conn.Exec("DELETE FROM bookmarks WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (db *DB) ArchiveBookmark(userID int64, id int64, archive bool) error {
	now := time.Now().UTC()
	res, err := db.conn.Exec("UPDATE bookmarks SET is_archived = ?, date_modified = ? WHERE id = ? AND user_id = ?", archive, now, id, userID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (db *DB) ListTags(userID int64, limit, offset int) (*models.PaginatedResponse[models.Tag], error) {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := db.conn.QueryRow("SELECT COUNT(*) FROM tags WHERE user_id = ?", userID).Scan(&total); err != nil {
		return nil, err
	}

	rows, err := db.conn.Query(`
		SELECT id, name, date_added
		FROM tags
		WHERE user_id = ?
		ORDER BY LOWER(name) ASC
		LIMIT ? OFFSET ?
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]models.Tag, 0)
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.DateAdded); err == nil {
			tags = append(tags, t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &models.PaginatedResponse[models.Tag]{
		Count:   total,
		Results: tags,
	}, nil
}

func (db *DB) GetOrCreateTag(userID int64, name string) (*models.Tag, error) {
	clean := strings.TrimSpace(name)
	now := time.Now().UTC()
	_, _ = db.conn.Exec("INSERT OR IGNORE INTO tags (name, date_added, user_id) VALUES (?, ?, ?)", clean, now, userID)

	var t models.Tag
	err := db.conn.QueryRow("SELECT id, name, date_added FROM tags WHERE name = ? AND user_id = ?", clean, userID).Scan(&t.ID, &t.Name, &t.DateAdded)
	return &t, err
}

func (db *DB) DeleteTag(userID int64, id int64) error {
	res, err := db.conn.Exec("DELETE FROM tags WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func buildInClause(ids []int64) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ","), args
}

func (db *DB) BulkArchive(userID int64, ids []int64, archive bool) error {
	if len(ids) == 0 {
		return nil
	}
	ph, idArgs := buildInClause(ids)
	args := append([]any{archive, time.Now().UTC(), userID}, idArgs...)
	query := fmt.Sprintf("UPDATE bookmarks SET is_archived = ?, date_modified = ? WHERE user_id = ? AND id IN (%s)", ph)
	_, err := db.conn.Exec(query, args...)
	return err
}

func (db *DB) BulkSetUnread(userID int64, ids []int64, unread bool) error {
	if len(ids) == 0 {
		return nil
	}
	ph, idArgs := buildInClause(ids)
	args := append([]any{unread, time.Now().UTC(), userID}, idArgs...)
	query := fmt.Sprintf("UPDATE bookmarks SET unread = ?, date_modified = ? WHERE user_id = ? AND id IN (%s)", ph)
	_, err := db.conn.Exec(query, args...)
	return err
}

func (db *DB) BulkDelete(userID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	ph, idArgs := buildInClause(ids)
	args := append([]any{userID}, idArgs...)
	query := fmt.Sprintf("DELETE FROM bookmarks WHERE user_id = ? AND id IN (%s)", ph)
	_, err := db.conn.Exec(query, args...)
	return err
}


