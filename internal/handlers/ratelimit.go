package handlers

import (
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	rateLimitRequests = 20
	rateLimitWindow   = time.Minute
	maxTrackedClients = 1000
)

type clientWindow struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*clientWindow
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{clients: make(map[string]*clientWindow)}
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.clients) >= maxTrackedClients {
		for k, w := range l.clients {
			if now.After(w.reset) {
				delete(l.clients, k)
			}
		}
	}

	window, ok := l.clients[key]
	if !ok || now.After(window.reset) {
		l.clients[key] = &clientWindow{count: 1, reset: now.Add(rateLimitWindow)}
		return true
	}
	if window.count >= rateLimitRequests {
		return false
	}
	window.count++
	return true
}

var converterRateLimiter = newRateLimiter()

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
