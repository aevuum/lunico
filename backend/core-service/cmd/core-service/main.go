package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	"github.com/aevuum/lunico/backend/core-service/internal/app"
	"github.com/aevuum/lunico/backend/core-service/internal/config"
	"github.com/aevuum/lunico/backend/core-service/internal/logger"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "core-service:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	command := "serve"
	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}

	switch command {
	case "serve":
		return app.Serve(ctx, cfg, log)
	case "migrate":
		return app.Migrate(ctx, cfg, log, args)
	case "healthcheck":
		return app.HealthCheck(ctx, cfg.GRPCAddr)
	default:
		return fmt.Errorf("unknown command %q, expected serve, migrate or healthcheck", command)
	}
}
