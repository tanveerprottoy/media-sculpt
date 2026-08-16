// Package http provides the HTTP delivery layer for Media Sculpt.
package http

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Server owns the HTTP server, its routes, and graceful shutdown.
type Server struct {
	srv      *http.Server
	handlers *Handlers
	logger   *slog.Logger
}

// NewServer builds the Server. The logger may be nil; a discard logger is
// used as a fallback.
func NewServer(logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	h := newHandlers(logger)
	s := &Server{
		handlers: h,
		logger:   logger,
	}
	s.srv = &http.Server{
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return s
}

// routes assembles the middleware chain and the route table.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handlers.health)
	mux.HandleFunc("POST /api/v1/uploads", s.handlers.upload)

	return s.recoverPanic(s.logRequests(s.securityHeaders(mux)))
}

// ListenAndServe binds addr and serves until the returned error is a
// non-ErrServerClosed error.
func (s *Server) ListenAndServe(addr string) error {
	s.logger.Info("http server listening", "addr", addr)
	return s.srv.ListenAndServe()
}

// Serve runs the server on ln until Shutdown is called.
func (s *Server) Serve(ln net.Listener) error {
	return s.srv.Serve(ln)
}

// Shutdown gracefully stops the server, waiting up to timeout for in-flight
// requests to finish.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
