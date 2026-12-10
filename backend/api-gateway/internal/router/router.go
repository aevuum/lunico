package router

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/aevuum/lunico/backend/api-gateway/internal/handler"
	"github.com/aevuum/lunico/backend/api-gateway/internal/middleware"
)

type Config struct {
	CORSAllowOrigins []string
	LoginRateLimit   int
	TrustProxy       bool
}

func New(cfg Config, log *slog.Logger, h *handler.Handler, verifier middleware.TokenVerifier, health handler.HealthChecker) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "lunico-api-gateway",
		Immutable:    true,
		ErrorHandler: handler.ErrorHandler(log),
		BodyLimit:    1 << 20,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		TrustProxy:   cfg.TrustProxy,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback: true,
			Private:  true,
		},
		ProxyHeader: fiber.HeaderXForwardedFor,
	})

	app.Use(requestid.New())
	app.Use(middleware.RequestLogger(log))
	app.Use(recoverer.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:  cfg.CORSAllowOrigins,
		AllowMethods:  []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete, fiber.MethodOptions},
		AllowHeaders:  []string{fiber.HeaderAuthorization, fiber.HeaderContentType, fiber.HeaderXRequestID},
		ExposeHeaders: []string{fiber.HeaderXRequestID},
	}))

	app.Get("/healthz", handler.Live)
	app.Get("/readyz", handler.Ready(health))

	api := app.Group("/api")
	api.Get("/menu", h.GetMenu)
	api.Get("/menu/categories", h.ListCategories)
	api.Post("/reservations", h.CreateReservation)
	api.Post("/auth/login", limiter.New(limiter.Config{
		Max:        max(cfg.LoginRateLimit, 1),
		Expiration: time.Minute,
		LimitReached: func(fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "too many login attempts, try again later")
		},
	}), h.Login)

	admin := api.Group("/admin", middleware.RequireAdmin(verifier))
	admin.Get("/me", h.Me)
	admin.Get("/dishes", h.ListDishes)
	admin.Post("/dishes", h.CreateDish)
	admin.Get("/dishes/:id", h.GetDish)
	admin.Put("/dishes/:id", h.UpdateDish)
	admin.Delete("/dishes/:id", h.DeleteDish)
	admin.Post("/categories", h.CreateCategory)
	admin.Put("/categories/:id", h.UpdateCategory)
	admin.Delete("/categories/:id", h.DeleteCategory)
	admin.Get("/reservations", h.ListReservations)
	admin.Get("/reservations/:id", h.GetReservation)
	admin.Patch("/reservations/:id/status", h.UpdateReservationStatus)

	return app
}
