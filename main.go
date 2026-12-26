package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"

	"github.com/DenisHikk/habr-articlies-to-md/internal/config"
	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
	"github.com/DenisHikk/habr-articlies-to-md/internal/server"
)

//go:embed all:frontend/dist all:data all:content
var embeddedFiles embed.FS

func main() {
	cfg := config.GetConfig()

	logLvl := slog.LevelInfo
	if cfg.Debug {
		logLvl = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLvl}))
	slog.SetDefault(logger)

	slog.Info("Starting app...")

	staticFS, err := fs.Sub(embeddedFiles, "frontend/dist")
	if err != nil {
		slog.Error("Cannot find frontend/dist, please use make all", "err", err)
		os.Exit(1)
	}
	dataFS, err := fs.Sub(embeddedFiles, "data")
	if err != nil {
		slog.Error("Cannot find data directory", "err", err)
		os.Exit(1)
	}
	contentFS, err := fs.Sub(embeddedFiles, "content")
	if err != nil {
		slog.Error("Cannot find content directory", "err", err)
		os.Exit(1)
	}

	store, err := content.Load(dataFS, contentFS)
	if err != nil {
		slog.Error("Cannot load content", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	srv := server.New(ctx, staticFS, store, cfg.SiteURL, cfg.Port)
	srv.SetupRoutes()
	slog.Info("Server starting", slog.String("host", "0.0.0.0"), slog.Int("port", cfg.Port))
	if err := srv.Start(); err != nil {
		slog.Error("error when close server", "err", err)
		os.Exit(1)
	}
}
