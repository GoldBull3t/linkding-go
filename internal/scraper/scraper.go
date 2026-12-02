package scraper

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"linkding-go/internal/models"

	"golang.org/x/net/html"
)

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

var safeDialer = &net.Dialer{Timeout: 4 * time.Second}

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				if isBlockedIP(ip.IP) {
					return nil, fmt.Errorf("blocked private or loopback IP: %s", ip.IP.String())
				}
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("no IP addresses resolved for %s", host)
			}
			return safeDialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return fmt.Errorf("unsupported redirect scheme: %s", req.URL.Scheme)
		}
		return nil
	},
}

// ScrapeMetadata fetches a website and extracts its title, description, and preview image
func ScrapeMetadata(targetURL string) models.WebsiteMetadata {
	res := models.WebsiteMetadata{
		URL: targetURL,
	}

	parsed, err := url.Parse(targetURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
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
	var titleBuilder strings.Builder
	var desc, ogTitle, ogDesc, ogImage string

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
				} else if property == "og:image" && ogImage == "" {
					ogImage = content
				}
			}
		case html.TextToken:
			if inTitle {
				titleBuilder.WriteString(z.Token().Data)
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
	title := strings.TrimSpace(titleBuilder.String())
	if title != "" {
		res.Title = title
	} else if ogTitle != "" {
		res.Title = strings.TrimSpace(ogTitle)
	}

	if desc != "" {
		res.Description = strings.TrimSpace(desc)
	} else if ogDesc != "" {
		res.Description = strings.TrimSpace(ogDesc)
	}

	if ogImage != "" {
		trimmedImg := strings.TrimSpace(ogImage)
		res.PreviewImage = &trimmedImg
	}

	return res
}

