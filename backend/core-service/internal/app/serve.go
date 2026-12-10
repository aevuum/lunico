package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	"github.com/aevuum/lunico/backend/core-service/internal/auth"
	"github.com/aevuum/lunico/backend/core-service/internal/config"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
	rediscache "github.com/aevuum/lunico/backend/core-service/internal/repository/redis"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
	grpctransport "github.com/aevuum/lunico/backend/core-service/internal/transport/grpc"
)

const shutdownTimeout = 10 * time.Second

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

	redisClient := goredis.NewClient(&goredis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	defer redisClient.Close()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Warn("redis is unavailable, menu will be served from postgres", "error", err)
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	menuService := service.NewMenuService(
		postgres.NewMenuRepository(pool),
		rediscache.NewMenuCache(redisClient, cfg.MenuCacheTTL),
		log,
	)
	reservationService := service.NewReservationService(
		postgres.NewReservationRepository(pool),
		service.DefaultReservationPolicy(cfg.Location),
		time.Now,
		log,
	)
	authService := service.NewAuthService(postgres.NewAdminRepository(pool), auth.NewBcryptHasher(0), tokens, log)

	if err := authService.EnsureAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return fmt.Errorf("provision admin: %w", err)
	}

	srv := grpctransport.NewServer(
		grpctransport.Options{Logger: log, Tokens: tokens, SlowThreshold: cfg.SlowRequestThreshold},
		grpctransport.Services{Menu: menuService, Reservation: reservationService, Auth: authService},
	)

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.GRPCAddr, err)
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(listener)
	}()
	log.Info("core-service listening", "addr", listener.Addr().String())

	select {
	case err := <-serveErr:
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return fmt.Errorf("grpc server: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down core-service")
	stopped := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(shutdownTimeout):
		srv.Stop()
	}
	log.Info("core-service stopped")
	return nil
}
