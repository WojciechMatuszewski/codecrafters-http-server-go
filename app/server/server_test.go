package server_test

import (
	"errors"
	"fmt"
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

		srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
			w.Write(nil)
			return nil
		})

		go srv.Serve()

		req, err := http.NewRequest(http.MethodGet, srv.URL(), nil)
		assert.NoError(t, err)

		client := compressionDisabledClient()
		resp, err := client.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Random path responds with 404", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		go srv.Serve()

		path, err := url.JoinPath(srv.URL(), "/foo/bar")
		assert.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, path, nil)
		assert.NoError(t, err)

		client := compressionDisabledClient()
		resp, err := client.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("returns value of the path param", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/echo/:param", func(w http.ResponseWriter, r *http.Request) error {
			fmt.Fprint(w, r.PathValue("param"))
			return nil
		})

		go srv.Serve()

		u, err := url.JoinPath(srv.URL(), "/echo/bar")
		assert.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, u, nil)
		assert.NoError(t, err)

		client := compressionDisabledClient()
		resp, err := client.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "3", resp.Header.Get("Content-Length"))
		assert.Equal(t, "text/plain", resp.Header.Get("Content-Type"))

		body, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "bar", string(body))
	})

	t.Run("returns value of a header", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
			fmt.Fprint(w, r.Header.Get("User-Agent"))
			return nil
		})

		go srv.Serve()

		u, err := url.JoinPath(srv.URL(), "/")
		assert.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, u, nil)
		assert.NoError(t, err)
		req.Header.Set("User-Agent", "foobar/1.2.3")

		client := compressionDisabledClient()
		resp, err := client.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "12", resp.Header.Get("Content-Length"))
		assert.Equal(t, "text/plain", resp.Header.Get("Content-Type"))

		body, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "foobar/1.2.3", string(body))
	})

	t.Run("can set custom content type", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("{\"foo\": \"bar\"}"))

			return nil
		})

		go srv.Serve()

		req, err := http.NewRequest(http.MethodGet, srv.URL(), nil)
		assert.NoError(t, err)

		client := compressionDisabledClient()
		resp, err := client.Do(req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
	})

	t.Run("encodes the response", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

		rawExpected := []byte("{\"foo\": \"bar\"}")

		srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
			w.Header().Set("Content-Type", "application/json")
			w.Write(rawExpected)

			return nil
		})

		go srv.Serve()

		resp, err := http.Get(srv.URL())
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
		assert.Equal(t, true, resp.Uncompressed)

		rawGot, err := io.ReadAll(resp.Body)
		assert.NoError(t, err)

		assert.Equal(t, string(rawExpected), string(rawGot))
	})

	t.Run("handles panic inside handlers", func(t *testing.T) {
		t.Run("when headers were not sent", func(t *testing.T) {
			srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
			assert.NoError(t, err)

			srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
				panic(errors.New("boom"))
			})

			go srv.Serve()

			req, err := http.NewRequest(http.MethodGet, srv.URL(), nil)
			assert.NoError(t, err)

			client := compressionDisabledClient()
			resp, err := client.Do(req)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		})

		t.Run("when headers were already sent", func(t *testing.T) {
			srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
			assert.NoError(t, err)

			srv.HandleFunc("GET", "/", func(w http.ResponseWriter, r *http.Request) error {
				w.Write([]byte("Hi there!"))
				panic(errors.New("boom"))
			})

			go srv.Serve()

			req, err := http.NewRequest(http.MethodGet, srv.URL(), nil)
			assert.NoError(t, err)

			client := compressionDisabledClient()
			resp, err := client.Do(req)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})

	})
}

func compressionDisabledClient() *http.Client {
	transport := &http.Transport{DisableCompression: true}
	client := &http.Client{Transport: transport}
	return client
}
