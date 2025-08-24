package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"

	"github.com/codecrafters-io/http-server-starter-go/app/server"
)

const (
	Host = "0.0.0.0"
	Port = "4221"
)

var dirFlag = flag.String("directory", "/tmp/", "directory for files")

func main() {
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go run(ctx, *dirFlag)

	<-ctx.Done()
}

func run(ctx context.Context, dir string) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	srv, err := server.New(ctx, logger, Host, Port)
	if err != nil {
		panic(err)
	}

	srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) {
		w.Write(nil)
	})

	srv.HandleFunc("GET", "/echo/:param", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.PathValue("param"))
	})

	srv.HandleFunc("GET", "/user-agent", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Header.Get("User-Agent"))
	})

	srv.HandleFunc("GET", "/files/:filename", func(w http.ResponseWriter, r *http.Request) {
		fPath := path.Join(dir, r.PathValue("filename"))
		_, err := os.Stat(fPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		f, err := os.Open(fPath)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		defer f.Close()

		w.Header().Set("Content-Type", "application/octet-stream")

		io.Copy(w, f)
	})

	srv.HandleFunc("POST", "/files/:filename", func(w http.ResponseWriter, r *http.Request) {
		fPath := path.Join(dir, r.PathValue("filename"))

		f, err := os.Create(fPath)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		_, err = io.Copy(f, r.Body)
		if err != nil {
			panic(err)
		}

		w.WriteHeader(http.StatusCreated)
		w.Write(nil)
	})

	srv.Serve()
}
