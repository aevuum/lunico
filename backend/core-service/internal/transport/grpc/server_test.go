package grpctransport_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aevuum/lunico/backend/core-service/internal/auth"
	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
	grpctransport "github.com/aevuum/lunico/backend/core-service/internal/transport/grpc"
	"github.com/aevuum/lunico/backend/core-service/internal/transport/grpc/interceptor"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

const testSecret = "grpc-test-secret-grpc-test-secret"

type testServer struct {
	menu        *menuServiceMock
	reservation *reservationServiceMock
	auth        *authServiceMock
	tokens      *auth.TokenManager

	menuClient        menuv1.MenuServiceClient
	reservationClient reservationv1.ReservationServiceClient
	authClient        authv1.AuthServiceClient
	healthClient      healthpb.HealthClient
}

func startServer(t *testing.T) *testServer {
	t.Helper()
	ts := &testServer{
		menu:        &menuServiceMock{},
		reservation: &reservationServiceMock{},
		auth:        &authServiceMock{},
		tokens:      auth.NewTokenManager(testSecret, time.Hour),
	}

	listener := bufconn.Listen(1 << 20)
	srv := grpctransport.NewServer(
		grpctransport.Options{
			Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
			Tokens:        ts.tokens,
			SlowThreshold: time.Second,
		},
		grpctransport.Services{Menu: ts.menu, Reservation: ts.reservation, Auth: ts.auth},
	)
	go func() { _ = srv.Serve(listener) }()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
		srv.Stop()
		ts.menu.AssertExpectations(t)
		ts.reservation.AssertExpectations(t)
		ts.auth.AssertExpectations(t)
	})

	ts.menuClient = menuv1.NewMenuServiceClient(conn)
	ts.reservationClient = reservationv1.NewReservationServiceClient(conn)
	ts.authClient = authv1.NewAuthServiceClient(conn)
	ts.healthClient = healthpb.NewHealthClient(conn)
	return ts
}

func (ts *testServer) adminContext(t *testing.T) context.Context {
	t.Helper()
	token, _, err := ts.tokens.Issue("admin")
	require.NoError(t, err)
	return metadata.AppendToOutgoingContext(context.Background(), interceptor.AuthorizationHeader, "Bearer "+token)
}

func requireCode(t *testing.T, err error, code codes.Code) *status.Status {
	t.Helper()
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok, "expected grpc status error, got %v", err)
	require.Equal(t, code, st.Code(), st.Message())
	return st
}

func TestServer_PublicGetMenuWorksWithoutToken(t *testing.T) {
	ts := startServer(t)
	ts.menu.On("GetMenu", mock.Anything).Return([]domain.MenuSection{{
		Category: domain.Category{ID: 1, Slug: "tapas", Name: "Tapas"},
		Dishes:   []domain.Dish{{ID: 7, CategoryID: 1, Name: "Patatas Bravas", Price: 3800, IsAvailable: true}},
	}}, nil).Once()

	var trailer metadata.MD
	resp, err := ts.menuClient.GetMenu(context.Background(), &menuv1.GetMenuRequest{}, grpc.Trailer(&trailer))

	require.NoError(t, err)
	require.Len(t, resp.GetSections(), 1)
	assert.Equal(t, "tapas", resp.GetSections()[0].GetCategory().GetSlug())
	assert.Equal(t, int64(3800), resp.GetSections()[0].GetDishes()[0].GetPrice())
	assert.NotEmpty(t, trailer.Get(interceptor.ResponseTimeTrailer), "timing interceptor sets response time trailer")
}

func TestServer_AdminMethodRequiresBearerToken(t *testing.T) {
	ts := startServer(t)
	cases := map[string]context.Context{
		"no metadata":  context.Background(),
		"basic scheme": metadata.AppendToOutgoingContext(context.Background(), "authorization", "Basic YWRtaW46YWRtaW4="),
		"bad token":    metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer not-a-jwt"),
	}
	for name, ctx := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ts.menuClient.ListDishes(ctx, &menuv1.ListDishesRequest{})
			requireCode(t, err, codes.Unauthenticated)
		})
	}
	ts.menu.AssertNotCalled(t, "ListDishes", mock.Anything, mock.Anything)
}

func TestServer_AdminMethodPassesSubjectToService(t *testing.T) {
	ts := startServer(t)
	categoryID := int64(3)
	withSubject := mock.MatchedBy(func(ctx context.Context) bool {
		subject, ok := auth.SubjectFromContext(ctx)
		return ok && subject == "admin"
	})
	ts.menu.On("ListDishes", withSubject, &categoryID).Return([]domain.Dish{{ID: 1, CategoryID: 3}}, nil).Once()

	resp, err := ts.menuClient.ListDishes(ts.adminContext(t), &menuv1.ListDishesRequest{CategoryId: &categoryID})

	require.NoError(t, err)
	assert.Len(t, resp.GetDishes(), 1)
}

