package router_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aevuum/lunico/backend/api-gateway/internal/auth"
	"github.com/aevuum/lunico/backend/api-gateway/internal/handler"
	"github.com/aevuum/lunico/backend/api-gateway/internal/router"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

const (
	testSecret    = "gateway-test-secret-gateway-test"
	allowedOrigin = "http://localhost:5173"
)

type gateway struct {
	app         *fiber.App
	menu        *menuClientMock
	reservation *reservationClientMock
	auth        *authClientMock
	health      *healthCheckerMock
}

func newGateway(t *testing.T) *gateway {
	t.Helper()
	g := &gateway{
		menu:        &menuClientMock{},
		reservation: &reservationClientMock{},
		auth:        &authClientMock{},
		health:      &healthCheckerMock{},
	}
	g.app = router.New(
		router.Config{CORSAllowOrigins: []string{allowedOrigin}, LoginRateLimit: 3},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		handler.New(g.menu, g.reservation, g.auth, time.Second),
		auth.NewVerifier(testSecret),
		g.health,
	)
	t.Cleanup(func() {
		g.menu.AssertExpectations(t)
		g.reservation.AssertExpectations(t)
		g.auth.AssertExpectations(t)
		g.health.AssertExpectations(t)
	})
	return g
}

type response struct {
	status int
	header http.Header
	body   map[string]any
}

func (g *gateway) do(t *testing.T, method, path, body string, headers ...string) response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := g.app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	out := response{status: resp.StatusCode, header: resp.Header}
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &out.body), string(raw))
	}
	return out
}

func signToken(t *testing.T, mutate func(*auth.Claims)) string {
	t.Helper()
	claims := auth.Claims{
		Role: auth.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "admin",
			Issuer:    auth.Issuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	if mutate != nil {
		mutate(&claims)
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	require.NoError(t, err)
	return token
}

func bearer(t *testing.T) []string {
	return []string{"Authorization", "Bearer " + signToken(t, nil)}
}

func grpcValidationError(field, description string) error {
	st, _ := status.New(codes.InvalidArgument, "validation failed").WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field, Description: description}},
	})
	return st.Err()
}

func TestGetMenu(t *testing.T) {
	g := newGateway(t)
	g.menu.On("GetMenu", mock.Anything, mock.Anything).Return(&menuv1.GetMenuResponse{
		Sections: []*menuv1.MenuSection{{
			Category: &menuv1.Category{Id: 1, Slug: "tapas", Name: "Tapas"},
			Dishes:   []*menuv1.Dish{{Id: 5, CategoryId: 1, Name: "Croquetas", Price: 4500, IsAvailable: true}},
		}},
	}, nil).Once()

	resp := g.do(t, http.MethodGet, "/api/menu", "")

	require.Equal(t, http.StatusOK, resp.status)
	assert.Equal(t, "public, max-age=60", resp.header.Get("Cache-Control"))
	sections := resp.body["sections"].([]any)
	require.Len(t, sections, 1)
	section := sections[0].(map[string]any)
	assert.Equal(t, "tapas", section["category"].(map[string]any)["slug"])
	dish := section["dishes"].([]any)[0].(map[string]any)
	assert.Equal(t, "Croquetas", dish["name"])
	assert.EqualValues(t, 4500, dish["price"])
}

func TestAdminRoutesRequireValidToken(t *testing.T) {
	g := newGateway(t)
	cases := map[string][]string{
		"no header":     nil,
		"wrong scheme":  {"Authorization", "Basic YWRtaW46YWRtaW4="},
		"garbage token": {"Authorization", "Bearer garbage"},
		"expired": {"Authorization", "Bearer " + signToken(t, func(c *auth.Claims) {
			c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
		})},
		"wrong role": {"Authorization", "Bearer " + signToken(t, func(c *auth.Claims) { c.Role = "guest" })},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			resp := g.do(t, http.MethodGet, "/api/admin/dishes", "", headers...)
			assert.Equal(t, http.StatusUnauthorized, resp.status)
			assert.NotEmpty(t, resp.body["error"])
		})
	}
}

