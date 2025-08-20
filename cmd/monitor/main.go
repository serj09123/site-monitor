package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-service-monitor/internal/config"
	"go-service-monitor/internal/notify"
	"go-service-monitor/internal/ping"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	var notifier notify.Notifier
	if cfg.Telegram.BotToken != "" && cfg.Telegram.ChatID != "" {
		notifier = notify.NewTelegram(cfg.Telegram.BotToken, cfg.Telegram.ChatID)
		log.Printf("telegram notifier enabled")
	} else {
		log.Printf("telegram notifier disabled (missing token or chat_id)")
	}

	mon, err := ping.NewMonitor(*cfg, notifier)
	if err != nil {
		log.Fatalf("failed to create monitor: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		log.Printf("received signal: %s, shutting down...", sig)
		cancel()
	}()

	start := time.Now()
	if err := mon.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("monitor finished with error: %v", err)
	}
	log.Printf("monitor stopped. uptime: %s", time.Since(start).Round(time.Millisecond))
}
