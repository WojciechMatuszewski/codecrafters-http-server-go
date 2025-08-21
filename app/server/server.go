package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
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

type HandlerFunc func(request Request) (Response, error)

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

	req, err := readRequest(conn)
	if err != nil {
		return err
	}

	var foundHandlerFunc HandlerFunc
	for _, handler := range s.handlers {
		pattern := urlpath.New(handler.pattern)

		match, matches := pattern.Match(req.Path)
		if !matches {
			s.logger.Debug("does not match the pattern", "pattern", handler.pattern, "path", req.Path)
			continue
		}

		foundHandlerFunc = handler.fn
		req.PathParams = NewPathParams(match.Params)

		break
	}

	if foundHandlerFunc == nil {
		return s.respond(conn, NotFoundResponse(nil))
	}

	response, err := foundHandlerFunc(req)
	if err != nil {
		return s.respond(conn, ServerFailureResponse(nil))
	}

	return s.respond(conn, response)

}

func (s *Server) respond(conn net.Conn, resp Response) error {
	output := resp.String()

	s.logger.Info("writing response", "response", output)

	_, err := conn.Write([]byte(output))
	if err != nil {
		return err
	}

	return nil
}

type PathParams struct {
	entries map[string]string
}

func NewPathParams(entries map[string]string) PathParams {
	return PathParams{entries: entries}
}

func (p PathParams) MustGet(key string) string {
	value, found := p.entries[key]
	if !found {
		panic(fmt.Errorf("key not found in path params: %v", key))
	}

	return value
}

type Request struct {
	Method      string
	Path        string
	HTTPVersion string
	Headers     Headers
	Body        []byte

	PathParams PathParams
}

func readRequest(conn net.Conn) (Request, error) {
	r := bufio.NewReader(conn)
	rawRequestLine, _, err := r.ReadLine()
	if err != nil {
		return Request{}, err
	}

	requestLine := strings.Split(string(rawRequestLine), " ")
	if len(requestLine) < 3 {
		return Request{}, errors.New("malformed request line")
	}

	headers := NewHeaders(make(map[string]string))

	for {
		rawHeaderLine, _, err := r.ReadLine()
		if err != nil {
			break
		}

		key, value, ok := strings.Cut(string(rawHeaderLine), ":")
		if !ok {
			break
		}

		headers.Set(strings.TrimSpace(key), strings.TrimSpace(value))
	}

	req := Request{
		Method:      requestLine[0],
		Path:        requestLine[1],
		HTTPVersion: requestLine[2],
		Headers:     headers,
		Body:        nil,

		PathParams: NewPathParams(make(map[string]string)),
	}

	return req, nil
}

const HTTPVersion = "HTTP/1.1"

type Response struct {
	StatusCode int
	Reason     string
	Headers    Headers
	Body       []byte
}

func NotFoundResponse(body []byte) Response {
	headers := NewHeaders(make(map[string]string))

	return Response{
		StatusCode: 404,
		Reason:     "Not Found",
		Headers:    headers,
		Body:       body,
	}
}

func OkResponse(body []byte) Response {
	headers := NewHeaders(make(map[string]string))

	if body != nil {
		headers.Set("Content-Length", strconv.Itoa(len(body)))
		headers.Set("Content-Type", "text/plain")
	}

	return Response{
		StatusCode: 200,
		Reason:     "OK",
		Headers:    headers,
		Body:       body,
	}
}

func ServerFailureResponse(body []byte) Response {
	headers := NewHeaders(make(map[string]string))

	if body != nil {
		headers.Set("Content-Length", strconv.Itoa(len(body)))
		headers.Set("Content-Type", "text/plain")
	}

	return Response{
		StatusCode: 500,
		Reason:     "INTERNAL_SERVER_ERROR",
		Headers:    headers,
		Body:       body,
	}
}

func (r Response) String() string {
	output := ""

	output += fmt.Sprintf("%v ", HTTPVersion)
	output += fmt.Sprintf("%v ", r.StatusCode)
	output += fmt.Sprintf("%v", r.Reason)
	output += "\r\n"

	output += r.Headers.String()
	output += "\r\n"

	if r.Body != nil {
		output += string(r.Body)
	}

	return output
}

type Headers struct {
	entries map[string]string
}

func NewHeaders(entries map[string]string) Headers {
	return Headers{entries: entries}
}

func (h Headers) String() string {
	output := ""
	for key, value := range h.entries {
		output += fmt.Sprintf("%v: %v\r\n", key, value)
	}

	return output
}

func (h Headers) Set(key string, value string) {
	h.entries[key] = value
}

func (h Headers) MustGet(key string) string {
	value, found := h.entries[key]
	if !found {
		panic(fmt.Errorf("header key not found: %v", key))
	}

	return value
}
