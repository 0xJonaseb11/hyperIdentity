package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	clientapp "github.com/0xJonaseb11/hyperIdentity/internal/client/app"
)

type Server struct {
	cfg           *clientapp.Services
	services      *clientapp.Services
	server        *http.Server
	metricsServer *http.Server
}

func NewServer(ctx context.Context, cfgPath string) (*Server, error) {
	services, err := clientapp.Bootstrap(ctx, clientapp.Options{ConfigPath: cfgPath})
	if err != nil {
		return nil, err
	}

	router := NewRouter(services)
	handler := router.Handler(services.Config, services.Metrics)

	port := services.Config.Port
	if port == 0 {
		port = 8080
	}

	httpServer := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       services.Config.Timeout,
		WriteTimeout:      services.Config.Timeout,
		IdleTimeout:       60 * time.Second,
	}

	metricsServer := services.StartMetricsServer(ctx)

	return &Server{
		services:      services,
		server:        httpServer,
		metricsServer: metricsServer,
	}, nil
}

func (s *Server) ListenAndServe() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.metricsServer != nil {
		_ = s.metricsServer.Shutdown(ctx)
	}
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}
	return s.services.Close()
}

func (s *Server) Addr() string {
	return s.server.Addr
}
