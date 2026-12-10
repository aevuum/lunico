package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	GRPCAddr             string
	SlowRequestThreshold time.Duration
	DatabaseURL          string
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	MenuCacheTTL         time.Duration
	JWTSecret            string
	JWTTTL               time.Duration
	AdminUsername        string
	AdminPassword        string
	MigrateOnStart       bool
	Location             *time.Location
	LogLevel             slog.Level
}

func Load() (Config, error) {
	e := &env{}
	cfg := Config{
		GRPCAddr:             e.string("GRPC_ADDR", ":50051"),
		SlowRequestThreshold: e.duration("SLOW_REQUEST_THRESHOLD", 500*time.Millisecond),
		DatabaseURL:          e.string("DATABASE_URL", ""),
		RedisAddr:            e.string("REDIS_ADDR", "localhost:6379"),
		RedisPassword:        e.string("REDIS_PASSWORD", ""),
		RedisDB:              e.int("REDIS_DB", 0),
		MenuCacheTTL:         e.duration("MENU_CACHE_TTL", 10*time.Minute),
		JWTSecret:            e.string("JWT_SECRET", ""),
		JWTTTL:               e.duration("JWT_TTL", 12*time.Hour),
		AdminUsername:        e.string("ADMIN_USERNAME", "admin"),
		AdminPassword:        e.string("ADMIN_PASSWORD", ""),
		MigrateOnStart:       e.bool("MIGRATE_ON_START", true),
		Location:             e.location("RESTAURANT_TIMEZONE", "Asia/Dubai"),
		LogLevel:             e.level("LOG_LEVEL", slog.LevelInfo),
	}
	if cfg.DatabaseURL == "" {
		e.errs = append(e.errs, errors.New("DATABASE_URL is required"))
	}
	return cfg, errors.Join(e.errs...)
}

func (c Config) ValidateServe() error {
	var errs []error
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	if c.AdminUsername == "" {
		errs = append(errs, errors.New("ADMIN_USERNAME is required"))
	}
	if len(c.AdminPassword) < 8 {
		errs = append(errs, errors.New("ADMIN_PASSWORD must be at least 8 characters"))
	}
	return errors.Join(errs...)
}

type env struct {
	errs []error
}

func (e *env) string(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func (e *env) int(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return n
}

func (e *env) bool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return b
}

func (e *env) duration(key string, def time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return d
}

func (e *env) location(key, def string) *time.Location {
	loc, err := time.LoadLocation(e.string(key, def))
	if err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
		return time.UTC
	}
	return loc
}

func (e *env) level(key string, def slog.Level) slog.Level {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(v)); err != nil {
		e.errs = append(e.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return lvl
}
