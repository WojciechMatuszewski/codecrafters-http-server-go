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

	foundHandlerFunc(w, req)
	return nil
}

func (s *Server) readRequest(conn net.Conn) (*http.Request, error) {
	r := bufio.NewReader(conn)
	return http.ReadRequest(r)
	// rawRequestLine, _, err := r.ReadLine()
	// if err != nil {
	// 	return nil, err
	// }

	// requestLine := strings.Split(string(rawRequestLine), " ")
	// if len(requestLine) < 3 {
	// 	return nil, errors.New("malformed request line")
	// }
	// method := requestLine[0]
	// path := requestLine[1]
	// // httpVersion := requestLine[2]

	// headers := make(map[string]string)
	// for {
	// 	rawHeaderLine, _, err := r.ReadLine()
	// 	if err != nil {
	// 		break
	// 	}

	// 	key, value, ok := strings.Cut(string(rawHeaderLine), ":")
	// 	if !ok {
	// 		break
	// 	}

	// 	headers[key] = value
	// }

	// req, err := http.NewRequest(method, path, nil)
	// if err != nil {
	// 	return nil, fmt.Errorf("could not construct request: %w", err)
	// }
	// for key, value := range headers {
	// 	req.Header.Set(key, value)
	// }

	// return req, nil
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

// func (s *Server) respond(conn net.Conn, resp Response) error {
// 	output := resp.String()

// 	s.logger.Info("writing response", "response", output)

// 	_, err := conn.Write([]byte(output))
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

// type PathParams struct {
// 	entries map[string]string
// }

// func NewPathParams(entries map[string]string) PathParams {
// 	return PathParams{entries: entries}
// }

// func (p PathParams) MustGet(key string) string {
// 	value, found := p.entries[key]
// 	if !found {
// 		panic(fmt.Errorf("key not found in path params: %v", key))
// 	}

// 	return value
// }

// type Request struct {
// 	Method      string
// 	Path        string
// 	HTTPVersion string
// 	Headers     Headers
// 	Body        []byte

// 	PathParams PathParams
// }

// const HTTPVersion = "HTTP/1.1"

// type Response struct {
// 	StatusCode int
// 	Reason     string
// 	Headers    Headers
// 	Body       []byte
// }

// func NotFoundResponse(body []byte) Response {
// 	headers := NewHeaders(make(map[string]string))

// 	return Response{
// 		StatusCode: 404,
// 		Reason:     "Not Found",
// 		Headers:    headers,
// 		Body:       body,
// 	}
// }

// func OkResponse(body []byte) Response {
// 	headers := NewHeaders(make(map[string]string))

// 	if body != nil {
// 		headers.Set("Content-Length", strconv.Itoa(len(body)))
// 		headers.Set("Content-Type", "text/plain")
// 	}

// 	return Response{
// 		StatusCode: 200,
// 		Reason:     "OK",
// 		Headers:    headers,
// 		Body:       body,
// 	}
// }

// func ServerFailureResponse(body []byte) Response {
// 	headers := NewHeaders(make(map[string]string))

// 	if body != nil {
// 		headers.Set("Content-Length", strconv.Itoa(len(body)))
// 		headers.Set("Content-Type", "text/plain")
// 	}

// 	return Response{
// 		StatusCode: 500,
// 		Reason:     "INTERNAL_SERVER_ERROR",
// 		Headers:    headers,
// 		Body:       body,
// 	}
// }

// func (r Response) String() string {
// 	output := ""

// 	output += fmt.Sprintf("%v ", HTTPVersion)
// 	output += fmt.Sprintf("%v ", r.StatusCode)
// 	output += fmt.Sprintf("%v", r.Reason)
// 	output += "\r\n"

// 	output += r.Headers.String()
// 	output += "\r\n"

// 	if r.Body != nil {
// 		output += string(r.Body)
// 	}

// 	return output
// }

// type Headers struct {
// 	entries map[string]string
// }

// func NewHeaders(entries map[string]string) Headers {
// 	return Headers{entries: entries}
// }

// func (h Headers) String() string {
// 	output := ""
// 	for key, value := range h.entries {
// 		output += fmt.Sprintf("%v: %v\r\n", key, value)
// 	}

// 	return output
// }

// func (h Headers) Set(key string, value string) {
// 	h.entries[key] = value
// }

// func (h Headers) MustGet(key string) string {
// 	value, found := h.entries[key]
// 	if !found {
// 		panic(fmt.Errorf("header key not found: %v", key))
// 	}

// 	return value
// }
