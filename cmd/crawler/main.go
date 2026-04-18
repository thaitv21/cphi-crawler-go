package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"cphi-crawler/internal/config"
	"cphi-crawler/internal/crawler"
	"cphi-crawler/internal/database"
	"cphi-crawler/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	l := logger.New(cfg.LogLevel)
	l.Info("starting cphi-crawler")

	db, err := database.New(cfg.DB)
	if err != nil {
		l.Errorf("failed to connect database: %v", err)
		os.Exit(1)
	}
	l.Info("database connected")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	c := crawler.New(cfg, l, db)
	if err := c.Run(ctx); err != nil {
		l.Errorf("crawler exited with error: %v", err)
		os.Exit(1)
	}

	l.Info("crawler stopped")
}
