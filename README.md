# DenLab

Личное портфолио и технический блог, упакованные в один Go-бинарник. Go-бэкенд отдаёт встроенное Vue 3 SPA, JSON API, Markdown-статьи, данные проектов, `robots.txt` и `sitemap.xml`. Без базы данных и без обращений к внешним API в рантайме.

## Возможности

- **Главная** — приветствие, три избранных проекта, три последние статьи.
- **Проекты** — поиск и адаптивная сетка карточек. Данные берутся только из публичных репозиториев GitHub.
- **Статьи** — фильтр по тегам, пагинация, чтение статей с рендерингом Markdown, подсветкой синтаксиса, копированием блоков кода, номерами строк и липким содержанием.
- **Страница 404** — отрисовывается Vue и отдаётся с HTTP-статусом 404 для неизвестных маршрутов и статей.
- **Темы** — светлая и тёмная палитры на основе токенов (`frontend/src/config/theme-overrides.ts`).
- **SEO** — серверная подстановка title/description/Open Graph для каждого маршрута, canonical-ссылки, `robots.txt`, `sitemap.xml`.
- **Защита** — rate limit 60 запросов в минуту на IP (`golang.org/x/time/rate`), CSP и security-заголовки, cache-заголовки, JSON-логи только для 5xx и медленных запросов.

## Требования

- Go 1.26+
- [Bun](https://bun.sh)

## Сборка и запуск

```bash
make all     # получить данные проектов, сгенерировать SEO-файлы, собрать фронтенд и ./denlab
./denlab -port 8081
```

Шаги `make all`:
1. `go run ./cmd/fetchprojects` — получает метаданные публичных репозиториев GitHub в `data/projects.json`. Если GitHub недоступен, существующие данные сохраняются. Для сборки без сети используйте `OFFLINE=1 make all`.
2. `go run ./cmd/genseo` — генерирует `frontend/public/robots.txt` и `frontend/public/sitemap.xml`.
3. `bun install && bun run build` в `frontend/`.
4. `go build -ldflags="-s -w" -o denlab .` (встраивает `frontend/dist`, `data/` и `content/`).

Разработка:

```bash
make dev-backend    # go run . на :8081
make dev-frontend   # Vite dev server, проксирует /api на :8081
make test           # go test ./internal/... ./cmd/...
```

### Переменные окружения сборки

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `SITE_URL` | `https://denlab.dev` | Публичный URL для canonical-ссылок и sitemap. Флаг `-site-url` переопределяет его для ответов сервера. |
| `GITHUB_USER` | `DenisHikk` | Пользователь GitHub, чьи публичные репозитории загружаются. |
| `GITHUB_TOKEN` | — | Необязательный токен для повышения лимита GitHub API. |
| `OFFLINE` | — | Установите `1`, чтобы пропустить сетевую загрузку. |

## Маршруты

| Маршрут | Описание |
|---|---|
| `GET /`, `/projects`, `/blog`, `/blog/:slug` | Страницы SPA (сервер подставляет мета-теги; неизвестные пути возвращают 404) |
| `GET /api/health` | Проверка состояния |
| `GET /api/projects` | Проекты из `data/projects.json` |
| `GET /api/posts` | Список статей |
| `GET /api/posts/{slug}` | Полная статья |
| `GET /robots.txt`, `/sitemap.xml` | SEO-файлы |

## Контент

Статьи лежат в `content/blog/*.md` с frontmatter:

```markdown
---
title: "Заголовок статьи"
description: "Короткое описание"
date: 2026-12-26
tags: [Go, Vue]
---
Тело статьи в Markdown...
```

Проекты лежат в `data/projects.json`. Поля `description`, `status`, `featured`, `cover` и `tags` для существующих репозиториев сохраняются как курируемые при обновлении данных; список проектов всегда формируется только из реальных репозиториев GitHub.

## Деплой

Запускайте бинарник через systemd и завершайте TLS на Caddy или Nginx на `localhost:8081`. Приложение доверяет `X-Forwarded-For` / `X-Real-IP` только от loopback/private прокси, поэтому rate limit по IP корректно работает за reverse proxy. Пример Caddyfile:

```
denlab.dev {
    reverse_proxy 127.0.0.1:8081
}
```
