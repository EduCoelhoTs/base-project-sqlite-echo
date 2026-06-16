package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Handler[Hlr, Middleware any] interface {
	GetHandler() http.Handler
	RegisterRoutes(Routes[Hlr, Middleware])
}

type Server[Hlr, Middleware any] struct {
	Handler        Handler[Hlr, Middleware]
	Port           int
	serverInstance *http.Server
}

const (
	defaultReadTimeout       = 10 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultWriteTimeout      = 30 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultMaxHeaderBytes    = 1 << 20
)

func New[hlr, Middleware any](handler Handler[hlr, Middleware], port int) *Server[hlr, Middleware] {
	return &Server[hlr, Middleware]{Handler: handler, Port: port}
}

func (s *Server[hlr, Middleware]) Start() error {
	httpServer, err := s.httpServer()
	if err != nil {
		return fmt.Errorf("failed to create HTTP server: %w", err)
	}

	slog.Info("Starting server", "port", s.Port)
	return httpServer.ListenAndServe()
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

func (s *Server[hlr, Middleware]) httpServer() (*http.Server, error) {
	if err := s.registerRoutes(); err != nil {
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

func (s *Server[hlr, Middleware]) registerRoutes() error {
	var routesMap Routes[hlr, Middleware]
	routes.Range(func(key, value any) bool {
		routesMap[key.(string)] = value.([]Route[hlr, Middleware])
		return true
	})

	s.Handler.RegisterRoutes(routesMap)

	return nil
}
