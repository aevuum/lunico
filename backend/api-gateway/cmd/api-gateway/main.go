package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/aevuum/lunico/backend/api-gateway/internal/auth"
	"github.com/aevuum/lunico/backend/api-gateway/internal/client"
	"github.com/aevuum/lunico/backend/api-gateway/internal/config"
	"github.com/aevuum/lunico/backend/api-gateway/internal/handler"
	"github.com/aevuum/lunico/backend/api-gateway/internal/logger"
	"github.com/aevuum/lunico/backend/api-gateway/internal/router"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api-gateway:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.LogLevel)

	core, err := client.DialCore(cfg.CoreGRPCAddr)
	if err != nil {
		return err
	}
	defer core.Close()

	app := router.New(
		router.Config{
			CORSAllowOrigins: cfg.CORSAllowOrigins,
			LoginRateLimit:   cfg.LoginRateLimit,
			TrustProxy:       cfg.TrustProxy,
		},
		log,
		handler.New(core.Menu, core.Reservation, core.Auth, cfg.RequestTimeout),
		auth.NewVerifier(cfg.JWTSecret),
		handler.GRPCHealthChecker{Client: core.Health},
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() {
		listenErr <- app.Listen(cfg.HTTPAddr, fiber.ListenConfig{DisableStartupMessage: true})
	}()
	log.Info("api-gateway listening", "addr", cfg.HTTPAddr, "core", cfg.CoreGRPCAddr)

	select {
	case err := <-listenErr:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down api-gateway")
	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("api-gateway stopped")
	return nil
}