func TestAdminListDishesForwardsTokenAndFilter(t *testing.T) {
	g := newGateway(t)
	headers := bearer(t)
	categoryID := int64(2)
	forwardsAuth := mock.MatchedBy(func(ctx context.Context) bool {
		md, ok := metadata.FromOutgoingContext(ctx)
		return ok && len(md.Get("authorization")) == 1 && md.Get("authorization")[0] == headers[1] &&
			len(md.Get("x-request-id")) == 1
	})
	g.menu.On("ListDishes", forwardsAuth, protoEq(&menuv1.ListDishesRequest{CategoryId: &categoryID})).
		Return(&menuv1.ListDishesResponse{Dishes: []*menuv1.Dish{{Id: 1, CategoryId: 2, Name: "Flan"}}}, nil).Once()

	resp := g.do(t, http.MethodGet, "/api/admin/dishes?category_id=2", "", headers...)

	require.Equal(t, http.StatusOK, resp.status)
	assert.Len(t, resp.body["dishes"], 1)

	bad := g.do(t, http.MethodGet, "/api/admin/dishes?category_id=abc", "", headers...)
	assert.Equal(t, http.StatusBadRequest, bad.status)
	assert.Contains(t, bad.body["fields"], "category_id")
}

func TestAdminMe(t *testing.T) {
	g := newGateway(t)

	resp := g.do(t, http.MethodGet, "/api/admin/me", "", bearer(t)...)

	require.Equal(t, http.StatusOK, resp.status)
	assert.Equal(t, "admin", resp.body["username"])
}

func TestCreateReservation(t *testing.T) {
	reservedAt := time.Date(2026, 12, 12, 15, 30, 0, 0, time.UTC)

	t.Run("created", func(t *testing.T) {
		g := newGateway(t)
		g.reservation.On("CreateReservation", mock.Anything, protoEq(&reservationv1.CreateReservationRequest{
			GuestName: "Nikita", Phone: "+971501234567", ReservedAt: timestamppb.New(reservedAt), GuestsCount: 4, Comment: "Terrace",
		})).Return(&reservationv1.Reservation{
			Id: 1, GuestName: "Nikita", Phone: "+971501234567", ReservedAt: timestamppb.New(reservedAt),
			GuestsCount: 4, Comment: "Terrace", Status: reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING,
		}, nil).Once()

		resp := g.do(t, http.MethodPost, "/api/reservations",
			`{"guest_name":"Nikita","phone":"+971501234567","reserved_at":"2026-12-12T19:30:00+04:00","guests_count":4,"comment":"Terrace"}`)

		require.Equal(t, http.StatusCreated, resp.status)
		assert.Equal(t, "pending", resp.body["status"])
		assert.Equal(t, "2026-12-12T15:30:00Z", resp.body["reserved_at"])
	})

	t.Run("malformed json", func(t *testing.T) {
		g := newGateway(t)
		resp := g.do(t, http.MethodPost, "/api/reservations", `{"guest_name":`)
		assert.Equal(t, http.StatusBadRequest, resp.status)
	})

	t.Run("invalid timestamp", func(t *testing.T) {
		g := newGateway(t)
		resp := g.do(t, http.MethodPost, "/api/reservations", `{"guest_name":"Nikita","reserved_at":"tomorrow"}`)
		assert.Equal(t, http.StatusBadRequest, resp.status)
		assert.Contains(t, resp.body["fields"], "reserved_at")
	})

	t.Run("field violations from core", func(t *testing.T) {
		g := newGateway(t)
		g.reservation.On("CreateReservation", mock.Anything, mock.Anything).
			Return(nil, grpcValidationError("guests_count", "must be between 1 and 10")).Once()

		resp := g.do(t, http.MethodPost, "/api/reservations", `{"guest_name":"Big party","guests_count":40}`)

		require.Equal(t, http.StatusBadRequest, resp.status)
		assert.Equal(t, "validation failed", resp.body["error"])
		assert.Equal(t, map[string]any{"guests_count": "must be between 1 and 10"}, resp.body["fields"])
	})
}

