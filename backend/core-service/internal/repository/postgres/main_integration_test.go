//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/aevuum/lunico/backend/core-service/internal/migrator"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx := context.Background()
	container, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("lunico"),
		tcpostgres.WithUsername("lunico"),
		tcpostgres.WithPassword("lunico"),
		tcpostgres.BasicWaitStrategies(),
	)
	defer func() { _ = testcontainers.TerminateContainer(container) }()
	if err != nil {
		return 0, fmt.Errorf("start postgres container: %w", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return 0, err
	}
	pool, err = postgres.NewPool(ctx, dsn)
	if err != nil {
		return 0, err
	}
	defer pool.Close()

	mig, err := migrator.New(pool)
	if err != nil {
		return 0, err
	}
	defer mig.Close()
	if _, err := mig.Up(ctx); err != nil {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}

	return m.Run(), nil
}
