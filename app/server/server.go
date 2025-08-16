package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
)

type Server struct {
	Address string
	Port    int
	logger  *slog.Logger
}

func New(logger *slog.Logger, address string, port int) *Server {
	return &Server{
		Address: address,
		Port:    port,
		logger:  logger.With(slog.String("component", "server")),
	}
}

func (s *Server) Start(ctx context.Context) error {
	cfg := net.ListenConfig{}
	address := fmt.Sprintf("%v:%v", s.Address, s.Port)

	listener, err := cfg.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()

	s.logger.Info("listening", "address", s.Address, "port", s.Port)

	for {
		err := s.accept(listener)
		if err != nil {
			return err
		}
	}
}

func (s *Server) accept(listener net.Listener) error {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()

	s.logger.Info("accepted connection", "remote", conn.RemoteAddr().String())

	ok := "OK"
	response := Response{
		StatusCode: 200,
		Reason:     &ok,
		Headers:    nil,
	}

	s.logger.Info("writing response", "response", response.String())

	_, err = conn.Write([]byte(response.String()))
	if err != nil {
		return err
	}

	return nil
}

const HTTPVersion = "HTTP/1.1"

type Response struct {
	StatusCode int
	Reason     *string
	Headers    Headers
}

func (r Response) String() string {
	output := ""

	output += fmt.Sprintf("%v ", HTTPVersion)
	output += fmt.Sprintf("%v ", r.StatusCode)
	if r.Reason != nil {
		output += fmt.Sprintf("%v", *r.Reason)
	}
	output += "\r\n"
	output += r.Headers.String()
	return output
}

type Headers map[string]string

func (h Headers) String() string {
	output := ""
	for key, value := range h {
		output += fmt.Sprintf("%v:%v\n", key, value)
	}
	output += "\r\n"
	return output
}
