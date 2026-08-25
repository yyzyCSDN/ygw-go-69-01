package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	logger := log.New(os.Stderr, "[yardcrane] ", log.LstdFlags)
	cfg, err := LoadConfig(os.Args[1:])
	if err != nil {
		logger.Fatalf("load config: %v", err)
	}
	server, err := NewServer(cfg)
	if err != nil {
		logger.Fatalf("initialize server: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx); err != nil {
		logger.Printf("server stopped: %v", err)
	}
	logger.Printf("yardcrane stopped")
}
