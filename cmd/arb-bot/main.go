package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sol-arb-bot/internal/bot"
	"sol-arb-bot/internal/config"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	cfg := config.Load()
	if cfg.KeypairPath == "" {
		log.Fatalf("KEYPAIR_PATH must be set")
	}

	arbBot, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize bot: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	log.Println("arb bot started")

	for {
		select {
		case <-ctx.Done():
			log.Println("shutdown signal received")
			return
		case <-ticker.C:
			if err := arbBot.Run(ctx); err != nil {
				log.Printf("bot run error: %v", err)
			}
		}
	}
}
