package server

import (
	"context"
	"io/fs"
	"net/http"
	"strconv"
	"time"

	"github.com/DenisHikk/habr-articlies-to-md/internal/handlers"
)

type Service struct {
	ctx      context.Context
	srv      *http.Server
	mux      *http.ServeMux
	staticFS fs.FS
}

func New(ctx context.Context, staticFS fs.FS, port int) *Service {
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
	}
}

func (s *Service) SetupRoutes() {
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /health", handlers.HandleCheckhealth)
	apiMux.HandleFunc("POST /converter", handlers.HandleConverter)

	s.mux.Handle("/api/", http.StripPrefix("/api", apiMux))
	s.mux.HandleFunc("/", handlers.StaticSPAHandler(s.staticFS))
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
