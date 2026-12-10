package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"google.golang.org/grpc/metadata"

	"github.com/aevuum/lunico/backend/api-gateway/internal/middleware"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

type Handler struct {
	menu        menuv1.MenuServiceClient
	reservation reservationv1.ReservationServiceClient
	auth        authv1.AuthServiceClient
	timeout     time.Duration
}

func New(
	menu menuv1.MenuServiceClient,
	reservation reservationv1.ReservationServiceClient,
	auth authv1.AuthServiceClient,
	timeout time.Duration,
) *Handler {
	return &Handler{menu: menu, reservation: reservation, auth: auth, timeout: timeout}
}

func (h *Handler) rpcContext(c fiber.Ctx) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	md := metadata.MD{}
	if id := requestid.FromContext(c); id != "" {
		md.Set("x-request-id", id)
	}
	if token := middleware.TokenFrom(c); token != "" {
		md.Set("authorization", "Bearer "+token)
	}
	return metadata.NewOutgoingContext(ctx, md), cancel
}

func pathID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fieldError("id", "must be a positive integer")
	}
	return id, nil
}

func parseJSON(c fiber.Ctx, out any) error {
	if err := c.Bind().JSON(out); err != nil {
		return badRequest("invalid JSON body")
	}
	return nil
}
