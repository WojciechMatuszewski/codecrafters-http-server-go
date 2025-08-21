package server_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"testing"

	"github.com/codecrafters-io/http-server-starter-go/app/server"
	"github.com/stretchr/testify/assert"
)

func TestServer(t *testing.T) {
	t.Run("/ responds with 200 status code", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/", func(request server.Request) (server.Response, error) {
			return server.OkResponse(nil), nil
		})

		go srv.Serve()

		resp, err := http.Get(srv.URL())

		assert.NoError(t, err)
		assert.Equal(t, 200, resp.StatusCode)
	})

	t.Run("Random path responds with 404", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		go srv.Serve()

		u, err := url.JoinPath(srv.URL(), "/foo/bar")
		assert.NoError(t, err)

		resp, err := http.Get(u)

		assert.NoError(t, err)
		assert.Equal(t, 404, resp.StatusCode)
	})

	t.Run("returns value of the path param", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/echo/:param", func(request server.Request) (server.Response, error) {
			param := request.PathParams.MustGet("param")
			return server.OkResponse([]byte(param)), nil
		})

		go srv.Serve()

		u, err := url.JoinPath(srv.URL(), "/echo/bar")
		assert.NoError(t, err)

		resp, err := http.Get(u)

		assert.NoError(t, err)
		assert.Equal(t, 200, resp.StatusCode)
		assert.Equal(t, "3", resp.Header.Get("Content-Length"))
		assert.Equal(t, "text/plain", resp.Header.Get("Content-Type"))

		body, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "bar", string(body))
	})

	t.Run("returns value of a header", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/", func(request server.Request) (server.Response, error) {
			header := request.Headers.MustGet("User-Agent")
			return server.OkResponse([]byte(header)), nil
		})

		go srv.Serve()

		u, err := url.JoinPath(srv.URL(), "/")
		assert.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, u, nil)
		assert.NoError(t, err)
		req.Header.Set("User-Agent", "foobar/1.2.3")

		resp, err := http.DefaultClient.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, 200, resp.StatusCode)
		assert.Equal(t, "12", resp.Header.Get("Content-Length"))
		assert.Equal(t, "text/plain", resp.Header.Get("Content-Type"))

		body, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "foobar/1.2.3", string(body))
	})
}

func TestScanner(t *testing.T) {
	t.Run("Works", func(t *testing.T) {

	})
}
