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

	l, err := cfg.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer l.Close()

	s.logger.Info("listening", "address", s.Address, "port", s.Port)

	conn, err := l.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()

	s.logger.Info("accepted connection", "remote", conn.RemoteAddr())

	return nil
}
