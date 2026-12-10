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

const (
	categoryColumns = "id, slug, name, sort_order, created_at, updated_at"
	dishColumns     = "id, category_id, name, description, price, image_url, is_available, sort_order, created_at, updated_at"
)

type MenuRepository struct {
	pool *pgxpool.Pool
}

func NewMenuRepository(pool *pgxpool.Pool) *MenuRepository {
	return &MenuRepository{pool: pool}
}

func scanCategory(row pgx.Row) (domain.Category, error) {
	var c domain.Category
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func scanDish(row pgx.Row) (domain.Dish, error) {
	var d domain.Dish
	err := row.Scan(&d.ID, &d.CategoryID, &d.Name, &d.Description, &d.Price, &d.ImageURL,
		&d.IsAvailable, &d.SortOrder, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func (r *MenuRepository) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+categoryColumns+" FROM categories ORDER BY sort_order, id")
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	categories, err := collect(rows, scanCategory)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return categories, nil
}

func (r *MenuRepository) CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error) {
	row := r.pool.QueryRow(ctx,
		"INSERT INTO categories (slug, name, sort_order) VALUES ($1, $2, $3) RETURNING "+categoryColumns,
		in.Slug, in.Name, in.SortOrder)
	c, err := scanCategory(row)
	if err != nil {
		return domain.Category{}, categoryError("create category", err)
	}
	return c, nil
}

func (r *MenuRepository) UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE categories SET slug = $2, name = $3, sort_order = $4, updated_at = now()
		 WHERE id = $1 RETURNING `+categoryColumns,
		id, in.Slug, in.Name, in.SortOrder)
	c, err := scanCategory(row)
	if err != nil {
		return domain.Category{}, categoryError("update category", err)
	}
	return c, nil
}

func (r *MenuRepository) DeleteCategory(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM categories WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == codeForeignKeyViolation {
			return domain.ErrCategoryNotEmpty
		}
		return fmt.Errorf("delete category: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MenuRepository) ListDishes(ctx context.Context, filter domain.DishFilter) ([]domain.Dish, error) {
	var (
		conditions []string
		args       []any
	)
	if filter.CategoryID != nil {
		args = append(args, *filter.CategoryID)
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", len(args)))
	}
	if filter.OnlyAvailable {
		conditions = append(conditions, "is_available")
	}

	query := "SELECT " + dishColumns + " FROM dishes"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY category_id, sort_order, id"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list dishes: %w", err)
	}
	dishes, err := collect(rows, scanDish)
	if err != nil {
		return nil, fmt.Errorf("list dishes: %w", err)
	}
	return dishes, nil
}

func (r *MenuRepository) GetDish(ctx context.Context, id int64) (domain.Dish, error) {
	d, err := scanDish(r.pool.QueryRow(ctx, "SELECT "+dishColumns+" FROM dishes WHERE id = $1", id))
	if err != nil {
		return domain.Dish{}, dishError("get dish", err)
	}
	return d, nil
}

func (r *MenuRepository) CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO dishes (category_id, name, description, price, image_url, is_available, sort_order)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+dishColumns,
		in.CategoryID, in.Name, in.Description, in.Price, in.ImageURL, in.IsAvailable, in.SortOrder)
	d, err := scanDish(row)
	if err != nil {
		return domain.Dish{}, dishError("create dish", err)
	}
	return d, nil
}

func (r *MenuRepository) UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE dishes SET category_id = $2, name = $3, description = $4, price = $5, image_url = $6,
		 is_available = $7, sort_order = $8, updated_at = now()
		 WHERE id = $1 RETURNING `+dishColumns,
		id, in.CategoryID, in.Name, in.Description, in.Price, in.ImageURL, in.IsAvailable, in.SortOrder)
	d, err := scanDish(row)
	if err != nil {
		return domain.Dish{}, dishError("update dish", err)
	}
	return d, nil
}

func (r *MenuRepository) DeleteDish(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM dishes WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete dish: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func categoryError(op string, err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case pgErrorCode(err) == codeUniqueViolation:
		return fmt.Errorf("%s: slug %w", op, domain.ErrAlreadyExists)
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}

func dishError(op string, err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case pgErrorCode(err) == codeForeignKeyViolation:
		return domain.ErrUnknownCategory
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
