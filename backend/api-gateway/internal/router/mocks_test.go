package router_test

import (
	"context"

	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

func typed[T any](args mock.Arguments, i int) T {
	v, _ := args.Get(i).(T)
	return v
}

func protoEq[T proto.Message](want T) any {
	return mock.MatchedBy(func(got T) bool { return proto.Equal(got, want) })
}

type menuClientMock struct{ mock.Mock }

func (m *menuClientMock) GetMenu(ctx context.Context, in *menuv1.GetMenuRequest, _ ...grpc.CallOption) (*menuv1.GetMenuResponse, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.GetMenuResponse](args, 0), args.Error(1)
}

func (m *menuClientMock) ListCategories(ctx context.Context, in *menuv1.ListCategoriesRequest, _ ...grpc.CallOption) (*menuv1.ListCategoriesResponse, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.ListCategoriesResponse](args, 0), args.Error(1)
}

func (m *menuClientMock) ListDishes(ctx context.Context, in *menuv1.ListDishesRequest, _ ...grpc.CallOption) (*menuv1.ListDishesResponse, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.ListDishesResponse](args, 0), args.Error(1)
}

func (m *menuClientMock) GetDish(ctx context.Context, in *menuv1.GetDishRequest, _ ...grpc.CallOption) (*menuv1.Dish, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.Dish](args, 0), args.Error(1)
}

func (m *menuClientMock) CreateDish(ctx context.Context, in *menuv1.CreateDishRequest, _ ...grpc.CallOption) (*menuv1.Dish, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.Dish](args, 0), args.Error(1)
}

func (m *menuClientMock) UpdateDish(ctx context.Context, in *menuv1.UpdateDishRequest, _ ...grpc.CallOption) (*menuv1.Dish, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.Dish](args, 0), args.Error(1)
}

func (m *menuClientMock) DeleteDish(ctx context.Context, in *menuv1.DeleteDishRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	args := m.Called(ctx, in)
	return typed[*emptypb.Empty](args, 0), args.Error(1)
}

func (m *menuClientMock) CreateCategory(ctx context.Context, in *menuv1.CreateCategoryRequest, _ ...grpc.CallOption) (*menuv1.Category, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.Category](args, 0), args.Error(1)
}

func (m *menuClientMock) UpdateCategory(ctx context.Context, in *menuv1.UpdateCategoryRequest, _ ...grpc.CallOption) (*menuv1.Category, error) {
	args := m.Called(ctx, in)
	return typed[*menuv1.Category](args, 0), args.Error(1)
}

func (m *menuClientMock) DeleteCategory(ctx context.Context, in *menuv1.DeleteCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	args := m.Called(ctx, in)
	return typed[*emptypb.Empty](args, 0), args.Error(1)
}

type reservationClientMock struct{ mock.Mock }

func (m *reservationClientMock) CreateReservation(ctx context.Context, in *reservationv1.CreateReservationRequest, _ ...grpc.CallOption) (*reservationv1.Reservation, error) {
	args := m.Called(ctx, in)
	return typed[*reservationv1.Reservation](args, 0), args.Error(1)
}

func (m *reservationClientMock) GetReservation(ctx context.Context, in *reservationv1.GetReservationRequest, _ ...grpc.CallOption) (*reservationv1.Reservation, error) {
	args := m.Called(ctx, in)
	return typed[*reservationv1.Reservation](args, 0), args.Error(1)
}

func (m *reservationClientMock) ListReservations(ctx context.Context, in *reservationv1.ListReservationsRequest, _ ...grpc.CallOption) (*reservationv1.ListReservationsResponse, error) {
	args := m.Called(ctx, in)
	return typed[*reservationv1.ListReservationsResponse](args, 0), args.Error(1)
}

func (m *reservationClientMock) UpdateReservationStatus(ctx context.Context, in *reservationv1.UpdateReservationStatusRequest, _ ...grpc.CallOption) (*reservationv1.Reservation, error) {
	args := m.Called(ctx, in)
	return typed[*reservationv1.Reservation](args, 0), args.Error(1)
}

type authClientMock struct{ mock.Mock }

func (m *authClientMock) Login(ctx context.Context, in *authv1.LoginRequest, _ ...grpc.CallOption) (*authv1.LoginResponse, error) {
	args := m.Called(ctx, in)
	return typed[*authv1.LoginResponse](args, 0), args.Error(1)
}

type healthCheckerMock struct{ mock.Mock }

func (m *healthCheckerMock) Check(ctx context.Context) (healthpb.HealthCheckResponse_ServingStatus, error) {
	args := m.Called(ctx)
	return typed[healthpb.HealthCheckResponse_ServingStatus](args, 0), args.Error(1)
}
