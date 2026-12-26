package handlers

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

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
		ErrorJSON(w, http.StatusNotFound, "post not found")
		return
	}
	ResponseJSON(w, http.StatusOK, Response{Status: "OK", Data: post})
}

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (a *API) HandleRSS(w http.ResponseWriter, r *http.Request) {
	items := make([]rssItem, 0, len(a.store.Posts))
	for _, p := range a.store.Posts {
		link := fmt.Sprintf("%s/blog/%s", a.siteURL, p.Slug)
		pubDate := p.Date
		if t, err := time.Parse("2006-01-02", p.Date); err == nil {
			pubDate = t.UTC().Format(time.RFC1123Z)
		}
		items = append(items, rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        link,
			Description: p.Description,
			PubDate:     pubDate,
		})
	}
	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "DenLab — Writing",
			Link:        a.siteURL + "/blog",
			Description: "Technical notes about Go, self-hosting and building tools.",
			Language:    "en",
			Items:       items,
		},
	}
	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		slog.Error("failed to build rss", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=600")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(body)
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
