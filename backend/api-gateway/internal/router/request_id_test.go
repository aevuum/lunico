package router_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"

	"github.com/aevuum/lunico/backend/api-gateway/internal/auth"
	"github.com/aevuum/lunico/backend/api-gateway/internal/handler"
	"github.com/aevuum/lunico/backend/api-gateway/internal/router"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

type recordingMenuServer struct {
	menuv1.UnimplementedMenuServiceServer
	seen chan string
}

func (s *recordingMenuServer) GetMenu(ctx context.Context, _ *menuv1.GetMenuRequest) (*menuv1.GetMenuResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("x-request-id")
	if len(values) == 0 {
		s.seen <- ""
	} else {
		s.seen <- values[0]
	}
	return &menuv1.GetMenuResponse{}, nil
}

func TestRequestIDReachesCoreUnchangedAcrossRequests(t *testing.T) {
	grpcListener := bufconn.Listen(1 << 20)
	core := &recordingMenuServer{seen: make(chan string, 1)}
	srv := grpc.NewServer()
	menuv1.RegisterMenuServiceServer(srv, core)
	go func() { _ = srv.Serve(grpcListener) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///core",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return grpcListener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	app := router.New(
		router.Config{CORSAllowOrigins: []string{allowedOrigin}, LoginRateLimit: 10},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		handler.New(
			menuv1.NewMenuServiceClient(conn),
			reservationv1.NewReservationServiceClient(conn),
			authv1.NewAuthServiceClient(conn),
			time.Second,
		),
		auth.NewVerifier(testSecret),
		&healthCheckerMock{},
	)
	httpListener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(httpListener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for i := range 200 {
		want := fmt.Sprintf("request-%06d", i)
		req, err := http.NewRequest(http.MethodGet, "http://"+httpListener.Addr().String()+"/api/menu", nil)
		require.NoError(t, err)
		req.Header.Set("X-Request-ID", want)
		resp, err := client.Do(req)
		require.NoError(t, err)
		_ = resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Equal(t, want, <-core.seen, "request %d", i)
	}
}
