package content

import (
	"testing"
	"testing/fstest"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dataFS := fstest.MapFS{
		"projects.json": {Data: []byte(`{
			"projects": [
				{"name":"p1","description":"d1","url":"https://github.com/a/p1","source":"github","language":"Go","tags":["Go","Vue"],"stars":10,"status":"active","featured":true,"updated_at":"2026-01-01","cover":["#111111","#222222"]},
				{"name":"p2","description":"d2","url":"https://forgejo.example/a/p2","source":"forgejo","language":"Go","stars":0,"status":"wip","featured":false,"updated_at":"2025-01-01"}
			]
		}`)},
	}
	contentFS := fstest.MapFS{
		"blog/first.md": {Data: []byte(`---
title: "First post"
description: "First description"
date: 2026-01-02
tags: [Go, Vue]
---
Hello world content.
`)},
		"blog/second.md": {Data: []byte(`---
title: Second post
description: Second description
date: 2026-12-26
tags:
  - Go
  - Backend
---
` + "Some longer body with several words here.")},
	}
	store, err := Load(dataFS, contentFS)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return store
}

func TestLoadAndSortPosts(t *testing.T) {
	store := testStore(t)
	if len(store.Posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(store.Posts))
	}
	if store.Posts[0].Slug != "second" {
		t.Fatalf("expected newest first, got %q", store.Posts[0].Slug)
	}
	if store.Posts[0].Title != "Second post" {
		t.Fatalf("unexpected title %q", store.Posts[0].Title)
	}
	if len(store.Posts[0].Tags) != 2 || store.Posts[0].Tags[1] != "Backend" {
		t.Fatalf("unexpected tags %#v", store.Posts[0].Tags)
	}
	if store.Posts[1].Date != "2026-01-02" {
		t.Fatalf("unexpected date %q", store.Posts[1].Date)
	}
	if store.Posts[1].ReadingTime < 1 {
		t.Fatalf("reading time must be >= 1")
	}
}

func TestPostLookup(t *testing.T) {
	store := testStore(t)
	p, ok := store.Post("first")
	if !ok || p.Content != "Hello world content." {
		t.Fatalf("unexpected post: %+v, ok=%v", p, ok)
	}
	if _, ok := store.Post("missing"); ok {
		t.Fatal("expected missing post lookup to fail")
	}
}

func TestProjectsDefaultsAndFeatured(t *testing.T) {
	store := testStore(t)
	if store.Projects[1].Tags == nil || len(store.Projects[1].Tags) != 0 {
		t.Fatalf("tags should default to empty slice: %#v", store.Projects[1].Tags)
	}
	if len(store.Projects[1].Cover) != 2 {
		t.Fatalf("cover should have default colors: %#v", store.Projects[1].Cover)
	}
	featured := store.FeaturedProjects(3)
	if len(featured) != 2 {
		t.Fatalf("expected 2 featured projects, got %d", len(featured))
	}
	if featured[0].Name != "p1" {
		t.Fatalf("featured project should come first, got %q", featured[0].Name)
	}
	latest := store.LatestPosts(1)
	if len(latest) != 1 || latest[0].Slug != "second" {
		t.Fatalf("unexpected latest posts %#v", latest)
	}
}
