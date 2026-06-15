package server

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Handler[Hlr, Middleware any] interface {
	GetHandler() http.Handler
	RegisterRoutes(Routes[Hlr, Middleware]) error
}

type Server[Hlr, Middleware any] struct {
	Handler        Handler[Hlr, Middleware]
	Port           int
	Routes         Routes[Hlr, Middleware]
	serverInstance *http.Server
}

const (
	defaultReadTimeout       = 10 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultWriteTimeout      = 30 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultMaxHeaderBytes    = 1 << 20
)

func New[hlr, Middleware any](handler Handler[hlr, Middleware], routes Routes[hlr, Middleware], port int) *Server[hlr, Middleware] {
	return &Server[hlr, Middleware]{Handler: handler, Routes: routes, Port: port}
}

func (s *Server[hlr, Middleware]) httpServer() (*http.Server, error) {

	if err := s.Handler.RegisterRoutes(s.Routes); err != nil {
		return nil, fmt.Errorf("failed to register routes: %w", err)
	}

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.Port),
		Handler:           s.Handler.GetHandler(),
		ReadTimeout:       defaultReadTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
		MaxHeaderBytes:    defaultMaxHeaderBytes,
	}

	s.serverInstance = httpServer

	return httpServer, nil
}

func (s *Server[hlr, Middleware]) Start() error {
	httpServer, err := s.httpServer()
	if err != nil {
		return fmt.Errorf("failed to create HTTP server: %w", err)
	}

	err = httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	return nil
}

func (s *Server[hlr, Middleware]) Stop(ctx context.Context) error {
	return s.serverInstance.Shutdown(ctx)
}

func (s *Server[hlr, Middleware]) SetRoutes(group string, r []Route[hlr, Middleware]) {
	if setupedRoutes, exists := routes.Load(group); exists {
		existingRoutes := setupedRoutes.([]Route[hlr, Middleware])
		routes.Store(group, append(existingRoutes, r...))
		return
	} else {
		routes.Store(group, r)
	}
}
