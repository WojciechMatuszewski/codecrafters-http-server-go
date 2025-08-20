package server_test

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/codecrafters-io/http-server-starter-go/app/server"
	"github.com/stretchr/testify/assert"
)

func TestServer(t *testing.T) {
	t.Run("/ responds with 200 status code", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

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

	t.Run("echo path", func(t *testing.T) {
		srv, err := server.New(t.Context(), slog.Default(), "127.0.0.1", "0")
		assert.NoError(t, err)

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
}

func TestScanner(t *testing.T) {
	t.Run("Works", func(t *testing.T) {
		// pattern, err := regexp.Compile(`^/\w/(?P<str>\w+)$`)
		pattern, err := regexp.Compile(`^/\w+/(?P<str>\w+)/?$`)
		fmt.Println(err, pattern)

		matches := pattern.FindStringSubmatch("/foo")

		idx := pattern.SubexpIndex("str")
		fmt.Println(matches[idx])

		// match := pattern.MatchString("/foo/bar")

		// input := "GET /index.html HTTP/1.1\r\nHost: localhost:4221\r\nUser-Agent: curl/7.64.1\r\nAccept: */*\r\n\r\n"
		// buffer := bytes.NewBuffer([]byte(input))

		// reader := bufio.NewReader(buffer)

		// rawRequestLine, _, err := reader.ReadLine()
		// assert.NoError(t, err)

		// requestLine := string(rawRequestLine)
		// fmt.Println(output)

		// fmt.Println(string(requestLine))

		// headers, _, err := reader.ReadLine()
		// assert.NoError(t, err)

		// body, _, err := reader.ReadLine()
		// assert.NoError(t, err)

		// fmt.Println(string(requestLine), string(headers), "body", string(body))
	})
}
