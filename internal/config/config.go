package config

import (
	"flag"
)

type Config struct {
	Port int
	Debug bool
}

func GetConfig() *Config {
	var cfg Config
	flag.IntVar(&cfg.Port, "port", 8081, "port for server (default: 8081)")
	flag.BoolVar(&cfg.Debug, "debug", false, "show debug")
	flag.Parse()
	return &cfg
}
