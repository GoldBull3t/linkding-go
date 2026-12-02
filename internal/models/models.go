package models

import (
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	APIToken     string    `json:"api_token"`
	DateJoined   time.Time `json:"date_joined"`
}

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	DateAdded time.Time `json:"date_added"`
}

type Bookmark struct {
	ID                    int64     `json:"id"`
	URL                   string    `json:"url"`
	URLNormalized         string    `json:"-"`
	Title                 string    `json:"title"`
	Description           string    `json:"description"`
	Notes                 string    `json:"notes"`
	WebArchiveSnapshotURL *string   `json:"web_archive_snapshot_url"`
	FaviconURL            *string   `json:"favicon_url"`
	PreviewImageURL       *string   `json:"preview_image_url"`
	IsArchived            bool      `json:"is_archived"`
	Unread                bool      `json:"unread"`
	Shared                bool      `json:"shared"`
	TagNames              []string  `json:"tag_names"`
	DateAdded             time.Time `json:"date_added"`
	DateModified          time.Time `json:"date_modified"`
	WebsiteTitle          *string   `json:"website_title"`
	WebsiteDescription    *string   `json:"website_description"`
}

type PaginatedResponse[T any] struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []T     `json:"results"`
}

type WebsiteMetadata struct {
	URL          string  `json:"url"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	PreviewImage *string `json:"preview_image"`
}

type CheckResponse struct {
	Bookmark *Bookmark       `json:"bookmark"`
	Metadata WebsiteMetadata `json:"metadata"`
	AutoTags []string        `json:"auto_tags"`
}

type SearchPreferences struct {
	Sort   string `json:"sort"`
	Shared string `json:"shared"`
	Unread string `json:"unread"`
}

type UserProfile struct {
	Theme                 string            `json:"theme"`
	BookmarkDateDisplay   string            `json:"bookmark_date_display"`
	BookmarkDescription   string            `json:"bookmark_description"`
	BookmarkLinkTarget    string            `json:"bookmark_link_target"`
	DisplayURL            bool              `json:"display_url"`
	PermanentNotes        bool              `json:"permanent_notes"`
	BookmarkActions       []string          `json:"bookmark_actions"`
	ItemsPerPage          int               `json:"items_per_page"`
	StickyPagination      bool              `json:"sticky_pagination"`
	CollapseSidePanel     bool              `json:"collapse_side_panel"`
	HideBundles           bool              `json:"hide_bundles"`
	TagSearch             string            `json:"tag_search"`
	EnableLegacySearch    bool              `json:"enable_legacy_search"`
	TagGrouping           string            `json:"tag_grouping"`
	AutoTaggingRules      string            `json:"auto_tagging_rules"`
	EnableFavicons        bool              `json:"enable_favicons"`
	EnablePreviewImages   bool              `json:"enable_preview_images"`
	WebArchiveIntegration string            `json:"web_archive_integration"`
	EnableSharing         bool              `json:"enable_sharing"`
	EnablePublicSharing   bool              `json:"enable_public_sharing"`
	DefaultUnread         bool              `json:"default_unread"`
	DefaultShared         bool              `json:"default_shared"`
	CustomCSS             string            `json:"custom_css"`
	LandingPage           string            `json:"landing_page"`
	GuestProfile          string            `json:"guest_profile"`
	PrefetchOnHover       bool              `json:"prefetch_on_hover"`
	SearchPreferences     SearchPreferences `json:"search_preferences"`
	Version               string            `json:"version"`
}

type CreateBookmarkPayload struct {
	URL             string   `json:"url"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Notes           string   `json:"notes"`
	PreviewImageURL *string  `json:"preview_image_url,omitempty"`
	IsArchived      bool     `json:"is_archived"`
	Unread          bool     `json:"unread"`
	Shared          bool     `json:"shared"`
	TagNames        []string `json:"tag_names"`
}

type UpdateBookmarkPayload struct {
	URL         *string  `json:"url"`
	Title       *string  `json:"title"`
	Description *string  `json:"description"`
	Notes       *string  `json:"notes"`
	IsArchived  *bool    `json:"is_archived"`
	Unread      *bool    `json:"unread"`
	Shared      *bool    `json:"shared"`
	TagNames    []string `json:"tag_names"`
}

