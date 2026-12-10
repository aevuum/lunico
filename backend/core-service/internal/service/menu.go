package service

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

type MenuRepository interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
	CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error)
	UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
	ListDishes(ctx context.Context, filter domain.DishFilter) ([]domain.Dish, error)
	GetDish(ctx context.Context, id int64) (domain.Dish, error)
	CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error)
	UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error)
	DeleteDish(ctx context.Context, id int64) error
}

type MenuCache interface {
	Get(ctx context.Context) ([]domain.MenuSection, bool, error)
	Set(ctx context.Context, sections []domain.MenuSection) error
	Invalidate(ctx context.Context) error
}

const (
	maxDishNameLength        = 120
	maxDishDescriptionLength = 1000
	maxImageURLLength        = 500
	maxPrice                 = 100_000_000
	maxCategoryNameLength    = 80
	maxSlugLength            = 64
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type MenuService struct {
	repo  MenuRepository
	cache MenuCache
	log   *slog.Logger
}

func NewMenuService(repo MenuRepository, cache MenuCache, log *slog.Logger) *MenuService {
	return &MenuService{repo: repo, cache: cache, log: log}
}

func (s *MenuService) GetMenu(ctx context.Context) ([]domain.MenuSection, error) {
	sections, ok, err := s.cache.Get(ctx)
	switch {
	case err != nil:
		s.log.WarnContext(ctx, "menu cache read failed, falling back to database", "error", err)
	case ok:
		return sections, nil
	}

	sections, err = s.loadMenu(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, sections); err != nil {
		s.log.WarnContext(ctx, "menu cache write failed", "error", err)
	}
	return sections, nil
}

func (s *MenuService) loadMenu(ctx context.Context) ([]domain.MenuSection, error) {
	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	dishes, err := s.repo.ListDishes(ctx, domain.DishFilter{OnlyAvailable: true})
	if err != nil {
		return nil, err
	}

	byCategory := make(map[int64][]domain.Dish, len(categories))
	for _, d := range dishes {
		byCategory[d.CategoryID] = append(byCategory[d.CategoryID], d)
	}

	sections := make([]domain.MenuSection, 0, len(categories))
	for _, c := range categories {
		if items := byCategory[c.ID]; len(items) > 0 {
			sections = append(sections, domain.MenuSection{Category: c, Dishes: items})
		}
	}
	return sections, nil
}

func (s *MenuService) ListCategories(ctx context.Context) ([]domain.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *MenuService) ListDishes(ctx context.Context, categoryID *int64) ([]domain.Dish, error) {
	if categoryID != nil {
		if err := validateID("category_id", *categoryID); err != nil {
			return nil, err
		}
	}
	return s.repo.ListDishes(ctx, domain.DishFilter{CategoryID: categoryID})
}

func (s *MenuService) GetDish(ctx context.Context, id int64) (domain.Dish, error) {
	if err := validateID("id", id); err != nil {
		return domain.Dish{}, err
	}
	return s.repo.GetDish(ctx, id)
}

func (s *MenuService) CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error) {
	in = normalizeDish(in)
	if err := validateDish(in); err != nil {
		return domain.Dish{}, err
	}
	dish, err := s.repo.CreateDish(ctx, in)
	if err != nil {
		return domain.Dish{}, err
	}
	s.invalidate(ctx)
	return dish, nil
}

func (s *MenuService) UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error) {
	in = normalizeDish(in)
	verr := &domain.ValidationError{}
	if id <= 0 {
		verr.Add("id", "must be positive")
	}
	collectDishErrors(in, verr)
	if err := verr.Err(); err != nil {
		return domain.Dish{}, err
	}
	dish, err := s.repo.UpdateDish(ctx, id, in)
	if err != nil {
		return domain.Dish{}, err
	}
	s.invalidate(ctx)
	return dish, nil
}

func (s *MenuService) DeleteDish(ctx context.Context, id int64) error {
	if err := validateID("id", id); err != nil {
		return err
	}
	if err := s.repo.DeleteDish(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *MenuService) CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error) {
	in = normalizeCategory(in)
	if err := validateCategory(in); err != nil {
		return domain.Category{}, err
	}
	category, err := s.repo.CreateCategory(ctx, in)
	if err != nil {
		return domain.Category{}, err
	}
	s.invalidate(ctx)
	return category, nil
}

func (s *MenuService) UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error) {
	in = normalizeCategory(in)
	verr := &domain.ValidationError{}
	if id <= 0 {
		verr.Add("id", "must be positive")
	}
	collectCategoryErrors(in, verr)
	if err := verr.Err(); err != nil {
		return domain.Category{}, err
	}
	category, err := s.repo.UpdateCategory(ctx, id, in)
	if err != nil {
		return domain.Category{}, err
	}
	s.invalidate(ctx)
	return category, nil
}

func (s *MenuService) DeleteCategory(ctx context.Context, id int64) error {
	if err := validateID("id", id); err != nil {
		return err
	}
	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *MenuService) invalidate(ctx context.Context) {
	if err := s.cache.Invalidate(ctx); err != nil {
		s.log.ErrorContext(ctx, "menu cache invalidation failed", "error", err)
	}
}

func normalizeDish(in domain.DishInput) domain.DishInput {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.ImageURL = strings.TrimSpace(in.ImageURL)
	return in
}

func validateDish(in domain.DishInput) error {
	verr := &domain.ValidationError{}
	collectDishErrors(in, verr)
	return verr.Err()
}

func collectDishErrors(in domain.DishInput, verr *domain.ValidationError) {
	if in.CategoryID <= 0 {
		verr.Add("category_id", "must be positive")
	}
	if n := utf8.RuneCountInString(in.Name); n == 0 || n > maxDishNameLength {
		verr.Add("name", "must be between 1 and 120 characters")
	}
	if utf8.RuneCountInString(in.Description) > maxDishDescriptionLength {
		verr.Add("description", "must be at most 1000 characters")
	}
	if in.Price < 0 || in.Price > maxPrice {
		verr.Add("price", "must be between 0 and 100000000")
	}
	if len(in.ImageURL) > maxImageURLLength {
		verr.Add("image_url", "must be at most 500 characters")
	} else if in.ImageURL != "" && !isAllowedImageURL(in.ImageURL) {
		verr.Add("image_url", "must be an http(s) URL or an absolute path")
	}
	if in.SortOrder < 0 {
		verr.Add("sort_order", "must not be negative")
	}
}

func isAllowedImageURL(u string) bool {
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "/")
}

func normalizeCategory(in domain.CategoryInput) domain.CategoryInput {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Name = strings.TrimSpace(in.Name)
	return in
}

func validateCategory(in domain.CategoryInput) error {
	verr := &domain.ValidationError{}
	collectCategoryErrors(in, verr)
	return verr.Err()
}

func collectCategoryErrors(in domain.CategoryInput, verr *domain.ValidationError) {
	if len(in.Slug) > maxSlugLength || !slugPattern.MatchString(in.Slug) {
		verr.Add("slug", "must contain lowercase letters, digits and single dashes, up to 64 characters")
	}
	if n := utf8.RuneCountInString(in.Name); n == 0 || n > maxCategoryNameLength {
		verr.Add("name", "must be between 1 and 80 characters")
	}
	if in.SortOrder < 0 {
		verr.Add("sort_order", "must not be negative")
	}
}

func validateID(field string, id int64) error {
	if id <= 0 {
		verr := &domain.ValidationError{}
		verr.Add(field, "must be positive")
		return verr
	}
	return nil
}
