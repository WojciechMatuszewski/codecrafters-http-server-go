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
	Host = "0.0.0.0"
	Port = "4221"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	srv, err := server.New(ctx, logger, Host, Port)
	if err != nil {
		panic(err)
	}

	srv.HandleFunc("GET", "/", func(request server.Request) (server.Response, error) {
		return server.OkResponse(nil), nil
	})
	srv.HandleFunc("GET", "/echo/:param", func(request server.Request) (server.Response, error) {
		param := request.PathParams.MustGet("param")
		return server.OkResponse([]byte(param)), nil
	})
	srv.HandleFunc("GET", "/user-agent", func(request server.Request) (server.Response, error) {
		header := request.Headers.MustGet("User-Agent")
		return server.OkResponse([]byte(header)), nil
	})

	go srv.Serve()

	<-ctx.Done()
}
