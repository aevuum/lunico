package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

func TestReservationStatus_CanTransitionTo(t *testing.T) {
	all := []domain.ReservationStatus{
		domain.StatusPending, domain.StatusConfirmed, domain.StatusCancelled, domain.StatusCompleted,
	}
	allowed := map[domain.ReservationStatus][]domain.ReservationStatus{
		domain.StatusPending:   {domain.StatusConfirmed, domain.StatusCancelled},
		domain.StatusConfirmed: {domain.StatusCompleted, domain.StatusCancelled},
	}

	for _, from := range all {
		for _, to := range all {
			expected := false
			for _, a := range allowed[from] {
				expected = expected || a == to
			}
			assert.Equalf(t, expected, from.CanTransitionTo(to), "%s -> %s", from, to)
		}
	}
}

func TestReservationStatus_Valid(t *testing.T) {
	assert.True(t, domain.StatusPending.Valid())
	assert.True(t, domain.StatusCompleted.Valid())
	assert.False(t, domain.ReservationStatus("").Valid())
	assert.False(t, domain.ReservationStatus("archived").Valid())
}
