package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/auth"
	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
)

var dubai = mustLocation("Asia/Dubai")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

var fixedNow = time.Date(2026, 12, 10, 12, 0, 0, 0, dubai)

func newReservationService(t *testing.T) (*service.ReservationService, *reservationRepoMock) {
	t.Helper()
	repo := &reservationRepoMock{}
	t.Cleanup(func() { repo.AssertExpectations(t) })
	svc := service.NewReservationService(repo, service.DefaultReservationPolicy(dubai),
		func() time.Time { return fixedNow }, discardLogger())
	return svc, repo
}

func validReservationInput() domain.CreateReservationInput {
	return domain.CreateReservationInput{
		GuestName:   "Nikita",
		Phone:       "+971 50 (123) 45-67",
		ReservedAt:  time.Date(2026, 12, 12, 19, 30, 45, 0, dubai),
		GuestsCount: 4,
		Comment:     "  Window table, please  ",
	}
}

func TestReservationService_Create_NormalizesAndStoresPending(t *testing.T) {
	svc, repo := newReservationService(t)
	expected := domain.Reservation{
		GuestName:   "Nikita",
		Phone:       "+971501234567",
		ReservedAt:  time.Date(2026, 12, 12, 15, 30, 0, 0, time.UTC),
		GuestsCount: 4,
		Comment:     "Window table, please",
		Status:      domain.StatusPending,
	}
	stored := expected
	stored.ID = 1
	repo.On("Create", mock.Anything, expected).Return(stored, nil).Once()

	created, err := svc.Create(context.Background(), validReservationInput())

	require.NoError(t, err)
	assert.Equal(t, int64(1), created.ID)
	assert.Equal(t, domain.StatusPending, created.Status)
}

func TestReservationService_Create_Validation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domain.CreateReservationInput)
		field  string
	}{
		{"name too short", func(in *domain.CreateReservationInput) { in.GuestName = " N " }, "guest_name"},
		{"phone with letters", func(in *domain.CreateReservationInput) { in.Phone = "call me" }, "phone"},
		{"phone too short", func(in *domain.CreateReservationInput) { in.Phone = "12345" }, "phone"},
		{"no guests", func(in *domain.CreateReservationInput) { in.GuestsCount = 0 }, "guests_count"},
		{"too many guests", func(in *domain.CreateReservationInput) { in.GuestsCount = 11 }, "guests_count"},
		{"comment too long", func(in *domain.CreateReservationInput) {
			in.Comment = strings.Repeat("a", 501)
		}, "comment"},
		{"missing time", func(in *domain.CreateReservationInput) { in.ReservedAt = time.Time{} }, "reserved_at"},
		{"in the past", func(in *domain.CreateReservationInput) { in.ReservedAt = fixedNow.Add(-time.Hour) }, "reserved_at"},
		{"less than lead time", func(in *domain.CreateReservationInput) { in.ReservedAt = fixedNow.Add(10 * time.Minute) }, "reserved_at"},
		{"too far ahead", func(in *domain.CreateReservationInput) {
			in.ReservedAt = time.Date(2027, 2, 10, 19, 0, 0, 0, dubai)
		}, "reserved_at"},
		{"before opening", func(in *domain.CreateReservationInput) {
			in.ReservedAt = time.Date(2026, 12, 12, 11, 59, 0, 0, dubai)
		}, "reserved_at"},
		{"after last seating", func(in *domain.CreateReservationInput) {
			in.ReservedAt = time.Date(2026, 12, 12, 23, 15, 0, 0, dubai)
		}, "reserved_at"},
		{"after midnight", func(in *domain.CreateReservationInput) {
			in.ReservedAt = time.Date(2026, 12, 13, 1, 0, 0, 0, dubai)
		}, "reserved_at"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newReservationService(t)
			in := validReservationInput()
			tt.mutate(&in)

			_, err := svc.Create(context.Background(), in)

			requireFieldError(t, err, tt.field)
			repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		})
	}
}

func TestReservationService_Create_AcceptsOpeningHourBoundaries(t *testing.T) {
	for _, at := range []time.Time{
		time.Date(2026, 12, 12, 12, 0, 0, 0, dubai),
		time.Date(2026, 12, 12, 23, 0, 0, 0, dubai),
	} {
		t.Run(at.Format("15:04"), func(t *testing.T) {
			svc, repo := newReservationService(t)
			repo.On("Create", mock.Anything, mock.Anything).Return(domain.Reservation{ID: 1}, nil).Once()
			in := validReservationInput()
			in.ReservedAt = at

			_, err := svc.Create(context.Background(), in)

			require.NoError(t, err)
		})
	}
}

