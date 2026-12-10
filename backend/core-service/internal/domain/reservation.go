package domain

import "time"

type ReservationStatus string

const (
	StatusPending   ReservationStatus = "pending"
	StatusConfirmed ReservationStatus = "confirmed"
	StatusCancelled ReservationStatus = "cancelled"
	StatusCompleted ReservationStatus = "completed"
)

var statusTransitions = map[ReservationStatus][]ReservationStatus{
	StatusPending:   {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusCompleted, StatusCancelled},
}

func (s ReservationStatus) Valid() bool {
	switch s {
	case StatusPending, StatusConfirmed, StatusCancelled, StatusCompleted:
		return true
	}
	return false
}

func (s ReservationStatus) CanTransitionTo(next ReservationStatus) bool {
	for _, allowed := range statusTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

type Reservation struct {
	ID          int64
	GuestName   string
	Phone       string
	ReservedAt  time.Time
	GuestsCount int32
	Comment     string
	Status      ReservationStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateReservationInput struct {
	GuestName   string
	Phone       string
	ReservedAt  time.Time
	GuestsCount int32
	Comment     string
}

type ReservationFilter struct {
	Status ReservationStatus
	From   *time.Time
	To     *time.Time
	Limit  int
	Offset int
}

type ReservationPage struct {
	Items []Reservation
	Total int64
}
