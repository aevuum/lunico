package handler

import (
	"github.com/gofiber/fiber/v3"

	"github.com/aevuum/lunico/backend/api-gateway/internal/middleware"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
)

func (h *Handler) Login(c fiber.Ctx) error {
	var body loginRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	resp, err := h.auth.Login(ctx, &authv1.LoginRequest{Username: body.Username, Password: body.Password})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(loginResponse{
		AccessToken: resp.GetAccessToken(),
		TokenType:   "Bearer",
		ExpiresAt:   timeFromProto(resp.GetExpiresAt()),
	})
}

func (h *Handler) Me(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"username": middleware.AdminFrom(c)})
}
