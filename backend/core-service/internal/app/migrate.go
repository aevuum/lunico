package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aevuum/lunico/backend/core-service/internal/config"
	"github.com/aevuum/lunico/backend/core-service/internal/migrator"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
)

func Migrate(ctx context.Context, cfg config.Config, log *slog.Logger, args []string) error {
	command := "up"
	if len(args) > 0 {
		command = args[0]
	}

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	m, err := migrator.New(pool)
	if err != nil {
		return err
	}
	defer m.Close()

	switch command {
	case "up":
		return migrateUp(ctx, m, log)
	case "down":
		result, err := m.Down(ctx)
		if err != nil {
			return fmt.Errorf("migrate down: %w", err)
		}
		log.Info("migration rolled back", "version", result.Source.Version, "path", result.Source.Path, "duration", result.Duration.String())
		return nil
	case "status":
		statuses, err := m.Status(ctx)
		if err != nil {
			return fmt.Errorf("migration status: %w", err)
		}
		for _, s := range statuses {
			log.Info("migration", "version", s.Source.Version, "path", s.Source.Path, "state", s.State, "applied_at", s.AppliedAt)
		}
		return nil
	default:
		return fmt.Errorf("unknown migrate command %q, expected up, down or status", command)
	}
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	m, err := migrator.New(pool)
	if err != nil {
		return err
	}
	defer m.Close()
	return migrateUp(ctx, m, log)
}

func migrateUp(ctx context.Context, m *migrator.Migrator, log *slog.Logger) error {
	results, err := m.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrate up: %w", err)
	}
	if len(results) == 0 {
		log.Info("database schema is up to date")
	}
	for _, r := range results {
		log.Info("migration applied", "version", r.Source.Version, "path", r.Source.Path, "duration", r.Duration.String())
	}
	return nil
}
