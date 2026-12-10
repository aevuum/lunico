package app

import (
	"context"
	"log/slog"

	"github.com/aevuum/lunico/backend/core-service/internal/config"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
)

func Serve(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if err := cfg.ValidateServe(); err != nil {
		return err
	}

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.MigrateOnStart {
		if err := applyMigrations(ctx, pool, log); err != nil {
			return err
		}
	}

	log.Info("core-service started")
	<-ctx.Done()
	log.Info("core-service stopped")
	return nil
}
