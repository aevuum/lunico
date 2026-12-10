package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

const reservationColumns = "id, guest_name, phone, reserved_at, guests_count, comment, status, created_at, updated_at"

type ReservationRepository struct {
	pool *pgxpool.Pool
}

func NewReservationRepository(pool *pgxpool.Pool) *ReservationRepository {
	return &ReservationRepository{pool: pool}
}

func scanReservation(row pgx.Row) (domain.Reservation, error) {
	var r domain.Reservation
	err := row.Scan(&r.ID, &r.GuestName, &r.Phone, &r.ReservedAt, &r.GuestsCount, &r.Comment,
		&r.Status, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func (r *ReservationRepository) Create(ctx context.Context, res domain.Reservation) (domain.Reservation, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO reservations (guest_name, phone, reserved_at, guests_count, comment, status)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+reservationColumns,
		res.GuestName, res.Phone, res.ReservedAt, res.GuestsCount, res.Comment, res.Status)
	created, err := scanReservation(row)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("create reservation: %w", err)
	}
	return created, nil
}

func (r *ReservationRepository) Get(ctx context.Context, id int64) (domain.Reservation, error) {
	res, err := scanReservation(r.pool.QueryRow(ctx,
		"SELECT "+reservationColumns+" FROM reservations WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reservation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("get reservation: %w", err)
	}
	return res, nil
}

func (r *ReservationRepository) List(ctx context.Context, filter domain.ReservationFilter) (domain.ReservationPage, error) {
	var (
		conditions []string
		args       []any
	)
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		conditions = append(conditions, fmt.Sprintf("reserved_at >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		conditions = append(conditions, fmt.Sprintf("reserved_at < $%d", len(args)))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM reservations"+where, args...).Scan(&total); err != nil {
		return domain.ReservationPage{}, fmt.Errorf("count reservations: %w", err)
	}

	args = append(args, filter.Limit, filter.Offset)
	query := fmt.Sprintf("SELECT %s FROM reservations%s ORDER BY reserved_at, id LIMIT $%d OFFSET $%d",
		reservationColumns, where, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.ReservationPage{}, fmt.Errorf("list reservations: %w", err)
	}
	items, err := collect(rows, scanReservation)
	if err != nil {
		return domain.ReservationPage{}, fmt.Errorf("list reservations: %w", err)
	}
	return domain.ReservationPage{Items: items, Total: total}, nil
}

func (r *ReservationRepository) UpdateStatus(ctx context.Context, id int64, from, to domain.ReservationStatus) (domain.Reservation, error) {
	res, err := scanReservation(r.pool.QueryRow(ctx,
		`UPDATE reservations SET status = $3, updated_at = now()
		 WHERE id = $1 AND status = $2 RETURNING `+reservationColumns,
		id, from, to))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reservation{}, fmt.Errorf("%w: reservation %d is no longer %s", domain.ErrInvalidStatusTransition, id, from)
	}
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("update reservation status: %w", err)
	}
	return res, nil
}
