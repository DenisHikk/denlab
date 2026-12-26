package config

import (
	"flag"
	"os"
)

type Config struct {
	Port    int
	Debug   bool
	SiteURL string
}

func GetConfig() *Config {
	var cfg Config
	siteURL := os.Getenv("SITE_URL")
	if siteURL == "" {
		siteURL = "https://denlab.dev"
	}
	flag.IntVar(&cfg.Port, "port", 8081, "port for server (default: 8081)")
	flag.BoolVar(&cfg.Debug, "debug", false, "show debug")
	flag.StringVar(&cfg.SiteURL, "site-url", siteURL, "public site URL for canonical links, sitemap and RSS")
	flag.Parse()
	return &cfg
}
