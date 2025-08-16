package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/codecrafters-io/http-server-starter-go/app/server"
)

const (
	ADDRESS = "0.0.0.0"
	PORT    = 4221
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	srv := server.New(logger, ADDRESS, PORT)
	go func() {
		err := srv.Start(ctx)
		if err != nil {
			panic(err)
		}
	}()

	<-ctx.Done()
}
