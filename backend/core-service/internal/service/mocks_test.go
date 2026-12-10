package service_test

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

func typed[T any](args mock.Arguments, i int) T {
	v, _ := args.Get(i).(T)
	return v
}

type menuRepoMock struct{ mock.Mock }

func (m *menuRepoMock) ListCategories(ctx context.Context) ([]domain.Category, error) {
	args := m.Called(ctx)
	return typed[[]domain.Category](args, 0), args.Error(1)
}

func (m *menuRepoMock) CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error) {
	args := m.Called(ctx, in)
	return typed[domain.Category](args, 0), args.Error(1)
}

func (m *menuRepoMock) UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error) {
	args := m.Called(ctx, id, in)
	return typed[domain.Category](args, 0), args.Error(1)
}

func (m *menuRepoMock) DeleteCategory(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

func (m *menuRepoMock) ListDishes(ctx context.Context, filter domain.DishFilter) ([]domain.Dish, error) {
	args := m.Called(ctx, filter)
	return typed[[]domain.Dish](args, 0), args.Error(1)
}

func (m *menuRepoMock) GetDish(ctx context.Context, id int64) (domain.Dish, error) {
	args := m.Called(ctx, id)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuRepoMock) CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error) {
	args := m.Called(ctx, in)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuRepoMock) UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error) {
	args := m.Called(ctx, id, in)
	return typed[domain.Dish](args, 0), args.Error(1)
}

func (m *menuRepoMock) DeleteDish(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type menuCacheMock struct{ mock.Mock }

func (m *menuCacheMock) Get(ctx context.Context) ([]domain.MenuSection, bool, error) {
	args := m.Called(ctx)
	return typed[[]domain.MenuSection](args, 0), args.Bool(1), args.Error(2)
}

func (m *menuCacheMock) Set(ctx context.Context, sections []domain.MenuSection) error {
	return m.Called(ctx, sections).Error(0)
}

func (m *menuCacheMock) Invalidate(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}

type reservationRepoMock struct{ mock.Mock }

func (m *reservationRepoMock) Create(ctx context.Context, r domain.Reservation) (domain.Reservation, error) {
	args := m.Called(ctx, r)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

func (m *reservationRepoMock) Get(ctx context.Context, id int64) (domain.Reservation, error) {
	args := m.Called(ctx, id)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

func (m *reservationRepoMock) List(ctx context.Context, filter domain.ReservationFilter) (domain.ReservationPage, error) {
	args := m.Called(ctx, filter)
	return typed[domain.ReservationPage](args, 0), args.Error(1)
}

func (m *reservationRepoMock) UpdateStatus(ctx context.Context, id int64, from, to domain.ReservationStatus) (domain.Reservation, error) {
	args := m.Called(ctx, id, from, to)
	return typed[domain.Reservation](args, 0), args.Error(1)
}

type adminRepoMock struct{ mock.Mock }

func (m *adminRepoMock) GetByUsername(ctx context.Context, username string) (domain.Admin, error) {
	args := m.Called(ctx, username)
	return typed[domain.Admin](args, 0), args.Error(1)
}

func (m *adminRepoMock) Upsert(ctx context.Context, username, passwordHash string) error {
	return m.Called(ctx, username, passwordHash).Error(0)
}

type hasherMock struct{ mock.Mock }

func (m *hasherMock) Hash(password string) (string, error) {
	args := m.Called(password)
	return args.String(0), args.Error(1)
}

func (m *hasherMock) Compare(hash, password string) error {
	return m.Called(hash, password).Error(0)
}

type tokenIssuerMock struct{ mock.Mock }

func (m *tokenIssuerMock) Issue(subject string) (string, time.Time, error) {
	args := m.Called(subject)
	return args.String(0), typed[time.Time](args, 1), args.Error(2)
}
