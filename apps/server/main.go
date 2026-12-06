package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"skillhub/apps/server/internal/cmd"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := cmd.New(ctx, cmd.Environment())
	if err != nil {
		slog.Error("initialize server", "error", err)
		os.Exit(1)
	}
	if err = s.HTTP.Start(); err != nil {
		slog.Error("start server", "error", err)
		os.Exit(1)
	}
	<-ctx.Done()
	if err = s.Close(context.Background()); err != nil {
		slog.Error("shutdown server", "error", err)
	}
}
