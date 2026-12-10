package grpctransport_test

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
)

func typed[T any](args mock.Arguments, i int) T {
	v, _ := args.Get(i).(T)
	return v
}

type menuServiceMock struct{ mock.Mock }

func (m *menuServiceMock) GetMenu(ctx context.Context) ([]domain.MenuSection, error) {
	args := m.Called(ctx)
	return typed[[]domain.MenuSection](args, 0), args.Error(1)
}

func (m *menuServiceMock) ListCategories(ctx context.Context) ([]domain.Category, error) {
	args := m.Called(ctx)
	return typed[[]domain.Category](args, 0), args.Error(1)
}

func (m *menuServiceMock) ListDishes(ctx context.Context, categoryID *int64) ([]domain.Dish, error) {
	args := m.Called(ctx, categoryID)
	return typed[[]domain.Dish](args, 0), args.Error(1)
}

func (m *menuServiceMock) GetDish(ctx context.Context, id int64) (domain.Dish, error) {
	args := m.Called(ctx, id)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuServiceMock) CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error) {
	args := m.Called(ctx, in)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuServiceMock) UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error) {
	args := m.Called(ctx, id, in)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuServiceMock) DeleteDish(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

func (m *menuServiceMock) CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error) {
	args := m.Called(ctx, in)
	return typed[domain.Category](args, 0), args.Error(1)
}

func (m *menuServiceMock) UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error) {
	args := m.Called(ctx, id, in)
	return typed[domain.Category](args, 0), args.Error(1)
}

func (m *menuServiceMock) DeleteCategory(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type reservationServiceMock struct{ mock.Mock }

func (m *reservationServiceMock) Create(ctx context.Context, in domain.CreateReservationInput) (domain.Reservation, error) {
	args := m.Called(ctx, in)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

func (m *reservationServiceMock) Get(ctx context.Context, id int64) (domain.Reservation, error) {
	args := m.Called(ctx, id)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

func (m *reservationServiceMock) List(ctx context.Context, q service.ListReservationsQuery) (domain.ReservationPage, error) {
	args := m.Called(ctx, q)
	return typed[domain.ReservationPage](args, 0), args.Error(1)
}

func (m *reservationServiceMock) UpdateStatus(ctx context.Context, id int64, next domain.ReservationStatus) (domain.Reservation, error) {
	args := m.Called(ctx, id, next)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

type authServiceMock struct{ mock.Mock }

func (m *authServiceMock) Login(ctx context.Context, username, password string) (service.Token, error) {
	args := m.Called(ctx, username, password)
	return typed[service.Token](args, 0), args.Error(1)
}
