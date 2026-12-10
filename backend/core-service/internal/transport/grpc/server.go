package grpctransport

import (
	"log/slog"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/aevuum/lunico/backend/core-service/internal/transport/grpc/interceptor"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

var publicMethods = map[string]bool{
	menuv1.MenuService_GetMenu_FullMethodName:                         true,
	menuv1.MenuService_ListCategories_FullMethodName:                  true,
	reservationv1.ReservationService_CreateReservation_FullMethodName: true,
	authv1.AuthService_Login_FullMethodName:                           true,
}

func IsPublicMethod(fullMethod string) bool {
	return publicMethods[fullMethod] || strings.HasPrefix(fullMethod, "/grpc.health.v1.Health/")
}

type Services struct {
	Menu        MenuService
	Reservation ReservationService
	Auth        AuthService
}

type Options struct {
	Logger        *slog.Logger
	Tokens        interceptor.TokenParser
	SlowThreshold time.Duration
}

func NewServer(opts Options, services Services) *grpc.Server {
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		interceptor.Logging(opts.Logger),
		interceptor.Recovery(opts.Logger),
		interceptor.Timing(opts.Logger, opts.SlowThreshold),
		interceptor.Auth(opts.Tokens, IsPublicMethod),
	))

	menuv1.RegisterMenuServiceServer(srv, NewMenuHandler(services.Menu))
	reservationv1.RegisterReservationServiceServer(srv, NewReservationHandler(services.Reservation))
	authv1.RegisterAuthServiceServer(srv, NewAuthHandler(services.Auth))
	healthpb.RegisterHealthServer(srv, health.NewServer())

	return srv
}