func TestReservationService_List_AppliesPagination(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0)
	tests := []struct {
		name     string
		query    service.ListReservationsQuery
		expected domain.ReservationFilter
	}{
		{
			name:     "defaults",
			query:    service.ListReservationsQuery{},
			expected: domain.ReservationFilter{Limit: service.DefaultPageSize, Offset: 0},
		},
		{
			name:  "third page with filters",
			query: service.ListReservationsQuery{Status: domain.StatusConfirmed, From: &from, To: &to, Page: 3, PageSize: 10},
			expected: domain.ReservationFilter{
				Status: domain.StatusConfirmed, From: &from, To: &to, Limit: 10, Offset: 20,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newReservationService(t)
			page := domain.ReservationPage{Items: []domain.Reservation{{ID: 1}}, Total: 21}
			repo.On("List", mock.Anything, tt.expected).Return(page, nil).Once()

			got, err := svc.List(context.Background(), tt.query)

			require.NoError(t, err)
			assert.Equal(t, page, got)
		})
	}
}

func TestReservationService_List_Validation(t *testing.T) {
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		query service.ListReservationsQuery
		field string
	}{
		{"unknown status", service.ListReservationsQuery{Status: "archived"}, "status"},
		{"negative page", service.ListReservationsQuery{Page: -1}, "page"},
		{"page size too large", service.ListReservationsQuery{PageSize: service.MaxPageSize + 1}, "page_size"},
		{"empty range", service.ListReservationsQuery{From: &from, To: &from}, "to"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newReservationService(t)

			_, err := svc.List(context.Background(), tt.query)

			requireFieldError(t, err, tt.field)
			repo.AssertNotCalled(t, "List", mock.Anything, mock.Anything)
		})
	}
}

func TestReservationService_UpdateStatus_AllowedTransition(t *testing.T) {
	svc, repo := newReservationService(t)
	ctx := auth.WithSubject(context.Background(), "admin")
	repo.On("Get", ctx, int64(5)).Return(domain.Reservation{ID: 5, Status: domain.StatusPending}, nil).Once()
	repo.On("UpdateStatus", ctx, int64(5), domain.StatusPending, domain.StatusConfirmed).
		Return(domain.Reservation{ID: 5, Status: domain.StatusConfirmed}, nil).Once()

	updated, err := svc.UpdateStatus(ctx, 5, domain.StatusConfirmed)

	require.NoError(t, err)
	assert.Equal(t, domain.StatusConfirmed, updated.Status)
}

func TestReservationService_UpdateStatus_RejectsForbiddenTransition(t *testing.T) {
	tests := []struct {
		from, to domain.ReservationStatus
	}{
		{domain.StatusPending, domain.StatusCompleted},
		{domain.StatusCancelled, domain.StatusConfirmed},
		{domain.StatusCompleted, domain.StatusCancelled},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			svc, repo := newReservationService(t)
			repo.On("Get", mock.Anything, int64(1)).Return(domain.Reservation{ID: 1, Status: tt.from}, nil).Once()

			_, err := svc.UpdateStatus(context.Background(), 1, tt.to)

			require.ErrorIs(t, err, domain.ErrInvalidStatusTransition)
			repo.AssertNotCalled(t, "UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestReservationService_UpdateStatus_SameStatusIsNoop(t *testing.T) {
	svc, repo := newReservationService(t)
	current := domain.Reservation{ID: 3, Status: domain.StatusConfirmed}
	repo.On("Get", mock.Anything, int64(3)).Return(current, nil).Once()

	got, err := svc.UpdateStatus(context.Background(), 3, domain.StatusConfirmed)

	require.NoError(t, err)
	assert.Equal(t, current, got)
	repo.AssertNotCalled(t, "UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestReservationService_UpdateStatus_PropagatesNotFound(t *testing.T) {
	svc, repo := newReservationService(t)
	repo.On("Get", mock.Anything, int64(99)).Return(domain.Reservation{}, domain.ErrNotFound).Once()

	_, err := svc.UpdateStatus(context.Background(), 99, domain.StatusCancelled)

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestReservationService_UpdateStatus_ValidatesInput(t *testing.T) {
	svc, repo := newReservationService(t)

	_, err := svc.UpdateStatus(context.Background(), 0, "archived")

	requireFieldError(t, err, "id")
	requireFieldError(t, err, "status")
	repo.AssertNotCalled(t, "Get", mock.Anything, mock.Anything)
}

func TestReservationService_Create_PropagatesRepositoryError(t *testing.T) {
	svc, repo := newReservationService(t)
	dbErr := errors.New("insert failed")
	repo.On("Create", mock.Anything, mock.Anything).Return(domain.Reservation{}, dbErr).Once()

	_, err := svc.Create(context.Background(), validReservationInput())

	require.ErrorIs(t, err, dbErr)
}
