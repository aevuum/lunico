package grpctransport

import (
	"context"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

type ReservationService interface {
	Create(ctx context.Context, in domain.CreateReservationInput) (domain.Reservation, error)
	Get(ctx context.Context, id int64) (domain.Reservation, error)
	List(ctx context.Context, q service.ListReservationsQuery) (domain.ReservationPage, error)
	UpdateStatus(ctx context.Context, id int64, next domain.ReservationStatus) (domain.Reservation, error)
}

type ReservationHandler struct {
	reservationv1.UnimplementedReservationServiceServer
	svc ReservationService
}

func NewReservationHandler(svc ReservationService) *ReservationHandler {
	return &ReservationHandler{svc: svc}
}

func (h *ReservationHandler) CreateReservation(ctx context.Context, req *reservationv1.CreateReservationRequest) (*reservationv1.Reservation, error) {
	r, err := h.svc.Create(ctx, domain.CreateReservationInput{
		GuestName:   req.GetGuestName(),
		Phone:       req.GetPhone(),
		ReservedAt:  timeFromProto(req.GetReservedAt()),
		GuestsCount: req.GetGuestsCount(),
		Comment:     req.GetComment(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return reservationToProto(r), nil
}

func (h *ReservationHandler) GetReservation(ctx context.Context, req *reservationv1.GetReservationRequest) (*reservationv1.Reservation, error) {
	r, err := h.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return reservationToProto(r), nil
}

func (h *ReservationHandler) ListReservations(ctx context.Context, req *reservationv1.ListReservationsRequest) (*reservationv1.ListReservationsResponse, error) {
	page, err := h.svc.List(ctx, service.ListReservationsQuery{
		Status:   statusFromProto(req.GetStatus()),
		From:     timePtrFromProto(req.GetFrom()),
		To:       timePtrFromProto(req.GetTo()),
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &reservationv1.ListReservationsResponse{
		Reservations: make([]*reservationv1.Reservation, 0, len(page.Items)),
		Total:        page.Total,
	}
	for _, r := range page.Items {
		resp.Reservations = append(resp.Reservations, reservationToProto(r))
	}
	return resp, nil
}

func (h *ReservationHandler) UpdateReservationStatus(ctx context.Context, req *reservationv1.UpdateReservationStatusRequest) (*reservationv1.Reservation, error) {
	r, err := h.svc.UpdateStatus(ctx, req.GetId(), statusFromProto(req.GetStatus()))
	if err != nil {
		return nil, toStatus(err)
	}
	return reservationToProto(r), nil
}
