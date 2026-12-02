package database

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"strings"

	"linkding-go/internal/models"

	nethtml "golang.org/x/net/html"
)

// ExportNetscapeHTML generates a Netscape Bookmarks HTML file
func (db *DB) ExportNetscapeHTML(userID int64) ([]byte, error) {
	bookmarksResp, err := db.ListBookmarks(userID, "", "off", "off", false, "added_desc", 1000000, 0)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE NETSCAPE-Bookmark-file-1>\n")
	buf.WriteString("<META HTTP-EQUIV=\"Content-Type\" CONTENT=\"text/html; charset=UTF-8\">\n")
	buf.WriteString("<TITLE>Bookmarks</TITLE>\n")
	buf.WriteString("<H1>Bookmarks</H1>\n")
	buf.WriteString("<DL><p>\n")

	for _, b := range bookmarksResp.Results {
		tagStr := strings.Join(b.TagNames, ",")
		buf.WriteString(fmt.Sprintf(
			"    <DT><A HREF=\"%s\" ADD_DATE=\"%d\" TAGS=\"%s\">%s</A>\n",
			html.EscapeString(b.URL),
			b.DateAdded.Unix(),
			html.EscapeString(tagStr),
			html.EscapeString(b.Title),
		))
		if b.Description != "" {
			buf.WriteString(fmt.Sprintf("    <DD>%s\n", html.EscapeString(b.Description)))
		}
	}

	buf.WriteString("</DL><p>\n")
	return buf.Bytes(), nil
}

// ImportNetscapeHTML reads an HTML stream and imports all found bookmarks
func (db *DB) ImportNetscapeHTML(userID int64, r io.Reader, defaultShared bool) (int, error) {
	z := nethtml.NewTokenizer(r)

	type parsedItem struct {
		url         string
		title       string
		description string
		tags        []string
		shared      bool
	}

	var items []parsedItem
	var current *parsedItem
	var inA, inDD bool
	var currentTitle, currentDesc strings.Builder

	flushCurrent := func() {
		if current != nil && current.url != "" {
			t := strings.TrimSpace(currentTitle.String())
			if t == "" {
				t = current.url
			}
			current.title = t
			current.description = strings.TrimSpace(currentDesc.String())
			items = append(items, *current)
		}
		current = nil
		currentTitle.Reset()
		currentDesc.Reset()
		inA = false
		inDD = false
	}

	for {
		tt := z.Next()
		if tt == nethtml.ErrorToken {
			break
		}

		switch tt {
		case nethtml.StartTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "a") {
				flushCurrent()
				inA = true
				item := &parsedItem{shared: defaultShared}
				for _, attr := range tok.Attr {
					key := strings.ToLower(attr.Key)
					switch key {
					case "href":
						item.url = strings.TrimSpace(attr.Val)
					case "tags":
						for _, t := range strings.Split(attr.Val, ",") {
							if trimmed := strings.TrimSpace(t); trimmed != "" {
								item.tags = append(item.tags, trimmed)
							}
						}
					case "shared":
						if attr.Val == "1" || strings.EqualFold(attr.Val, "true") {
							item.shared = true
						}
					}
				}
				current = item
			} else if strings.EqualFold(tok.Data, "dd") && current != nil {
				inA = false
				inDD = true
			} else if strings.EqualFold(tok.Data, "dt") || strings.EqualFold(tok.Data, "dl") {
				inDD = false
			}
		case nethtml.TextToken:
			if inA {
				currentTitle.WriteString(z.Token().Data)
			} else if inDD {
				currentDesc.WriteString(z.Token().Data)
			}
		case nethtml.EndTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "a") {
				inA = false
			} else if strings.EqualFold(tok.Data, "dd") {
				inDD = false
			}
		}
	}
	flushCurrent()

	importedCount := 0
	for _, it := range items {
		lowerURL := strings.ToLower(it.url)
		if !strings.HasPrefix(lowerURL, "http://") && !strings.HasPrefix(lowerURL, "https://") {
			continue
		}
		payload := models.CreateBookmarkPayload{
			URL:         it.url,
			Title:       it.title,
			Description: it.description,
			Shared:      it.shared,
			TagNames:    it.tags,
		}
		if _, err := db.CreateBookmark(userID, payload); err == nil {
			importedCount++
		}
	}

	return importedCount, nil
}

