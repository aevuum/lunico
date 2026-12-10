package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/aevuum/lunico/backend/api-gateway/internal/auth"
)

type localKey string

const (
	adminKey localKey = "admin"
	tokenKey localKey = "token"
)

type TokenVerifier interface {
	Verify(token string) (*auth.Claims, error)
}

func RequireAdmin(verifier TokenVerifier) fiber.Handler {
	return func(c fiber.Ctx) error {
		scheme, token, found := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
		token = strings.TrimSpace(token)
		if !found || !strings.EqualFold(scheme, "bearer") || token == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing bearer token")
		}
		claims, err := verifier.Verify(token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
		}
		c.Locals(adminKey, claims.Subject)
		c.Locals(tokenKey, token)
		return c.Next()
	}
}

func AdminFrom(c fiber.Ctx) string {
	admin, _ := c.Locals(adminKey).(string)
	return admin
}

func TokenFrom(c fiber.Ctx) string {
	token, _ := c.Locals(tokenKey).(string)
	return token
}
