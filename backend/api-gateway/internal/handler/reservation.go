package handler

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/types/known/timestamppb"

	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

func (h *Handler) CreateReservation(c fiber.Ctx) error {
	var body createReservationRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	req := &reservationv1.CreateReservationRequest{
		GuestName:   body.GuestName,
		Phone:       body.Phone,
		GuestsCount: body.GuestsCount,
		Comment:     body.Comment,
	}
	if body.ReservedAt != "" {
		at, err := time.Parse(time.RFC3339, body.ReservedAt)
		if err != nil {
			return fieldError("reserved_at", "must be an RFC 3339 timestamp")
		}
		req.ReservedAt = timestamppb.New(at)
	}

	ctx, cancel := h.rpcContext(c)
	defer cancel()

	created, err := h.reservation.CreateReservation(ctx, req)
	if err != nil {
		return fromGRPC(err)
	}
	return c.Status(fiber.StatusCreated).JSON(reservationFromProto(created))
}

func (h *Handler) ListReservations(c fiber.Ctx) error {
	req := &reservationv1.ListReservationsRequest{Page: 1, PageSize: defaultPageSize}

	if raw := c.Query("status"); raw != "" {
		status, ok := parseStatus(raw)
		if !ok {
			return fieldError("status", statusValuesHint)
		}
		req.Status = status
	}
	for _, p := range []struct {
		name   string
		target **timestamppb.Timestamp
	}{{"from", &req.From}, {"to", &req.To}} {
		raw := c.Query(p.name)
		if raw == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return fieldError(p.name, "must be an RFC 3339 timestamp")
		}
		*p.target = timestamppb.New(at)
	}
	if raw := c.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			return fieldError("page", "must be a positive integer")
		}
		req.Page = int32(page)
	}
	if raw := c.Query("page_size"); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil || size < 1 || size > maxPageSize {
			return fieldError("page_size", "must be between 1 and 100")
		}
		req.PageSize = int32(size)
	}

	ctx, cancel := h.rpcContext(c)
	defer cancel()

	resp, err := h.reservation.ListReservations(ctx, req)
	if err != nil {
		return fromGRPC(err)
	}
	items := make([]reservationDTO, 0, len(resp.GetReservations()))
	for _, r := range resp.GetReservations() {
		items = append(items, reservationFromProto(r))
	}
	return c.JSON(reservationListResponse{
		Items:    items,
		Total:    resp.GetTotal(),
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
	})
}

func (h *Handler) GetReservation(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	r, err := h.reservation.GetReservation(ctx, &reservationv1.GetReservationRequest{Id: id})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(reservationFromProto(r))
}

func (h *Handler) UpdateReservationStatus(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var body updateStatusRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	status, ok := parseStatus(body.Status)
	if !ok {
		return fieldError("status", statusValuesHint)
	}

	ctx, cancel := h.rpcContext(c)
	defer cancel()

	r, err := h.reservation.UpdateReservationStatus(ctx, &reservationv1.UpdateReservationStatusRequest{Id: id, Status: status})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(reservationFromProto(r))
}
