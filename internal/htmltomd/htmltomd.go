package htmltomd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/JohannesKaufmann/html-to-markdown"
	"github.com/PuerkitoBio/goquery"
)

const (
	fetchTimeout    = 12 * time.Second
	maxHTMLBytes    = 10 << 20 // 10 MiB
	cacheTTL        = time.Hour
	maxCacheEntries = 128
	userAgent       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

var (
	ErrInvalidURL          = errors.New("invalid habr article url")
	ErrUpstream            = errors.New("habr request failed")
	ErrUpstreamRateLimited = errors.New("habr rate limited request")
	ErrArticleNotFound     = errors.New("article not found")
	ErrArticleTooLarge     = errors.New("article is too large")
	ErrEmptyArticle        = errors.New("empty data")
	ErrConversionFailed    = errors.New("failed to convert article")
	habrArticlePathPattern = regexp.MustCompile(`^/(ru|en)/(post|articles|companies/[A-Za-z0-9][\w-]*/articles)/\d+/?$`)
)

var httpClient = &http.Client{
	Timeout: fetchTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		return validateHabrHost(req.URL)
	},
}

type MD struct {
	Title   string
	Content string
}

type cacheEntry struct {
	md        *MD
	expiresAt time.Time
}

type resultCache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
}

var cache = &resultCache{entries: make(map[string]cacheEntry)}

func (c *resultCache) get(key string) (*MD, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	md := *entry.md
	return &md, true
}

func (c *resultCache) set(key string, value *MD) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if len(c.entries) >= maxCacheEntries {
		for k, entry := range c.entries {
			if now.After(entry.expiresAt) {
				delete(c.entries, k)
			}
		}
		for len(c.entries) >= maxCacheEntries {
			for k := range c.entries {
				delete(c.entries, k)
				break
			}
		}
	}

	md := *value
	c.entries[key] = cacheEntry{md: &md, expiresAt: now.Add(cacheTTL)}
}

// ValidateURL checks that the given URL points to a Habr article page.
func ValidateURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	if err := validateHabrHost(parsed); err != nil {
		return err
	}
	if !habrArticlePathPattern.MatchString(parsed.Path) {
		return fmt.Errorf("%w: not an article path", ErrInvalidURL)
	}
	return nil
}

func validateHabrHost(parsed *url.URL) error {
	if parsed.Scheme != "https" {
		return fmt.Errorf("%w: only https is allowed", ErrInvalidURL)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: userinfo is not allowed", ErrInvalidURL)
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "habr.com" && host != "www.habr.com" {
		return fmt.Errorf("%w: only habr.com is allowed", ErrInvalidURL)
	}
	if parsed.Port() != "" && parsed.Port() != "443" {
		return fmt.Errorf("%w: unexpected port", ErrInvalidURL)
	}
	return nil
}

func HTMLToMd(ctx context.Context, rawURL string) (*MD, error) {
	rawURL = strings.TrimSpace(rawURL)
	if err := ValidateURL(rawURL); err != nil {
		return nil, err
	}

	if md, ok := cache.get(rawURL); ok {
		slog.Debug("Cache hit", "url", rawURL)
		return md, nil
	}

	slog.Info("Get url", "URL", rawURL)
	doc, err := getContentFromURL(ctx, rawURL)
	if err != nil {
		slog.Error("error while get content", "err", err)
		return nil, err
	}

	articleBody := doc.Find(".tm-article-presenter__content")
	if articleBody.Length() == 0 {
		slog.Error("Empty data")
		return nil, ErrEmptyArticle
	}

	title := strings.TrimSpace(articleBody.Find("h1.tm-title").First().Text())
	if title == "" {
		title = strings.TrimSpace(doc.Find("h1.tm-title").First().Text())
	}

	converter := md.NewConverter("https://habr.com", true, nil)

	htmlContent, err := articleBody.Html()
	if err != nil {
		slog.Error("Error with get html")
		return nil, fmt.Errorf("%w: %v", ErrConversionFailed, err)
	}

	markdownText, err := converter.ConvertString(htmlContent)
	if err != nil {
		slog.Error("Error while convert data")
		return nil, fmt.Errorf("%w: %v", ErrConversionFailed, err)
	}

	result := &MD{
		Title:   title,
		Content: markdownText,
	}
	cache.set(rawURL, result)
	return result, nil
}

func getContentFromURL(ctx context.Context, rawURL string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusTooManyRequests:
		return nil, ErrUpstreamRateLimited
	case http.StatusNotFound, http.StatusGone:
		return nil, ErrArticleNotFound
	default:
		return nil, fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}

	rawHTML, err := io.ReadAll(io.LimitReader(resp.Body, maxHTMLBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if len(rawHTML) > maxHTMLBytes {
		return nil, ErrArticleTooLarge
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(rawHTML))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	return doc, nil
}
