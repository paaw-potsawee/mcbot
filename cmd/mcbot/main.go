package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"mcbot/internal/bot"
	"mcbot/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}

	b, err := bot.New(cfg)
	if err != nil {
		slog.Error("create bot", "err", err)
		os.Exit(1)
	}
	if err := b.Start(); err != nil {
		slog.Error("start bot", "err", err)
		os.Exit(1)
	}
	slog.Info("bot running, press Ctrl+C to stop")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("shutting down")
	b.Stop()
}
