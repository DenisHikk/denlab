# DenLab

Personal portfolio and technical blog packed into a single Go binary. The Go backend serves an embedded Vue 3 SPA, JSON API, Markdown articles, project data, RSS, `robots.txt` and `sitemap.xml`. No database and no runtime calls to external APIs.

## Features

- **Home** — hero, three featured projects, three latest posts.
- **Projects** — filter by source (All / GitHub / Forgejo), search, responsive card grid.
- **Writing** — tag filters, pagination, article reading view with Markdown rendering, syntax highlighting, code block copy button, line numbers and a sticky table of contents.
- **Custom 404** — rendered by Vue and served with HTTP 404 status for unknown routes and missing posts.
- **Themes** — light and dark palettes driven by design tokens (`frontend/src/config/theme-overrides.ts`).
- **SEO** — per-route title/description/Open Graph injection on the server, canonical URLs, `robots.txt`, `sitemap.xml`, RSS feed.
- **Hardening** — rate limiting (60 requests/minute per IP, `golang.org/x/time/rate`), CSP and security headers, cache headers, JSON logs only for 5xx and slow requests.

## Requirements

- Go 1.26+
- [Bun](https://bun.sh)

## Build & run

```bash
make all     # fetch project data, generate SEO files, build frontend, build ./denlab
./denlab -port 8081
```

`make all` steps:
1. `go run ./cmd/fetchprojects` — fetches repository metadata from GitHub/Forgejo into `data/projects.json`. If a source is unavailable, existing data is preserved. Use `OFFLINE=1 make all` to skip network completely.
2. `go run ./cmd/genseo` — generates `frontend/public/robots.txt` and `frontend/public/sitemap.xml`.
3. `bun install && bun run build` in `frontend/`.
4. `go build -ldflags="-s -w" -o denlab .` (embeds `frontend/dist`, `data/`, `content/`).

Development:

```bash
make dev-backend    # go run . on :8081
make dev-frontend   # Vite dev server, proxies /api and /rss.xml to :8081
make test           # go test ./internal/... ./cmd/...
```

### Build-time environment variables

| Variable | Default | Purpose |
|---|---|---|
| `SITE_URL` | `https://denlab.dev` | Public URL used for canonical links, sitemap, RSS. Runtime flag `-site-url` overrides it for server responses. |
| `GITHUB_USER` | `DenisHikk` | GitHub user whose public repositories are fetched. |
| `GITHUB_TOKEN` | — | Optional token to raise GitHub API rate limits. |
| `FORGEJO_URL` | — | Forgejo base URL, e.g. `https://git.example.com`. If unset, Forgejo fetch is skipped and existing entries are kept. |
| `FORGEJO_USER` | `denis` | Forgejo user whose repositories are fetched. |
| `FORGEJO_TOKEN` | — | Optional token for private repositories. |
| `OFFLINE` | — | Set to `1` to skip network fetching. |

## Routes

| Route | Description |
|---|---|
| `GET /`, `/projects`, `/blog`, `/blog/:slug` | SPA pages (server injects meta tags; unknown paths return 404) |
| `GET /api/health` | Health check |
| `GET /api/projects` | Projects from `data/projects.json` |
| `GET /api/posts` | Post summaries |
| `GET /api/posts/{slug}` | Full post |
| `GET /rss.xml` | RSS feed |
| `GET /robots.txt`, `/sitemap.xml` | SEO files |

## Content

Articles live in `content/blog/*.md` with frontmatter:

```markdown
---
title: "Post title"
description: "Short description"
date: 2026-12-26
tags: [Go, Vue]
---
Markdown body...
```

Projects live in `data/projects.json`; fields `status`, `featured`, `cover` and `tags` are preserved by the fetch script as curated metadata.

## Deployment

Run the binary under systemd and terminate TLS with Caddy or Nginx on `localhost:8081`. The app trusts `X-Forwarded-For` / `X-Real-IP` only when the request arrives from a loopback or private proxy address, so per-IP rate limiting works behind a reverse proxy. Example Caddyfile:

```
denlab.dev {
    reverse_proxy 127.0.0.1:8081
}
```
