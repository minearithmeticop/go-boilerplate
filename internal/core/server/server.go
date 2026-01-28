package server

import (
	"context"

	"net/http"
	"time"

	"microservice/pkg/logger"
)

// Server represents the HTTP server
type Server struct {
	server *http.Server
	logger logger.Logger
}

// New creates a new server instance
func New(addr string, handler http.Handler, logger logger.Logger) *Server {
	return &Server{
		server: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		logger: logger,
	}
}

// Start starts the server
func (s *Server) Start() error {
	s.logger.Info(context.Background(), "starting server", logger.Field{Key: "addr", Value: s.server.Addr})
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info(ctx, "shutting down server")
	return s.server.Shutdown(ctx)
}
