package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
)

type API struct {
	store   *content.Store
	siteURL string
}

func NewAPI(store *content.Store, siteURL string) *API {
	return &API{store: store, siteURL: strings.TrimRight(siteURL, "/")}
}

func (a *API) HandleHealth(w http.ResponseWriter, r *http.Request) {
	ResponseJSON(w, http.StatusOK, Response{Status: "ok", Data: map[string]string{"message": "ok"}})
}

func (a *API) HandleProjects(w http.ResponseWriter, r *http.Request) {
	ResponseJSON(w, http.StatusOK, Response{Status: "OK", Data: a.store.Projects})
}

func (a *API) HandlePosts(w http.ResponseWriter, r *http.Request) {
	ResponseJSON(w, http.StatusOK, Response{Status: "OK", Data: a.store.Summaries()})
}

func (a *API) HandlePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	post, ok := a.store.Post(slug)
	if !ok {
		ErrorJSON(w, http.StatusNotFound, "Статья не найдена")
		return
	}
	ResponseJSON(w, http.StatusOK, Response{Status: "OK", Data: post})
}

func (a *API) HandleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", a.siteURL)
}

func (a *API) HandleSitemap(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	writeSitemapURL(&b, a.siteURL+"/", "")
	writeSitemapURL(&b, a.siteURL+"/projects", "")
	writeSitemapURL(&b, a.siteURL+"/blog", "")
	for _, post := range a.store.Posts {
		writeSitemapURL(&b, a.siteURL+"/blog/"+post.Slug, post.Date)
	}
	b.WriteString("</urlset>\n")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(b.String()))
}

func writeSitemapURL(b *strings.Builder, loc, lastmod string) {
	b.WriteString("  <url>\n")
	b.WriteString("    <loc>" + escapeHTML(loc) + "</loc>\n")
	if lastmod != "" {
		b.WriteString("    <lastmod>" + escapeHTML(lastmod) + "</lastmod>\n")
	}
	b.WriteString("  </url>\n")
}
