# Habr Articles to Markdown Converter

A web application that converts Habr.com articles to Markdown format.

## Features

- Backend written in Go using standard library.
- Frontend built with Vue 3, Vite, TypeScript, and Naive UI.
- Frontend assets embedded into a single binary.
- Copy Markdown to clipboard or download as .md file.

## Requirements

- Go 1.21 or higher.
- Bun (for building frontend) – https://bun.sh

## Dependencies

### Backend (Go)

- [html-to-markdown](https://github.com/JohannesKaufmann/html-to-markdown) – Converts HTML to Markdown.
- [goquery](https://github.com/PuerkitoBio/goquery) – HTML parsing and querying.
- [cascadia](https://github.com/andybalholm/cascadia) – CSS selector support.
- [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) – Supplementary networking packages.

All Go dependencies are managed via `go.mod`.

### Frontend

Dependencies are managed with Bun. Key packages include:
- Vue 3
- Vite
- TypeScript
- Naive UI
- Vue Router
- Pinia (if used)

Run `bun install` inside the `frontend` directory to install all frontend dependencies.

## Build

Clone the repository and run:

```
make all
```

This command installs frontend dependencies, builds the frontend, and compiles the Go binary with embedded static files.

## Run

Start the server:

```
./habr-to-md-service
```

The server listens on port 8081 by default. Open http://localhost:8081 in your browser.

## Usage

1. Enter a Habr article URL (e.g., `https://habr.com/ru/articles/123456/`).
2. Click the Convert button.
3. The converted Markdown will appear in a card.
4. Copy to clipboard or download as a `.md` file.

## API Endpoints

| Method | Path       | Description                                      |
|--------|------------|--------------------------------------------------|
| GET    | /health    | Health check                                     |
| POST   | /converter | Accepts JSON `{"url":"..."}` and returns `{"status":"OK","data":{"title":"...","content":"..."}}` |

Example request:

```
curl -X POST http://localhost:8081/converter \
  -H "Content-Type: application/json" \
  -d '{"url":"https://habr.com/ru/articles/123456/"}'
```

## License

[MIT](./LICENSE)
