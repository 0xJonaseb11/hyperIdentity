package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	clientapp "github.com/0xJonaseb11/hyperIdentity/internal/client/app"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
)

type Server struct {
	cfg      *config.Config
	services *clientapp.Services
	server   *http.Server
}

func NewServer(ctx context.Context, cfgPath string) (*Server, error) {
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	services, err := clientapp.Bootstrap(ctx, clientapp.Options{ConfigPath: cfgPath})
	if err != nil {
		return nil, err
	}

	router := NewRouter(services)
	handler := router.Handler(cfg)

	port := cfg.Port
	if port == 0 {
		port = 8080
	}

	httpServer := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.Timeout,
		WriteTimeout:      cfg.Timeout,
		IdleTimeout:       60 * time.Second,
	}

	return &Server{
		cfg:      cfg,
		services: services,
		server:   httpServer,
	}, nil
}

func (s *Server) ListenAndServe() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}
	return s.services.Close()
}

func (s *Server) Addr() string {
	return s.server.Addr
}
