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
func (db *DB) ImportNetscapeHTML(userID int64, r io.Reader) (int, error) {
	z := nethtml.NewTokenizer(r)
	importedCount := 0

	var currentHREF string
	var currentTags string
	var currentTitle string
	var inA bool

	for {
		tt := z.Next()
		if tt == nethtml.ErrorToken {
			break
		}

		switch tt {
		case nethtml.StartTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "a") {
				inA = true
				currentHREF = ""
				currentTags = ""
				currentTitle = ""

				for _, attr := range tok.Attr {
					key := strings.ToLower(attr.Key)
					if key == "href" {
						currentHREF = attr.Val
					} else if key == "tags" {
						currentTags = attr.Val
					}
				}
			}
		case nethtml.TextToken:
			if inA {
				currentTitle += z.Token().Data
			}
		case nethtml.EndTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "a") && inA {
				inA = false
				if currentHREF != "" {
					tagList := make([]string, 0)
					if currentTags != "" {
						for _, t := range strings.Split(currentTags, ",") {
							trimmed := strings.TrimSpace(t)
							if trimmed != "" {
								tagList = append(tagList, trimmed)
							}
						}
					}

					title := strings.TrimSpace(currentTitle)
					if title == "" {
						title = currentHREF
					}

					payload := models.CreateBookmarkPayload{
						URL:      currentHREF,
						Title:    title,
						TagNames: tagList,
					}

					_, err := db.CreateBookmark(userID, payload)
					if err == nil {
						importedCount++
					}
				}
			}
		}
	}

	return importedCount, nil
}

