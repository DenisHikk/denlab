package htmltomd

import (
	"errors"
	"testing"
)

func TestValidateURL(t *testing.T) {
	valid := []string{
		"https://habr.com/ru/articles/123456/",
		"https://habr.com/ru/post/123456/",
		"https://habr.com/en/articles/123456",
		"https://www.habr.com/ru/companies/acme/articles/123456/",
		"https://habr.com/ru/companies/ruvds/articles/123456/",
		"  https://habr.com/ru/articles/123456/  ",
	}
	for _, raw := range valid {
		if err := ValidateURL(raw); err != nil {
			t.Errorf("ValidateURL(%q) unexpected error: %v", raw, err)
		}
	}

	invalid := []string{
		"",
		"http://habr.com/ru/articles/123456/",
		"https://example.com/ru/articles/123456/",
		"https://habr.com.evil.com/ru/articles/123456/",
		"https://habr.com:8443/ru/articles/123456/",
		"https://user:pass@habr.com/ru/articles/123456/",
		"https://habr.com/ru/users/123456/",
		"https://habr.com/ru/articles/abc/",
		"https://habr.com/ru/articles/123456/comments/",
		"http://127.0.0.1:8080/ru/articles/123456/",
	}
	for _, raw := range invalid {
		if err := ValidateURL(raw); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("ValidateURL(%q) error = %v, want ErrInvalidURL", raw, err)
		}
	}
}

func TestCacheExpiry(t *testing.T) {
	c := &resultCache{entries: make(map[string]cacheEntry)}
	c.set("https://habr.com/ru/articles/1/", &MD{Title: "T", Content: "C"})

	md, ok := c.get("https://habr.com/ru/articles/1/")
	if !ok || md.Title != "T" || md.Content != "C" {
		t.Fatalf("expected cache hit, got %+v, %v", md, ok)
	}

	// Mutating the returned copy must not affect the cached value.
	md.Title = "changed"
	again, _ := c.get("https://habr.com/ru/articles/1/")
	if again.Title != "T" {
		t.Fatalf("cached value was mutated: %q", again.Title)
	}
}
