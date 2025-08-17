package server_test

import (
	"bufio"
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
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
}

func TestScanner(t *testing.T) {
	t.Run("Works", func(t *testing.T) {
		input := "GET /index.html HTTP/1.1\r\nHost: localhost:4221\r\nUser-Agent: curl/7.64.1\r\nAccept: */*\r\n\r\n"
		buffer := bytes.NewBuffer([]byte(input))

		reader := bufio.NewReader(buffer)

		rawRequestLine, _, err := reader.ReadLine()
		assert.NoError(t, err)

		requestLine := string(rawRequestLine)
		output := strings.Split(requestLine, " ")
		method := output[0]
		path := output[1]
		version := output[2]
		fmt.Println(method, path, version)

		// fmt.Println(string(requestLine))

		// headers, _, err := reader.ReadLine()
		// assert.NoError(t, err)

		// body, _, err := reader.ReadLine()
		// assert.NoError(t, err)

		// fmt.Println(string(requestLine), string(headers), "body", string(body))
	})
}