func TestUpdateReservationStatus(t *testing.T) {
	g := newGateway(t)
	headers := bearer(t)

	g.reservation.On("UpdateReservationStatus", mock.Anything, protoEq(&reservationv1.UpdateReservationStatusRequest{
		Id: 3, Status: reservationv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED,
	})).Return(&reservationv1.Reservation{Id: 3, Status: reservationv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED}, nil).Once()
	ok := g.do(t, http.MethodPatch, "/api/admin/reservations/3/status", `{"status":"Confirmed"}`, headers...)
	require.Equal(t, http.StatusOK, ok.status)
	assert.Equal(t, "confirmed", ok.body["status"])

	g.reservation.On("UpdateReservationStatus", mock.Anything, protoEq(&reservationv1.UpdateReservationStatusRequest{
		Id: 4, Status: reservationv1.ReservationStatus_RESERVATION_STATUS_COMPLETED,
	})).Return(nil, status.Error(codes.FailedPrecondition, "invalid status transition: pending -> completed")).Once()
	conflict := g.do(t, http.MethodPatch, "/api/admin/reservations/4/status", `{"status":"completed"}`, headers...)
	assert.Equal(t, http.StatusConflict, conflict.status)
	assert.Contains(t, conflict.body["error"], "invalid status transition")

	unknown := g.do(t, http.MethodPatch, "/api/admin/reservations/4/status", `{"status":"archived"}`, headers...)
	assert.Equal(t, http.StatusBadRequest, unknown.status)

	badID := g.do(t, http.MethodPatch, "/api/admin/reservations/zero/status", `{"status":"confirmed"}`, headers...)
	assert.Equal(t, http.StatusBadRequest, badID.status)
}

func TestListReservations(t *testing.T) {
	g := newGateway(t)
	headers := bearer(t)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	g.reservation.On("ListReservations", mock.Anything, protoEq(&reservationv1.ListReservationsRequest{
		Status: reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING, From: timestamppb.New(from), Page: 2, PageSize: 5,
	})).Return(&reservationv1.ListReservationsResponse{
		Reservations: []*reservationv1.Reservation{{Id: 6, Status: reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING}},
		Total:        6,
	}, nil).Once()

	resp := g.do(t, http.MethodGet, "/api/admin/reservations?status=pending&from=2026-12-01T00:00:00Z&page=2&page_size=5", "", headers...)

	require.Equal(t, http.StatusOK, resp.status)
	assert.EqualValues(t, 6, resp.body["total"])
	assert.EqualValues(t, 2, resp.body["page"])
	assert.EqualValues(t, 5, resp.body["page_size"])
	assert.Len(t, resp.body["items"], 1)

	for _, query := range []string{"page_size=500", "page=0", "status=archived", "from=yesterday"} {
		bad := g.do(t, http.MethodGet, "/api/admin/reservations?"+query, "", headers...)
		assert.Equal(t, http.StatusBadRequest, bad.status, query)
	}
}

