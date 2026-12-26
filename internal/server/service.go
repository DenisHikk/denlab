package server

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
	"github.com/DenisHikk/habr-articlies-to-md/internal/handlers"
	"golang.org/x/time/rate"
)

type Service struct {
	ctx      context.Context
	srv      *http.Server
	mux      *http.ServeMux
	staticFS fs.FS
	store    *content.Store
	siteURL  string
}

func New(ctx context.Context, staticFS fs.FS, store *content.Store, siteURL string, port int) *Service {
	mux := http.NewServeMux()
	addr := ":" + strconv.Itoa(port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &Service{
		ctx:      ctx,
		srv:      srv,
		mux:      mux,
		staticFS: staticFS,
		store:    store,
		siteURL:  siteURL,
	}
}

func (s *Service) SetupRoutes() {
	api := handlers.NewAPI(s.store, s.siteURL)
	spa, err := handlers.NewSPA(s.staticFS, s.store, s.siteURL)
	if err != nil {
		slog.Error("cannot load embedded index.html", "err", err)
	}

	s.mux.HandleFunc("GET /api/health", api.HandleHealth)
	s.mux.HandleFunc("GET /api/projects", api.HandleProjects)
	s.mux.HandleFunc("GET /api/posts", api.HandlePosts)
	s.mux.HandleFunc("GET /api/posts/{slug}", api.HandlePost)
	s.mux.HandleFunc("GET /rss.xml", api.HandleRSS)
	s.mux.HandleFunc("GET /robots.txt", api.HandleRobots)
	s.mux.HandleFunc("GET /sitemap.xml", api.HandleSitemap)

	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		handlers.ErrorJSON(w, http.StatusNotFound, "not found")
	})

	if spa != nil {
		s.mux.Handle("/", spa)
	} else {
		s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		})
	}

	// 60 requests per minute per client IP.
	var handler http.Handler = s.mux
	handler = handlers.RateLimit(rate.Limit(1), 60)(handler)
	handler = handlers.RequestLogger(handler)
	handler = handlers.SecurityHeaders(handler)
	s.srv.Handler = handler
}

func (s *Service) Start() error {
	go func() {
		<-s.ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.srv.Shutdown(shutdownCtx)
	}()
	return s.srv.ListenAndServe()
}
