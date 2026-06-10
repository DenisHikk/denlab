package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"

	"github.com/DenisHikk/habr-articlies-to-md/internal/config"
	"github.com/DenisHikk/habr-articlies-to-md/internal/server"
)

//go:embed all:frontend/dist
var staticFiles embed.FS

func main() {

	cfg := config.GetConfig()

	logLvl := slog.LevelInfo
	if cfg.Debug {
		logLvl = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{
		Level: logLvl,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	slog.Info("Starting app...")
	
	staticFS, err := fs.Sub(staticFiles, "frontend/dist")
	if err != nil {
		slog.Error("Cannot find frontend/dist, please use make all")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	srv := server.New(ctx, staticFS, cfg.Port)
	srv.SetupRoutes()
	slog.Info("Server starting", slog.String("host", "0.0.0.0"), slog.Int("port", cfg.Port))
	if err := srv.Start(); err != nil {
		slog.Error("error when close server", "err", err)
		os.Exit(1)
	}
}
