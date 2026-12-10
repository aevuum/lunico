//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/repository/postgres"
)

func TestMenuRepository_SeededMenu(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewMenuRepository(pool)

	categories, err := repo.ListCategories(ctx)
	require.NoError(t, err)

	slugs := make([]string, 0, len(categories))
	for _, c := range categories {
		slugs = append(slugs, c.Slug)
	}
	assert.Subset(t, slugs, []string{"a-la-carte", "desserts", "drinks", "brunch", "viva-la-noche"})
	assert.Equal(t, "a-la-carte", categories[0].Slug, "categories are ordered by sort_order")

	dishes, err := repo.ListDishes(ctx, domain.DishFilter{CategoryID: &categories[0].ID, OnlyAvailable: true})
	require.NoError(t, err)
	assert.Len(t, dishes, 6)
	for i := 1; i < len(dishes); i++ {
		assert.LessOrEqual(t, dishes[i-1].SortOrder, dishes[i].SortOrder)
	}
}

func TestMenuRepository_CategoryLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewMenuRepository(pool)

	created, err := repo.CreateCategory(ctx, domain.CategoryInput{Slug: "chef-specials", Name: "Chef Specials", SortOrder: 10})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.False(t, created.CreatedAt.IsZero())

	_, err = repo.CreateCategory(ctx, domain.CategoryInput{Slug: "chef-specials", Name: "Duplicate"})
	require.ErrorIs(t, err, domain.ErrAlreadyExists)

	updated, err := repo.UpdateCategory(ctx, created.ID, domain.CategoryInput{Slug: "chef-specials", Name: "Chef's Table", SortOrder: 11})
	require.NoError(t, err)
	assert.Equal(t, "Chef's Table", updated.Name)
	assert.True(t, !updated.UpdatedAt.Before(created.UpdatedAt))

	_, err = repo.UpdateCategory(ctx, created.ID, domain.CategoryInput{Slug: "desserts", Name: "Clash"})
	require.ErrorIs(t, err, domain.ErrAlreadyExists)

	_, err = repo.UpdateCategory(ctx, -1, domain.CategoryInput{Slug: "ghost", Name: "Ghost"})
	require.ErrorIs(t, err, domain.ErrNotFound)

	dish, err := repo.CreateDish(ctx, domain.DishInput{CategoryID: created.ID, Name: "Tasting menu", Price: 59000, IsAvailable: true})
	require.NoError(t, err)

	require.ErrorIs(t, repo.DeleteCategory(ctx, created.ID), domain.ErrCategoryNotEmpty)
	require.NoError(t, repo.DeleteDish(ctx, dish.ID))
	require.NoError(t, repo.DeleteCategory(ctx, created.ID))
	require.ErrorIs(t, repo.DeleteCategory(ctx, created.ID), domain.ErrNotFound)
}

func TestMenuRepository_DishLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewMenuRepository(pool)

	category, err := repo.CreateCategory(ctx, domain.CategoryInput{Slug: "seasonal", Name: "Seasonal"})
	require.NoError(t, err)

	_, err = repo.CreateDish(ctx, domain.DishInput{CategoryID: 999999, Name: "Orphan", Price: 100})
	require.ErrorIs(t, err, domain.ErrUnknownCategory)

	input := domain.DishInput{
		CategoryID:  category.ID,
		Name:        "White Asparagus",
		Description: "Navarra asparagus, hollandaise",
		Price:       8900,
		ImageURL:    "/images/asparagus.jpg",
		IsAvailable: true,
		SortOrder:   1,
	}
	created, err := repo.CreateDish(ctx, input)
	require.NoError(t, err)

	fetched, err := repo.GetDish(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, input.Name, fetched.Name)
	assert.Equal(t, input.Price, fetched.Price)
	assert.Equal(t, input.ImageURL, fetched.ImageURL)

	input.IsAvailable = false
	input.Price = 9500
	updated, err := repo.UpdateDish(ctx, created.ID, input)
	require.NoError(t, err)
	assert.Equal(t, int64(9500), updated.Price)
	assert.False(t, updated.IsAvailable)

	available, err := repo.ListDishes(ctx, domain.DishFilter{CategoryID: &category.ID, OnlyAvailable: true})
	require.NoError(t, err)
	assert.Empty(t, available)

	all, err := repo.ListDishes(ctx, domain.DishFilter{CategoryID: &category.ID})
	require.NoError(t, err)
	assert.Len(t, all, 1)

	input.CategoryID = 999999
	_, err = repo.UpdateDish(ctx, created.ID, input)
	require.ErrorIs(t, err, domain.ErrUnknownCategory)

	_, err = repo.UpdateDish(ctx, 999999, domain.DishInput{CategoryID: category.ID, Name: "Ghost"})
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, repo.DeleteDish(ctx, created.ID))
	_, err = repo.GetDish(ctx, created.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.ErrorIs(t, repo.DeleteDish(ctx, created.ID), domain.ErrNotFound)
	require.NoError(t, repo.DeleteCategory(ctx, category.ID))
}
