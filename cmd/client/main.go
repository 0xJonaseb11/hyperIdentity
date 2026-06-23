package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	configPath := os.Getenv("CONFIG_PATH")

	services, err := app.Bootstrap(ctx, app.Options{ConfigPath: configPath})
	if err != nil {
		log.Fatalf("client bootstrap failed: %v", err)
	}
	defer func() {
		if err := services.Close(); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	log.Printf("hyperidentity client ready (channel=%s)", services.Gateway.ChannelName())

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := services.Ready(shutdownCtx); err != nil {
		log.Printf("final health check failed: %v", err)
	}
}
