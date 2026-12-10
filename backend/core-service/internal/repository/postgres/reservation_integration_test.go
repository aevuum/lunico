//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
)

func TestReservationRepository(t *testing.T) {
	ctx := context.Background()
	_, err := pool.Exec(ctx, "TRUNCATE reservations RESTART IDENTITY")
	require.NoError(t, err)
	repo := postgres.NewReservationRepository(pool)

	base := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	newReservation := func(name string, at time.Time, status domain.ReservationStatus) domain.Reservation {
		created, err := repo.Create(ctx, domain.Reservation{
			GuestName:   name,
			Phone:       "+971501234567",
			ReservedAt:  at,
			GuestsCount: 2,
			Comment:     "integration",
			Status:      status,
		})
		require.NoError(t, err)
		return created
	}

	late := newReservation("Late", base.Add(4*time.Hour), domain.StatusPending)
	early := newReservation("Early", base, domain.StatusPending)
	nextDay := newReservation("Next day", base.Add(24*time.Hour), domain.StatusCancelled)

	t.Run("get", func(t *testing.T) {
		got, err := repo.Get(ctx, early.ID)
		require.NoError(t, err)
		assert.Equal(t, "Early", got.GuestName)
		assert.True(t, base.Equal(got.ReservedAt))
		assert.Equal(t, domain.StatusPending, got.Status)

		_, err = repo.Get(ctx, 999999)
		require.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("list orders by reserved_at", func(t *testing.T) {
		page, err := repo.List(ctx, domain.ReservationFilter{Limit: 10})
		require.NoError(t, err)
		assert.Equal(t, int64(3), page.Total)
		require.Len(t, page.Items, 3)
		assert.Equal(t, []int64{early.ID, late.ID, nextDay.ID},
			[]int64{page.Items[0].ID, page.Items[1].ID, page.Items[2].ID})
	})

	t.Run("list filters by status and range", func(t *testing.T) {
		page, err := repo.List(ctx, domain.ReservationFilter{Status: domain.StatusPending, Limit: 10})
		require.NoError(t, err)
		assert.Equal(t, int64(2), page.Total)

		from := base.Add(time.Hour)
		to := base.Add(24 * time.Hour)
		page, err = repo.List(ctx, domain.ReservationFilter{From: &from, To: &to, Limit: 10})
		require.NoError(t, err)
		require.Len(t, page.Items, 1)
		assert.Equal(t, late.ID, page.Items[0].ID)
	})

	t.Run("list paginates with total", func(t *testing.T) {
		page, err := repo.List(ctx, domain.ReservationFilter{Limit: 1, Offset: 1})
		require.NoError(t, err)
		assert.Equal(t, int64(3), page.Total)
		require.Len(t, page.Items, 1)
		assert.Equal(t, late.ID, page.Items[0].ID)

		page, err = repo.List(ctx, domain.ReservationFilter{Limit: 10, Offset: 30})
		require.NoError(t, err)
		assert.Equal(t, int64(3), page.Total)
		assert.Empty(t, page.Items)
	})

	t.Run("update status is conditional", func(t *testing.T) {
		updated, err := repo.UpdateStatus(ctx, early.ID, domain.StatusPending, domain.StatusConfirmed)
		require.NoError(t, err)
		assert.Equal(t, domain.StatusConfirmed, updated.Status)
		assert.True(t, updated.UpdatedAt.After(updated.CreatedAt) || updated.UpdatedAt.Equal(updated.CreatedAt))

		_, err = repo.UpdateStatus(ctx, early.ID, domain.StatusPending, domain.StatusCancelled)
		require.ErrorIs(t, err, domain.ErrInvalidStatusTransition)

		got, err := repo.Get(ctx, early.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.StatusConfirmed, got.Status)
	})
}

func TestAdminRepository(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewAdminRepository(pool)

	_, err := repo.GetByUsername(ctx, "manager")
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, repo.Upsert(ctx, "manager", "hash-1"))
	admin, err := repo.GetByUsername(ctx, "manager")
	require.NoError(t, err)
	assert.Equal(t, "hash-1", admin.PasswordHash)

	require.NoError(t, repo.Upsert(ctx, "manager", "hash-2"))
	admin, err = repo.GetByUsername(ctx, "manager")
	require.NoError(t, err)
	assert.Equal(t, "hash-2", admin.PasswordHash)
}
