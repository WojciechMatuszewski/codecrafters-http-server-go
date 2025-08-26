package server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/ucarion/urlpath"
)

type Server struct {
	Host string
	Port string

	logger   *slog.Logger
	listener net.Listener
	handlers []Handler
}

func New(ctx context.Context, logger *slog.Logger, host string, port string) (*Server, error) {
	cfg := net.ListenConfig{}
	listener, err := cfg.Listen(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}
	logger.Info("listening", "address", listener.Addr().String())

	return &Server{
		Host: host,
		Port: port,

		logger:   logger.With(slog.String("component", "server")),
		listener: listener,
		handlers: []Handler{},
	}, nil
}

type Handler struct {
	fn      HandlerFunc
	method  string
	pattern string
}

type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func (s *Server) HandleFunc(method string, pattern string, fn HandlerFunc) {
	s.handlers = append(s.handlers, Handler{
		fn:      fn,
		method:  method,
		pattern: pattern,
	})
}

func (s *Server) Serve() error {
	s.logger.Info("accepting connections", "address", s.listener.Addr().String())

	defer s.listener.Close()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			s.logger.Error("failed to accept connection", "error", err.Error())

			if errors.Is(err, net.ErrClosed) {
				return nil
			}

			return err
		}

		s.logger.Info("accepted connection", "remote", conn.RemoteAddr().String())

		go func(conn net.Conn) {
			err := s.handleConnection(conn)
			if err != nil {
				s.logger.Error("error handling connection", "error", err)
			}
		}(conn)
	}
}

func (s *Server) URL() string {
	return fmt.Sprintf("http://%s/", s.listener.Addr().String())
}

func (s *Server) handleConnection(conn net.Conn) error {
	defer conn.Close()

	req, err := s.readRequest(conn)
	if err != nil {
		return fmt.Errorf("failed to handle connection: %w", err)
	}
	defer req.Body.Close()

	var foundHandlerFunc HandlerFunc
	for _, handler := range s.handlers {
		if req.Method != handler.method {
			continue
		}

		pattern := urlpath.New(handler.pattern)

		match, matches := pattern.Match(req.URL.Path)
		if !matches {
			s.logger.Debug("does not match the pattern", "pattern", handler.pattern, "path", req.URL.Path)
			continue
		}

		for key, value := range match.Params {
			req.SetPathValue(key, value)
		}

		foundHandlerFunc = handler.fn
		break
	}

	w := &responseWriter{conn: conn, req: req, header: http.Header{}}
	if foundHandlerFunc == nil {
		http.NotFound(w, req)
		return nil
	}

	defer func(w *responseWriter) {
		r := recover()
		if r != nil {
			s.logger.Error("panic in handler", "panic", r, "stack", string(debug.Stack()))
			if !w.wroteHeader {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}
	}(w)

	err = foundHandlerFunc(w, req)
	if err != nil {
		if !w.wroteHeader {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}

		return fmt.Errorf("failure in the handler: %w", err)
	}

	return nil
}

func (s *Server) readRequest(conn net.Conn) (*http.Request, error) {
	r := bufio.NewReader(conn)
	return http.ReadRequest(r)
}

type responseWriter struct {
	http.ResponseWriter

	conn net.Conn
	req  *http.Request

	header      http.Header
	wroteHeader bool
	status      string
	code        int
}

func (rw *responseWriter) Header() http.Header {
	return rw.header
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if b != nil {
		rw.header.Set("Content-Length", fmt.Sprintf("%d", len(b)))
	}

	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}

	if rw.header.Get("Content-Type") == "" {
		rw.header.Set("Content-Type", "text/plain")
	}

	if isGzipEncoding(rw.req) {
		rw.header.Set("Content-Encoding", "gzip")
	}

	output := bytes.NewBuffer([]byte{})

	output.WriteString(fmt.Sprintf("%v ", "HTTP/1.1"))
	output.WriteString(fmt.Sprintf("%v ", rw.code))
	output.WriteString(fmt.Sprintf("%v", rw.status))
	output.WriteString("\r\n")

	rw.Header().WriteSubset(output, nil)

	output.WriteString("\r\n")

	if b != nil {
		output.Write(b)
	}

	return rw.conn.Write(output.Bytes())
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.status = http.StatusText(statusCode)
	rw.code = statusCode
	rw.wroteHeader = true
}

func isGzipEncoding(req *http.Request) bool {
	encoding := req.Header.Get("Accept-Encoding")
	if encoding == "" {
		return false
	}

	if encoding == "gzip" {
		return true
	}

	encodings := strings.Split(encoding, ",")
	for _, enc := range encodings {
		if strings.TrimSpace(enc) == "gzip" {
			return true
		}
	}
	return false
}