func TestUpstreamErrorsAreMapped(t *testing.T) {
	cases := []struct {
		err     error
		status  int
		message string
	}{
		{status.Error(codes.NotFound, "not found"), http.StatusNotFound, "not found"},
		{status.Error(codes.Unavailable, "connection refused"), http.StatusServiceUnavailable, "service temporarily unavailable"},
		{status.Error(codes.DeadlineExceeded, "deadline"), http.StatusGatewayTimeout, "upstream timeout"},
		{status.Error(codes.Internal, "pq: relation does not exist"), http.StatusInternalServerError, "internal server error"},
		{errors.New("plain error"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tc := range cases {
		t.Run(tc.message, func(t *testing.T) {
			g := newGateway(t)
			g.menu.On("GetDish", mock.Anything, protoEq(&menuv1.GetDishRequest{Id: 9})).Return(nil, tc.err).Once()

			resp := g.do(t, http.MethodGet, "/api/admin/dishes/9", "", bearer(t)...)

			assert.Equal(t, tc.status, resp.status)
			assert.Equal(t, tc.message, resp.body["error"])
		})
	}
}

func TestDishMutations(t *testing.T) {
	g := newGateway(t)
	headers := bearer(t)

	g.menu.On("CreateDish", mock.Anything, protoEq(&menuv1.CreateDishRequest{Dish: &menuv1.DishInput{
		CategoryId: 2, Name: "Flan", Price: 4200, IsAvailable: true,
	}})).Return(&menuv1.Dish{Id: 30, CategoryId: 2, Name: "Flan", Price: 4200, IsAvailable: true}, nil).Once()
	created := g.do(t, http.MethodPost, "/api/admin/dishes", `{"category_id":2,"name":"Flan","price":4200}`, headers...)
	require.Equal(t, http.StatusCreated, created.status)
	assert.Equal(t, true, created.body["is_available"], "is_available defaults to true")

	g.menu.On("UpdateDish", mock.Anything, protoEq(&menuv1.UpdateDishRequest{Id: 30, Dish: &menuv1.DishInput{
		CategoryId: 2, Name: "Flan", Price: 4500, IsAvailable: false,
	}})).Return(&menuv1.Dish{Id: 30, Price: 4500}, nil).Once()
	updated := g.do(t, http.MethodPut, "/api/admin/dishes/30", `{"category_id":2,"name":"Flan","price":4500,"is_available":false}`, headers...)
	require.Equal(t, http.StatusOK, updated.status)

	g.menu.On("DeleteDish", mock.Anything, protoEq(&menuv1.DeleteDishRequest{Id: 30})).Return(&emptypb.Empty{}, nil).Once()
	deleted := g.do(t, http.MethodDelete, "/api/admin/dishes/30", "", headers...)
	assert.Equal(t, http.StatusNoContent, deleted.status)

	g.menu.On("DeleteCategory", mock.Anything, protoEq(&menuv1.DeleteCategoryRequest{Id: 2})).
		Return(nil, status.Error(codes.FailedPrecondition, "category still has dishes")).Once()
	conflict := g.do(t, http.MethodDelete, "/api/admin/categories/2", "", headers...)
	assert.Equal(t, http.StatusConflict, conflict.status)
}

func TestLogin(t *testing.T) {
	g := newGateway(t)
	expiresAt := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	g.auth.On("Login", mock.Anything, protoEq(&authv1.LoginRequest{Username: "admin", Password: "secret"})).
		Return(&authv1.LoginResponse{AccessToken: "jwt", ExpiresAt: timestamppb.New(expiresAt)}, nil).Once()
	g.auth.On("Login", mock.Anything, protoEq(&authv1.LoginRequest{Username: "admin", Password: "wrong"})).
		Return(nil, status.Error(codes.Unauthenticated, "invalid username or password")).Twice()

	ok := g.do(t, http.MethodPost, "/api/auth/login", `{"username":"admin","password":"secret"}`)
	require.Equal(t, http.StatusOK, ok.status)
	assert.Equal(t, "jwt", ok.body["access_token"])
	assert.Equal(t, "Bearer", ok.body["token_type"])
	assert.Equal(t, "2026-12-11T12:00:00Z", ok.body["expires_at"])

	for range 2 {
		denied := g.do(t, http.MethodPost, "/api/auth/login", `{"username":"admin","password":"wrong"}`)
		assert.Equal(t, http.StatusUnauthorized, denied.status)
	}

	limited := g.do(t, http.MethodPost, "/api/auth/login", `{"username":"admin","password":"wrong"}`)
	assert.Equal(t, http.StatusTooManyRequests, limited.status)
}

func TestHealthEndpoints(t *testing.T) {
	g := newGateway(t)

	live := g.do(t, http.MethodGet, "/healthz", "")
	assert.Equal(t, http.StatusOK, live.status)

	g.health.On("Check", mock.Anything).Return(healthpb.HealthCheckResponse_SERVING, nil).Once()
	ready := g.do(t, http.MethodGet, "/readyz", "")
	assert.Equal(t, http.StatusOK, ready.status)

	g.health.On("Check", mock.Anything).Return(healthpb.HealthCheckResponse_UNKNOWN, errors.New("connection refused")).Once()
	notReady := g.do(t, http.MethodGet, "/readyz", "")
	assert.Equal(t, http.StatusServiceUnavailable, notReady.status)
}

func TestCORS(t *testing.T) {
	g := newGateway(t)

	allowed := g.do(t, http.MethodOptions, "/api/reservations", "",
		"Origin", allowedOrigin, "Access-Control-Request-Method", http.MethodPost)
	assert.Equal(t, allowedOrigin, allowed.header.Get("Access-Control-Allow-Origin"))

	denied := g.do(t, http.MethodOptions, "/api/reservations", "",
		"Origin", "https://evil.example", "Access-Control-Request-Method", http.MethodPost)
	assert.Empty(t, denied.header.Get("Access-Control-Allow-Origin"))
}
