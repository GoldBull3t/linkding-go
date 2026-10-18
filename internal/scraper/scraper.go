package scraper

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"linkding-go/internal/models"

	"golang.org/x/net/html"
)

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Allow local/self-signed certs
	},
}

// ScrapeMetadata fetches a website and extracts its title and description
func ScrapeMetadata(targetURL string) models.WebsiteMetadata {
	res := models.WebsiteMetadata{
		URL: targetURL,
	}

	parsed, err := url.Parse(targetURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return res
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return res
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := httpClient.Do(req)
	if err != nil {
		return res
	}
	defer resp.Body.Close()

	// Only read first 512 KB to avoid excessive RAM usage
	limitedReader := io.LimitReader(resp.Body, 512*1024)

	z := html.NewTokenizer(limitedReader)
	var inTitle bool
	var title, desc, ogTitle, ogDesc string

	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}

		switch tt {
		case html.StartTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "title") {
				inTitle = true
			} else if strings.EqualFold(tok.Data, "meta") {
				var name, property, content string
				for _, attr := range tok.Attr {
					key := strings.ToLower(attr.Key)
					if key == "name" {
						name = strings.ToLower(attr.Val)
					} else if key == "property" {
						property = strings.ToLower(attr.Val)
					} else if key == "content" {
						content = attr.Val
					}
				}
				if name == "description" && desc == "" {
					desc = content
				} else if property == "og:description" && ogDesc == "" {
					ogDesc = content
				} else if property == "og:title" && ogTitle == "" {
					ogTitle = content
				}
			}
		case html.TextToken:
			if inTitle && title == "" {
				title = strings.TrimSpace(z.Token().Data)
			}
		case html.EndTagToken:
			tok := z.Token()
			if strings.EqualFold(tok.Data, "title") {
				inTitle = false
			}
			// Stop scanning if we reached </head> or <body>
			if strings.EqualFold(tok.Data, "head") || strings.EqualFold(tok.Data, "body") {
				goto Done
			}
		}
	}

Done:
	if title != "" {
		res.Title = title
	} else if ogTitle != "" {
		res.Title = ogTitle
	}

	if desc != "" {
		res.Description = desc
	} else if ogDesc != "" {
		res.Description = ogDesc
	}

	return res
}