func TestServer_ValidationErrorsCarryFieldViolations(t *testing.T) {
	ts := startServer(t)
	verr := &domain.ValidationError{}
	verr.Add("phone", "must contain 7 to 15 digits")
	reservedAt := time.Date(2026, 12, 12, 15, 30, 0, 0, time.UTC)
	ts.reservation.On("Create", mock.Anything, domain.CreateReservationInput{
		GuestName: "Nikita", Phone: "abc", ReservedAt: reservedAt, GuestsCount: 2,
	}).Return(domain.Reservation{}, verr).Once()

	_, err := ts.reservationClient.CreateReservation(context.Background(), &reservationv1.CreateReservationRequest{
		GuestName: "Nikita", Phone: "abc", ReservedAt: timestamppb.New(reservedAt), GuestsCount: 2,
	})

	st := requireCode(t, err, codes.InvalidArgument)
	require.Len(t, st.Details(), 1)
	badRequest, ok := st.Details()[0].(*errdetails.BadRequest)
	require.True(t, ok)
	require.Len(t, badRequest.GetFieldViolations(), 1)
	assert.Equal(t, "phone", badRequest.GetFieldViolations()[0].GetField())
}

func TestServer_MapsDomainErrorsToStatusCodes(t *testing.T) {
	ts := startServer(t)
	admin := ts.adminContext(t)

	ts.reservation.On("Get", mock.Anything, int64(404)).Return(domain.Reservation{}, domain.ErrNotFound).Once()
	_, err := ts.reservationClient.GetReservation(admin, &reservationv1.GetReservationRequest{Id: 404})
	requireCode(t, err, codes.NotFound)

	ts.reservation.On("UpdateStatus", mock.Anything, int64(1), domain.StatusCompleted).
		Return(domain.Reservation{}, domain.ErrInvalidStatusTransition).Once()
	_, err = ts.reservationClient.UpdateReservationStatus(admin, &reservationv1.UpdateReservationStatusRequest{
		Id: 1, Status: reservationv1.ReservationStatus_RESERVATION_STATUS_COMPLETED,
	})
	requireCode(t, err, codes.FailedPrecondition)

	ts.menu.On("DeleteCategory", mock.Anything, int64(2)).Return(domain.ErrCategoryNotEmpty).Once()
	_, err = ts.menuClient.DeleteCategory(admin, &menuv1.DeleteCategoryRequest{Id: 2})
	requireCode(t, err, codes.FailedPrecondition)

	ts.menu.On("CreateCategory", mock.Anything, domain.CategoryInput{Slug: "tapas", Name: "Tapas"}).
		Return(domain.Category{}, domain.ErrAlreadyExists).Once()
	_, err = ts.menuClient.CreateCategory(admin, &menuv1.CreateCategoryRequest{
		Category: &menuv1.CategoryInput{Slug: "tapas", Name: "Tapas"},
	})
	requireCode(t, err, codes.AlreadyExists)

	ts.menu.On("CreateDish", mock.Anything, domain.DishInput{CategoryID: 999, Name: "X"}).
		Return(domain.Dish{}, domain.ErrUnknownCategory).Once()
	_, err = ts.menuClient.CreateDish(admin, &menuv1.CreateDishRequest{Dish: &menuv1.DishInput{CategoryId: 999, Name: "X"}})
	requireCode(t, err, codes.InvalidArgument)

	ts.auth.On("Login", mock.Anything, "admin", "wrong").Return(service.Token{}, domain.ErrInvalidCredentials).Once()
	_, err = ts.authClient.Login(context.Background(), &authv1.LoginRequest{Username: "admin", Password: "wrong"})
	requireCode(t, err, codes.Unauthenticated)

	ts.menu.On("ListCategories", mock.Anything).Return(nil, errors.New("connection reset")).Once()
	_, err = ts.menuClient.ListCategories(context.Background(), &menuv1.ListCategoriesRequest{})
	requireCode(t, err, codes.Internal)
}

func TestServer_RejectsMissingNestedInput(t *testing.T) {
	ts := startServer(t)

	_, err := ts.menuClient.CreateDish(ts.adminContext(t), &menuv1.CreateDishRequest{})

	requireCode(t, err, codes.InvalidArgument)
	ts.menu.AssertNotCalled(t, "CreateDish", mock.Anything, mock.Anything)
}

func TestServer_RecoversFromPanics(t *testing.T) {
	ts := startServer(t)
	ts.menu.On("ListCategories", mock.Anything).Run(func(mock.Arguments) { panic("boom") }).Once()

	_, err := ts.menuClient.ListCategories(context.Background(), &menuv1.ListCategoriesRequest{})

	st := requireCode(t, err, codes.Internal)
	assert.Equal(t, "internal error", st.Message())
}

func TestServer_ListReservationsMapsQuery(t *testing.T) {
	ts := startServer(t)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ts.reservation.On("List", mock.Anything, service.ListReservationsQuery{
		Status: domain.StatusPending, From: &from, Page: 2, PageSize: 5,
	}).Return(domain.ReservationPage{
		Items: []domain.Reservation{{ID: 9, Status: domain.StatusPending, ReservedAt: from}},
		Total: 6,
	}, nil).Once()

	resp, err := ts.reservationClient.ListReservations(ts.adminContext(t), &reservationv1.ListReservationsRequest{
		Status:   reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING,
		From:     timestamppb.New(from),
		Page:     2,
		PageSize: 5,
	})

	require.NoError(t, err)
	assert.Equal(t, int64(6), resp.GetTotal())
	require.Len(t, resp.GetReservations(), 1)
	assert.Equal(t, reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING, resp.GetReservations()[0].GetStatus())
}

func TestServer_HealthCheckIsPublic(t *testing.T) {
	ts := startServer(t)

	resp, err := ts.healthClient.Check(context.Background(), &healthpb.HealthCheckRequest{})

	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}
