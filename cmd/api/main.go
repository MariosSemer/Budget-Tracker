package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config{
		addr: ":8080",
		db:   dbConfig{},
		Web:  webConfig{ShutdownTimeout: 10 * time.Second},
	}

	api := application{config: cfg}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := api.run(ctx, api.mount()); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
