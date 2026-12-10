package client

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

type Core struct {
	conn        *grpc.ClientConn
	Menu        menuv1.MenuServiceClient
	Reservation reservationv1.ReservationServiceClient
	Auth        authv1.AuthServiceClient
	Health      healthpb.HealthClient
}

func DialCore(addr string) (*Core, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create core-service client: %w", err)
	}
	return &Core{
		conn:        conn,
		Menu:        menuv1.NewMenuServiceClient(conn),
		Reservation: reservationv1.NewReservationServiceClient(conn),
		Auth:        authv1.NewAuthServiceClient(conn),
		Health:      healthpb.NewHealthClient(conn),
	}, nil
}

func (c *Core) Close() error {
	return c.conn.Close()
}
