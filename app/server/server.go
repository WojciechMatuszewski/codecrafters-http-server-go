package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"regexp"
	"strconv"
	"strings"
)

type Server struct {
	Host string
	Port string

	logger   *slog.Logger
	listener net.Listener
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
	}, nil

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

	pattern, err := regexp.Compile(`^/echo/(?P<str>\w+)/?$`)
	if err != nil {
		return err
	}
	matches := pattern.FindStringSubmatch(req.Path)
	if len(matches) != 0 {
		value := matches[pattern.SubexpIndex("str")]
		return s.respond(conn, ok(headers{"Content-Type": "text/plain"}, []byte(value)))
	}

	if req.Path != "/" {
		return s.respond(conn, notFound(nil, nil))
	} else {
		return s.respond(conn, ok(nil, nil))
	}
}

func (s *Server) respond(conn net.Conn, resp response) error {
	output := resp.String()

	s.logger.Info("writing response", "response", output)

	_, err := conn.Write([]byte(output))
	if err != nil {
		return err
	}

	return nil
}

type request struct {
	Method      string
	Path        string
	HTTPVersion string

	Headers headers

	Body []byte

	pathValues map[string]string
}

func readRequest(conn net.Conn) (request, error) {
	r := bufio.NewReader(conn)
	rawRequestLine, _, err := r.ReadLine()
	if err != nil {
		return request{}, err
	}

	requestLine := strings.Split(string(rawRequestLine), " ")
	if len(requestLine) < 3 {
		return request{}, errors.New("malformed request line")
	}

	req := request{
		Method:      requestLine[0],
		Path:        requestLine[1],
		HTTPVersion: requestLine[2],

		Headers: headers{},
		Body:    nil,

		pathValues: make(map[string]string),
	}

	return req, nil
}

const HTTPVersion = "HTTP/1.1"

type response struct {
	StatusCode int
	Reason     string

	Headers headers

	Body []byte
}

func notFound(headers headers, body []byte) response {
	return response{
		StatusCode: 404,
		Reason:     "Not Found",
		Headers:    headers,
		Body:       body,
	}
}

func ok(headers headers, body []byte) response {
	if body != nil {
		headers["Content-Length"] = strconv.Itoa(len(string(body)))
	}

	return response{
		StatusCode: 200,
		Reason:     "OK",
		Headers:    headers,
		Body:       body,
	}
}

func (r response) String() string {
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

type headers map[string]string

func (h headers) String() string {
	output := ""
	for key, value := range h {
		output += fmt.Sprintf("%v:%v\r\n", key, value)
	}
	return output
}
