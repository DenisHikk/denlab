package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
)

func newTestSPA(t *testing.T) *SPA {
	t.Helper()
	dataFS := fstest.MapFS{
		"projects.json": {Data: []byte(`{"projects":[]}`)},
	}
	contentFS := fstest.MapFS{
		"blog/hello.md": {Data: []byte("---\ntitle: Hello\ndescription: Hello desc\ndate: 2026-01-01\ntags: [Go]\n---\nBody")},
	}
	store, err := content.Load(dataFS, contentFS)
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	staticFS := fstest.MapFS{
		"index.html":        {Data: []byte("<title>__META_TITLE__</title><meta content=\"__META_DESCRIPTION__\"><link href=\"__META_URL__\"><meta property=\"og:type\" content=\"__META_TYPE__\">")},
		"assets/app-abc.js": {Data: []byte("console.log(1)")},
	}
	spa, err := NewSPA(staticFS, store, "https://example.test")
	if err != nil {
		t.Fatalf("new spa: %v", err)
	}
	return spa
}

func TestSPARoutesAndMeta(t *testing.T) {
	spa := newTestSPA(t)

	cases := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{"/", http.StatusOK, "<title>DenLab"},
		{"/projects", http.StatusOK, "Проекты — DenLab"},
		{"/blog", http.StatusOK, "Статьи — DenLab"},
		{"/blog/hello", http.StatusOK, "Hello — DenLab"},
		{"/blog/missing", http.StatusNotFound, "Страница не найдена"},
		{"/does-not-exist", http.StatusNotFound, "Страница не найдена"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		spa.ServeHTTP(rec, req)
		if rec.Code != tc.wantStatus {
			t.Errorf("%s: status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
		}
		if !strings.Contains(rec.Body.String(), tc.wantBody) {
			t.Errorf("%s: body does not contain %q: %s", tc.path, tc.wantBody, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("%s: cache-control = %q", tc.path, got)
		}
	}
}

func TestSPAStaticAssets(t *testing.T) {
	spa := newTestSPA(t)
	req := httptest.NewRequest(http.MethodGet, "/assets/app-abc.js", nil)
	rec := httptest.NewRecorder()
	spa.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected immutable cache-control, got %q", rec.Header().Get("Cache-Control"))
	}
}

func TestSPAMissingAssetReturns404(t *testing.T) {
	spa := newTestSPA(t)
	req := httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil)
	rec := httptest.NewRecorder()
	spa.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
