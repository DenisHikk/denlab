package handlers

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	l := newRateLimiter()
	now := time.Now()

	for i := 0; i < rateLimitRequests; i++ {
		if !l.allow("1.2.3.4", now) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.allow("1.2.3.4", now) {
		t.Fatal("request over limit should be rejected")
	}
	if !l.allow("5.6.7.8", now) {
		t.Fatal("other client should be allowed")
	}
	if !l.allow("1.2.3.4", now.Add(rateLimitWindow+time.Second)) {
		t.Fatal("request after window reset should be allowed")
	}
}
