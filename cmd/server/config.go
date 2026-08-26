package main

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Addr         string
	DataDir      string
	SafeDistance int
	CraneCount   int
}

func LoadConfig(args []string) (*Config, error) {
	flags := flag.NewFlagSet("yardcrane", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:8091", "listen address")
	dir := flags.String("dir", "./data", "data directory")
	safe := flags.Int("safe", 10, "safe interlock distance in meters")
	cranes := flags.Int("cranes", 4, "number of cranes to seed")
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	if value := os.Getenv("YARDCRANE_ADDR"); value != "" {
		*addr = value
	}
	if value := os.Getenv("YARDCRANE_DIR"); value != "" {
		*dir = value
	}
	cfg := &Config{
		Addr:         *addr,
		DataDir:      *dir,
		SafeDistance: *safe,
		CraneCount:   *cranes,
	}
	if cfg.Addr == "" {
		return nil, fmt.Errorf("addr must not be empty")
	}
	if cfg.SafeDistance < 1 {
		return nil, fmt.Errorf("safe distance must be positive")
	}
	if cfg.CraneCount < 1 {
		return nil, fmt.Errorf("crane count must be positive")
	}
	return cfg, nil
}
