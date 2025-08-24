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

type HandlerFunc func(w http.ResponseWriter, r *http.Request)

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
		go s.handleConnection(conn)
	}
}

func (s *Server) URL() string {
	return fmt.Sprintf("http://%s/", s.listener.Addr().String())
}

func (s *Server) handleConnection(conn net.Conn) error {
	defer conn.Close()

	req, err := s.readRequest(conn)
	if err != nil {
		return err
	}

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

	w := &responseWriter{conn: conn, header: http.Header{}}
	if foundHandlerFunc == nil {
		http.NotFound(w, req)
		return nil
	}

	// TODO: Handle panics here.
	// Close the body?
	foundHandlerFunc(w, req)

	return nil
}

func (s *Server) readRequest(conn net.Conn) (*http.Request, error) {
	r := bufio.NewReader(conn)
	return http.ReadRequest(r)
}

type responseWriter struct {
	http.ResponseWriter
	conn net.Conn

	header      http.Header
	wroteHeader bool

	status string
	code   int
}

func (r *responseWriter) Header() http.Header {
	return r.header
}

func (r *responseWriter) Write(b []byte) (int, error) {
	if b != nil {
		r.header.Set("Content-Length", fmt.Sprintf("%d", len(b)))
	}

	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	if r.header.Get("Content-Type") == "" {
		r.header.Set("Content-Type", "text/plain")
	}

	output := bytes.NewBuffer([]byte{})

	output.WriteString(fmt.Sprintf("%v ", "HTTP/1.1"))
	output.WriteString(fmt.Sprintf("%v ", r.code))
	output.WriteString(fmt.Sprintf("%v", r.status))
	output.WriteString("\r\n")

	r.Header().WriteSubset(output, nil)

	output.WriteString("\r\n")

	if b != nil {
		output.Write(b)
	}

	return r.conn.Write(output.Bytes())
}

func (r *responseWriter) WriteHeader(statusCode int) {
	r.status = http.StatusText(statusCode)
	r.code = statusCode
	r.wroteHeader = true
}
