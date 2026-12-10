package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr         string
	CoreGRPCAddr     string
	JWTSecret        string
	CORSAllowOrigins []string
	RequestTimeout   time.Duration
	LoginRateLimit   int
	TrustProxy       bool
	LogLevel         slog.Level
}

func Load() (Config, error) {
	var errs []error
	cfg := Config{
		HTTPAddr:         getString("HTTP_ADDR", ":8080"),
		CoreGRPCAddr:     getString("CORE_GRPC_ADDR", "localhost:50051"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		CORSAllowOrigins: splitList(getString("CORS_ALLOW_ORIGINS", "http://localhost:5173,http://localhost:3000")),
		LogLevel:         slog.LevelInfo,
	}

	var err error
	if cfg.RequestTimeout, err = time.ParseDuration(getString("REQUEST_TIMEOUT", "5s")); err != nil {
		errs = append(errs, fmt.Errorf("REQUEST_TIMEOUT: %w", err))
	}
	if cfg.LoginRateLimit, err = strconv.Atoi(getString("LOGIN_RATE_LIMIT", "10")); err != nil {
		errs = append(errs, fmt.Errorf("LOGIN_RATE_LIMIT: %w", err))
	}
	if cfg.TrustProxy, err = strconv.ParseBool(getString("TRUST_PROXY", "false")); err != nil {
		errs = append(errs, fmt.Errorf("TRUST_PROXY: %w", err))
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(getString("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	if len(cfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	return cfg, errors.Join(errs...)
}

func getString(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
