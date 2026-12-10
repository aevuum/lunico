package handler

import (
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
	reservationv1 "github.com/aevuum/lunico/proto/gen/go/reservation/v1"
)

type categoryDTO struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	SortOrder int32  `json:"sort_order"`
}

type dishDTO struct {
	ID          int64     `json:"id"`
	CategoryID  int64     `json:"category_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
	SortOrder   int32     `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type menuSectionDTO struct {
	Category categoryDTO `json:"category"`
	Dishes   []dishDTO   `json:"dishes"`
}

type menuResponse struct {
	Sections []menuSectionDTO `json:"sections"`
}

type categoriesResponse struct {
	Categories []categoryDTO `json:"categories"`
}

type dishesResponse struct {
	Dishes []dishDTO `json:"dishes"`
}

type dishRequest struct {
	CategoryID  int64  `json:"category_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	ImageURL    string `json:"image_url"`
	IsAvailable *bool  `json:"is_available"`
	SortOrder   int32  `json:"sort_order"`
}

type categoryRequest struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	SortOrder int32  `json:"sort_order"`
}

type reservationDTO struct {
	ID          int64     `json:"id"`
	GuestName   string    `json:"guest_name"`
	Phone       string    `json:"phone"`
	ReservedAt  time.Time `json:"reserved_at"`
	GuestsCount int32     `json:"guests_count"`
	Comment     string    `json:"comment"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type createReservationRequest struct {
	GuestName   string `json:"guest_name"`
	Phone       string `json:"phone"`
	ReservedAt  string `json:"reserved_at"`
	GuestsCount int32  `json:"guests_count"`
	Comment     string `json:"comment"`
}

type reservationListResponse struct {
	Items    []reservationDTO `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func categoryFromProto(c *menuv1.Category) categoryDTO {
	return categoryDTO{
		ID:        c.GetId(),
		Slug:      c.GetSlug(),
		Name:      c.GetName(),
		SortOrder: c.GetSortOrder(),
	}
}

func dishFromProto(d *menuv1.Dish) dishDTO {
	return dishDTO{
		ID:          d.GetId(),
		CategoryID:  d.GetCategoryId(),
		Name:        d.GetName(),
		Description: d.GetDescription(),
		Price:       d.GetPrice(),
		ImageURL:    d.GetImageUrl(),
		IsAvailable: d.GetIsAvailable(),
		SortOrder:   d.GetSortOrder(),
		CreatedAt:   timeFromProto(d.GetCreatedAt()),
		UpdatedAt:   timeFromProto(d.GetUpdatedAt()),
	}
}

func dishesFromProto(dishes []*menuv1.Dish) []dishDTO {
	out := make([]dishDTO, 0, len(dishes))
	for _, d := range dishes {
		out = append(out, dishFromProto(d))
	}
	return out
}

func (r dishRequest) toProto() *menuv1.DishInput {
	available := true
	if r.IsAvailable != nil {
		available = *r.IsAvailable
	}
	return &menuv1.DishInput{
		CategoryId:  r.CategoryID,
		Name:        r.Name,
		Description: r.Description,
		Price:       r.Price,
		ImageUrl:    r.ImageURL,
		IsAvailable: available,
		SortOrder:   r.SortOrder,
	}
}

func (r categoryRequest) toProto() *menuv1.CategoryInput {
	return &menuv1.CategoryInput{Slug: r.Slug, Name: r.Name, SortOrder: r.SortOrder}
}

var reservationStatuses = map[string]reservationv1.ReservationStatus{
	"pending":   reservationv1.ReservationStatus_RESERVATION_STATUS_PENDING,
	"confirmed": reservationv1.ReservationStatus_RESERVATION_STATUS_CONFIRMED,
	"cancelled": reservationv1.ReservationStatus_RESERVATION_STATUS_CANCELLED,
	"completed": reservationv1.ReservationStatus_RESERVATION_STATUS_COMPLETED,
}

const statusValuesHint = "must be one of pending, confirmed, cancelled, completed"

func parseStatus(s string) (reservationv1.ReservationStatus, bool) {
	status, ok := reservationStatuses[strings.ToLower(strings.TrimSpace(s))]
	return status, ok
}

func statusName(s reservationv1.ReservationStatus) string {
	return strings.ToLower(strings.TrimPrefix(s.String(), "RESERVATION_STATUS_"))
}

func reservationFromProto(r *reservationv1.Reservation) reservationDTO {
	return reservationDTO{
		ID:          r.GetId(),
		GuestName:   r.GetGuestName(),
		Phone:       r.GetPhone(),
		ReservedAt:  timeFromProto(r.GetReservedAt()),
		GuestsCount: r.GetGuestsCount(),
		Comment:     r.GetComment(),
		Status:      statusName(r.GetStatus()),
		CreatedAt:   timeFromProto(r.GetCreatedAt()),
		UpdatedAt:   timeFromProto(r.GetUpdatedAt()),
	}
}

func timeFromProto(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}
