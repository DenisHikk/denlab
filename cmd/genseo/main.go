package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
)

func main() {
	outDir := flag.String("out", "frontend/public", "output directory for generated SEO files")
	flag.Parse()

	siteURL := strings.TrimRight(os.Getenv("SITE_URL"), "/")
	if siteURL == "" {
		siteURL = "https://denlab.dev"
	}

	store, err := content.Load(os.DirFS("data"), os.DirFS("content"))
	if err != nil {
		slog.Error("cannot load content", "err", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		slog.Error("cannot create output directory", "err", err)
		os.Exit(1)
	}

	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", siteURL)
	if err := os.WriteFile(filepath.Join(*outDir, "robots.txt"), []byte(robots), 0o644); err != nil {
		slog.Error("cannot write robots.txt", "err", err)
		os.Exit(1)
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	writeURL(&b, siteURL+"/", "")
	writeURL(&b, siteURL+"/projects", "")
	writeURL(&b, siteURL+"/blog", "")
	for _, post := range store.Posts {
		writeURL(&b, siteURL+"/blog/"+post.Slug, post.Date)
	}
	b.WriteString("</urlset>\n")

	if err := os.WriteFile(filepath.Join(*outDir, "sitemap.xml"), []byte(b.String()), 0o644); err != nil {
		slog.Error("cannot write sitemap.xml", "err", err)
		os.Exit(1)
	}
	slog.Info("SEO files generated", "out", *outDir, "site_url", siteURL, "posts", len(store.Posts))
}

func writeURL(b *strings.Builder, loc, lastmod string) {
	b.WriteString("  <url>\n")
	b.WriteString("    <loc>" + xmlEscape(loc) + "</loc>\n")
	if lastmod != "" {
		b.WriteString("    <lastmod>" + xmlEscape(lastmod) + "</lastmod>\n")
	}
	b.WriteString("  </url>\n")
}

func xmlEscape(s string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return replacer.Replace(s)
}
