package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aevuum/lunico/backend/core-service/internal/auth"
	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

type ReservationRepository interface {
	Create(ctx context.Context, r domain.Reservation) (domain.Reservation, error)
	Get(ctx context.Context, id int64) (domain.Reservation, error)
	List(ctx context.Context, filter domain.ReservationFilter) (domain.ReservationPage, error)
	UpdateStatus(ctx context.Context, id int64, from, to domain.ReservationStatus) (domain.Reservation, error)
}

type ReservationPolicy struct {
	MinGuests     int32
	MaxGuests     int32
	MinLeadTime   time.Duration
	MaxDaysAhead  int
	OpensAt       time.Duration
	LastSeatingAt time.Duration
	Location      *time.Location
}

func DefaultReservationPolicy(loc *time.Location) ReservationPolicy {
	return ReservationPolicy{
		MinGuests:     1,
		MaxGuests:     10,
		MinLeadTime:   30 * time.Minute,
		MaxDaysAhead:  60,
		OpensAt:       12 * time.Hour,
		LastSeatingAt: 23 * time.Hour,
		Location:      loc,
	}
}

type ListReservationsQuery struct {
	Status   domain.ReservationStatus
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}

const (
	DefaultPageSize       = 20
	MaxPageSize           = 100
	minGuestNameLength    = 2
	maxGuestNameLength    = 100
	maxReservationComment = 500
)

var (
	phoneCleaner = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	phonePattern = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
)

type ReservationService struct {
	repo   ReservationRepository
	policy ReservationPolicy
	now    func() time.Time
	log    *slog.Logger
}

func NewReservationService(repo ReservationRepository, policy ReservationPolicy, now func() time.Time, log *slog.Logger) *ReservationService {
	if now == nil {
		now = time.Now
	}
	if policy.Location == nil {
		policy.Location = time.UTC
	}
	return &ReservationService{repo: repo, policy: policy, now: now, log: log}
}

func (s *ReservationService) Create(ctx context.Context, in domain.CreateReservationInput) (domain.Reservation, error) {
	r := domain.Reservation{
		GuestName:   strings.TrimSpace(in.GuestName),
		Phone:       phoneCleaner.Replace(strings.TrimSpace(in.Phone)),
		ReservedAt:  in.ReservedAt.UTC().Truncate(time.Minute),
		GuestsCount: in.GuestsCount,
		Comment:     strings.TrimSpace(in.Comment),
		Status:      domain.StatusPending,
	}
	if err := s.validate(r); err != nil {
		return domain.Reservation{}, err
	}

	created, err := s.repo.Create(ctx, r)
	if err != nil {
		return domain.Reservation{}, err
	}
	s.log.InfoContext(ctx, "reservation created",
		"reservation_id", created.ID, "reserved_at", created.ReservedAt, "guests", created.GuestsCount)
	return created, nil
}

func (s *ReservationService) Get(ctx context.Context, id int64) (domain.Reservation, error) {
	if err := validateID("id", id); err != nil {
		return domain.Reservation{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *ReservationService) List(ctx context.Context, q ListReservationsQuery) (domain.ReservationPage, error) {
	verr := &domain.ValidationError{}
	if q.Status != "" && !q.Status.Valid() {
		verr.Add("status", "unknown status")
	}
	if q.Page < 0 {
		verr.Add("page", "must be positive")
	}
	if q.PageSize < 0 || q.PageSize > MaxPageSize {
		verr.Add("page_size", fmt.Sprintf("must be between 1 and %d", MaxPageSize))
	}
	if q.From != nil && q.To != nil && !q.From.Before(*q.To) {
		verr.Add("to", "must be after from")
	}
	if err := verr.Err(); err != nil {
		return domain.ReservationPage{}, err
	}

	page := max(q.Page, 1)
	size := q.PageSize
	if size == 0 {
		size = DefaultPageSize
	}
	return s.repo.List(ctx, domain.ReservationFilter{
		Status: q.Status,
		From:   q.From,
		To:     q.To,
		Limit:  size,
		Offset: (page - 1) * size,
	})
}

func (s *ReservationService) UpdateStatus(ctx context.Context, id int64, next domain.ReservationStatus) (domain.Reservation, error) {
	verr := &domain.ValidationError{}
	if id <= 0 {
		verr.Add("id", "must be positive")
	}
	if !next.Valid() {
		verr.Add("status", "unknown status")
	}
	if err := verr.Err(); err != nil {
		return domain.Reservation{}, err
	}

	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Reservation{}, err
	}
	if current.Status == next {
		return current, nil
	}
	if !current.Status.CanTransitionTo(next) {
		return domain.Reservation{}, fmt.Errorf("%w: %s -> %s", domain.ErrInvalidStatusTransition, current.Status, next)
	}

	updated, err := s.repo.UpdateStatus(ctx, id, current.Status, next)
	if err != nil {
		return domain.Reservation{}, err
	}
	admin, _ := auth.SubjectFromContext(ctx)
	s.log.InfoContext(ctx, "reservation status changed",
		"reservation_id", id, "from", current.Status, "to", next, "admin", admin)
	return updated, nil
}

func (s *ReservationService) validate(r domain.Reservation) error {
	verr := &domain.ValidationError{}
	if n := utf8.RuneCountInString(r.GuestName); n < minGuestNameLength || n > maxGuestNameLength {
		verr.Add("guest_name", fmt.Sprintf("must be between %d and %d characters", minGuestNameLength, maxGuestNameLength))
	}
	if !phonePattern.MatchString(r.Phone) {
		verr.Add("phone", "must contain 7 to 15 digits and may start with +")
	}
	if r.GuestsCount < s.policy.MinGuests || r.GuestsCount > s.policy.MaxGuests {
		verr.Add("guests_count", fmt.Sprintf("must be between %d and %d, for larger groups please call us",
			s.policy.MinGuests, s.policy.MaxGuests))
	}
	if utf8.RuneCountInString(r.Comment) > maxReservationComment {
		verr.Add("comment", fmt.Sprintf("must be at most %d characters", maxReservationComment))
	}
	if msg := s.checkTime(r.ReservedAt); msg != "" {
		verr.Add("reserved_at", msg)
	}
	return verr.Err()
}

func (s *ReservationService) checkTime(at time.Time) string {
	if at.IsZero() {
		return "is required"
	}
	now := s.now()
	if at.Before(now.Add(s.policy.MinLeadTime)) {
		return fmt.Sprintf("must be at least %d minutes from now", int(s.policy.MinLeadTime.Minutes()))
	}
	if at.After(now.AddDate(0, 0, s.policy.MaxDaysAhead)) {
		return fmt.Sprintf("must be within %d days from now", s.policy.MaxDaysAhead)
	}
	local := at.In(s.policy.Location)
	sinceMidnight := time.Duration(local.Hour())*time.Hour + time.Duration(local.Minute())*time.Minute
	if sinceMidnight < s.policy.OpensAt || sinceMidnight > s.policy.LastSeatingAt {
		return fmt.Sprintf("must be between %s and %s restaurant time",
			clockTime(s.policy.OpensAt), clockTime(s.policy.LastSeatingAt))
	}
	return ""
}

func clockTime(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
}
