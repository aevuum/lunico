package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type HealthChecker interface {
	Check(ctx context.Context) (healthpb.HealthCheckResponse_ServingStatus, error)
}

type GRPCHealthChecker struct {
	Client healthpb.HealthClient
}

func (g GRPCHealthChecker) Check(ctx context.Context) (healthpb.HealthCheckResponse_ServingStatus, error) {
	resp, err := g.Client.Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return healthpb.HealthCheckResponse_UNKNOWN, err
	}
	return resp.GetStatus(), nil
}

func Live(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

func Ready(checker HealthChecker) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		status, err := checker.Check(ctx)
		if err != nil || status != healthpb.HealthCheckResponse_SERVING {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "unavailable", "core": status.String()})
		}
		return c.JSON(fiber.Map{"status": "ok", "core": status.String()})
	}
}
