package grpctransport

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

func categoryToProto(c domain.Category) *menuv1.Category {
	return &menuv1.Category{
		Id:        c.ID,
		Slug:      c.Slug,
		Name:      c.Name,
		SortOrder: c.SortOrder,
	}
}

func categoriesToProto(categories []domain.Category) []*menuv1.Category {
	out := make([]*menuv1.Category, 0, len(categories))
	for _, c := range categories {
		out = append(out, categoryToProto(c))
	}
	return out
}

func dishToProto(d domain.Dish) *menuv1.Dish {
	return &menuv1.Dish{
		Id:          d.ID,
		CategoryId:  d.CategoryID,
		Name:        d.Name,
		Description: d.Description,
		Price:       d.Price,
		ImageUrl:    d.ImageURL,
		IsAvailable: d.IsAvailable,
		SortOrder:   d.SortOrder,
		CreatedAt:   timestamppb.New(d.CreatedAt),
		UpdatedAt:   timestamppb.New(d.UpdatedAt),
	}
}

func dishesToProto(dishes []domain.Dish) []*menuv1.Dish {
	out := make([]*menuv1.Dish, 0, len(dishes))
	for _, d := range dishes {
		out = append(out, dishToProto(d))
	}
	return out
}

func dishInputFromProto(in *menuv1.DishInput) domain.DishInput {
	return domain.DishInput{
		CategoryID:  in.GetCategoryId(),
		Name:        in.GetName(),
		Description: in.GetDescription(),
		Price:       in.GetPrice(),
		ImageURL:    in.GetImageUrl(),
		IsAvailable: in.GetIsAvailable(),
		SortOrder:   in.GetSortOrder(),
	}
}

func categoryInputFromProto(in *menuv1.CategoryInput) domain.CategoryInput {
	return domain.CategoryInput{
		Slug:      in.GetSlug(),
		Name:      in.GetName(),
		SortOrder: in.GetSortOrder(),
	}
}

var statusesToProto = map[domain.ReservationStatus]reservationv1.ReservationStatus{
	domain.StatusPending:   reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING,
	domain.StatusConfirmed: reservationv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED,
	domain.StatusCancelled: reservationv1.ReservationStatus_RESERVATION_STATUS_CANCELLED,
	domain.StatusCompleted: reservationv1.ReservationStatus_RESERVATION_STATUS_COMPLETED,
}

var statusesFromProto = map[reservationv1.ReservationStatus]domain.ReservationStatus{
	reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING:   domain.StatusPending,
	reservationv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED: domain.StatusConfirmed,
	reservationv1.ReservationStatus_RESERVATION_STATUS_CANCELLED: domain.StatusCancelled,
	reservationv1.ReservationStatus_RESERVATION_STATUS_COMPLETED: domain.StatusCompleted,
}

func statusFromProto(s reservationv1.ReservationStatus) domain.ReservationStatus {
	if s == reservationv1.ReservationStatus_RESERVATION_STATUS_UNSPECIFIED {
		return ""
	}
	if status, ok := statusesFromProto[s]; ok {
		return status
	}
	return domain.ReservationStatus(s.String())
}

func reservationToProto(r domain.Reservation) *reservationv1.Reservation {
	return &reservationv1.Reservation{
		Id:          r.ID,
		GuestName:   r.GuestName,
		Phone:       r.Phone,
		ReservedAt:  timestamppb.New(r.ReservedAt),
		GuestsCount: r.GuestsCount,
		Comment:     r.Comment,
		Status:      statusesToProto[r.Status],
		CreatedAt:   timestamppb.New(r.CreatedAt),
		UpdatedAt:   timestamppb.New(r.UpdatedAt),
	}
}

func timeFromProto(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}

func timePtrFromProto(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime()
	return &t
}
