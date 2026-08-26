package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := LoadConfig()
	app, err := BuildApplication(cfg)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go app.RunBackground(ctx)
	if err := app.Serve(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
