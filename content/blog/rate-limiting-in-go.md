---
title: "Rate limiting в Go без базы данных"
description: "Простой middleware на golang.org/x/time/rate для публичного API"
date: 2026-10-05
tags: [Go, Backend, Performance]
---

Публичный HTTP-сервер без ограничений — это приглашение для парсеров и случайных циклов в клиентском коде. Полноценный API gateway ради одного сайта поднимать не хочется, поэтому ограничим запросы прямо в Go-сервере.

## Token bucket из стандартной экосистемы

Пакет `golang.org/x/time/rate` реализует token bucket. Для каждого IP создаём отдельный limiter: 60 запросов в минуту, burst 60.

```go
type clientLimiter struct {
    limiter  *rate.Limiter
    lastSeen time.Time
}

func (l *ipRateLimiter) allow(ip string, now time.Time) bool {
    l.mu.Lock()
    defer l.mu.Unlock()

    client, ok := l.clients[ip]
    if !ok {
        client = &clientLimiter{
            limiter: rate.NewLimiter(rate.Limit(1), 60),
        }
        l.clients[ip] = client
    }
    client.lastSeen = now
    return client.limiter.AllowN(now, 1)
}
```

Лимитер не требует внешнего хранилища. Важно только чистить старые записи, иначе map будет расти бесконечно при сканировании портов.

## Middleware

Middleware получает `http.Handler` и возвращает новый. Если лимит исчерпан — отвечаем `429 Too Many Requests` и добавляем `Retry-After`.

```go
func RateLimit(limit rate.Limit, burst int) func(http.Handler) http.Handler {
    limiter := newIPRateLimiter(limit, burst)
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.allow(clientIP(r), time.Now()) {
                w.Header().Set("Retry-After", "60")
                http.Error(w, "Too many requests", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### Определение IP

За reverse proxy `r.RemoteAddr` — это адрес прокси. Если Caddy или Nginx передают `X-Forwarded-For`, нужно доверять этому заголовку только от известного прокси. Иначе клиент сможет подменить IP и обойти лимит.

## Логирование без шума

Логировать каждый запрос к статике — плохая идея: диск забьётся быстрее, чем появится польза. Достаточно писать JSON-логи только для ответов 5xx и медленных запросов.

```go
if status >= 500 || duration >= 500*time.Millisecond {
    slog.Warn("request",
        "method", r.Method,
        "path", r.URL.Path,
        "status", status,
        "duration_ms", duration.Milliseconds(),
    )
}
```

## Ограничения подхода

In-memory лимитер живёт в пределах одного процесса. Если запустить несколько реплик за балансировщиком, итоговый лимит умножится на их количество. Для личного сайта с одним бинарником это приемлемо; для кластера понадобится Redis или лимитирование на уровне reverse proxy.

## Итог

Тридцать строк кода закрывают базовую защиту от перегрузки и не добавляют инфраструктурных зависимостей. Это ровно тот уровень сложности, который уместен для статического сайта с небольшим API.
