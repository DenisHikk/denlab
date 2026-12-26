package handlers

import (
	"bytes"
	"io/fs"
	"net/http"
	"strings"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
)

// SPA serves the embedded frontend, injects per-page meta tags and returns
// HTTP 404 for unknown routes while still rendering the Vue 404 page.
type SPA struct {
	staticFS   fs.FS
	store      *content.Store
	siteURL    string
	indexHTML  []byte
	fileServer http.Handler
}

func NewSPA(staticFS fs.FS, store *content.Store, siteURL string) (*SPA, error) {
	index, err := fs.ReadFile(staticFS, "index.html")
	if err != nil {
		return nil, err
	}
	return &SPA{
		staticFS:   staticFS,
		store:      store,
		siteURL:    strings.TrimRight(siteURL, "/"),
		indexHTML:  index,
		fileServer: http.FileServer(http.FS(staticFS)),
	}, nil
}

func (s *SPA) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path
	if path != "/" {
		if name := strings.TrimPrefix(path, "/"); name != "" && !strings.HasSuffix(name, "/") {
			if info, err := fs.Stat(s.staticFS, name); err == nil && !info.IsDir() {
				if strings.HasPrefix(path, "/assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "public, max-age=3600")
				}
				s.fileServer.ServeHTTP(w, r)
				return
			}
		}
	}

	// Unknown paths that look like missing assets should return plain 404.
	lastSegment := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		lastSegment = path[i+1:]
	}
	if strings.Contains(lastSegment, ".") {
		http.NotFound(w, r)
		return
	}

	status, title, description, pageType := s.metaForPath(path)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)

	html := s.injectMeta(s.indexHTML, title, description, s.siteURL+path, pageType)
	_, _ = w.Write(html)
}

func (s *SPA) metaForPath(path string) (status int, title, description, pageType string) {
	clean := strings.TrimSuffix(path, "/")
	if clean == "" {
		clean = "/"
	}

	defaultTitle := "DenLab — Denis, Go developer & self-hosted enthusiast"
	defaultDescription := "Personal portfolio and technical blog of Denis: Go tools, self-hosted infrastructure and notes about building software."

	switch {
	case clean == "/":
		return http.StatusOK, defaultTitle, defaultDescription, "website"
	case clean == "/projects":
		return http.StatusOK, "Projects — DenLab", "Things I've built, from weekend hacks to production.", "website"
	case clean == "/blog":
		return http.StatusOK, "Writing — DenLab", "Technical notes about Go, Vue, Markdown and self-hosting.", "website"
	case strings.HasPrefix(clean, "/blog/"):
		slug := strings.TrimPrefix(clean, "/blog/")
		if slug != "" && !strings.Contains(slug, "/") {
			if post, ok := s.store.Post(slug); ok {
				return http.StatusOK, post.Title + " — DenLab", post.Description, "article"
			}
		}
	}

	return http.StatusNotFound, "Page not found — DenLab", "The page you're looking for doesn't exist or has been moved.", "website"
}

func (s *SPA) injectMeta(template []byte, title, description, canonicalURL, pageType string) []byte {
	escapedTitle := escapeHTML(title)
	escapedDescription := escapeHTML(description)
	escapedURL := escapeHTML(canonicalURL)

	replacements := []string{
		"__META_TITLE__", escapedTitle,
		"__META_DESCRIPTION__", escapedDescription,
		"__META_URL__", escapedURL,
		"__META_TYPE__", escapeHTML(pageType),
	}
	html := bytes.Clone(template)
	for i := 0; i < len(replacements); i += 2 {
		html = bytes.ReplaceAll(html, []byte(replacements[i]), []byte(replacements[i+1]))
	}
	return html
}

func escapeHTML(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		`"`, "&quot;",
		"'", "&#39;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(s)
}
