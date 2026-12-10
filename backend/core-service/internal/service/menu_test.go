package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
)

func newMenuService(t *testing.T) (*service.MenuService, *menuRepoMock, *menuCacheMock) {
	t.Helper()
	repo := &menuRepoMock{}
	cache := &menuCacheMock{}
	t.Cleanup(func() {
		repo.AssertExpectations(t)
		cache.AssertExpectations(t)
	})
	return service.NewMenuService(repo, cache, discardLogger()), repo, cache
}

var (
	starters = domain.Category{ID: 1, Slug: "starters", Name: "Starters", SortOrder: 1}
	desserts = domain.Category{ID: 2, Slug: "desserts", Name: "Desserts", SortOrder: 2}
	drinks   = domain.Category{ID: 3, Slug: "drinks", Name: "Drinks", SortOrder: 3}
)

func TestMenuService_GetMenu_ReturnsCachedMenu(t *testing.T) {
	svc, _, cache := newMenuService(t)
	cached := []domain.MenuSection{{Category: starters, Dishes: []domain.Dish{{ID: 1, Name: "Gazpacho"}}}}
	cache.On("Get", mock.Anything).Return(cached, true, nil).Once()

	menu, err := svc.GetMenu(context.Background())

	require.NoError(t, err)
	assert.Equal(t, cached, menu)
}

func TestMenuService_GetMenu_LoadsFromRepositoryOnCacheMiss(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	cache.On("Get", mock.Anything).Return(nil, false, nil).Once()
	repo.On("ListCategories", mock.Anything).Return([]domain.Category{starters, desserts, drinks}, nil).Once()
	repo.On("ListDishes", mock.Anything, domain.DishFilter{OnlyAvailable: true}).Return([]domain.Dish{
		{ID: 1, CategoryID: starters.ID, Name: "Gazpacho"},
		{ID: 2, CategoryID: drinks.ID, Name: "Sangria"},
		{ID: 3, CategoryID: starters.ID, Name: "Croquetas"},
	}, nil).Once()

	expected := []domain.MenuSection{
		{Category: starters, Dishes: []domain.Dish{
			{ID: 1, CategoryID: starters.ID, Name: "Gazpacho"},
			{ID: 3, CategoryID: starters.ID, Name: "Croquetas"},
		}},
		{Category: drinks, Dishes: []domain.Dish{{ID: 2, CategoryID: drinks.ID, Name: "Sangria"}}},
	}
	cache.On("Set", mock.Anything, expected).Return(nil).Once()

	menu, err := svc.GetMenu(context.Background())

	require.NoError(t, err)
	assert.Equal(t, expected, menu, "categories without available dishes are skipped")
}

func TestMenuService_GetMenu_FallsBackToRepositoryWhenCacheFails(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	cache.On("Get", mock.Anything).Return(nil, false, errors.New("redis down")).Once()
	repo.On("ListCategories", mock.Anything).Return([]domain.Category{starters}, nil).Once()
	repo.On("ListDishes", mock.Anything, mock.Anything).Return([]domain.Dish{{ID: 1, CategoryID: starters.ID}}, nil).Once()
	cache.On("Set", mock.Anything, mock.Anything).Return(errors.New("redis down")).Once()

	menu, err := svc.GetMenu(context.Background())

	require.NoError(t, err)
	require.Len(t, menu, 1)
	assert.Equal(t, starters, menu[0].Category)
}

func TestMenuService_GetMenu_DoesNotCacheRepositoryErrors(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	dbErr := errors.New("db down")
	cache.On("Get", mock.Anything).Return(nil, false, nil).Once()
	repo.On("ListCategories", mock.Anything).Return(nil, dbErr).Once()

	_, err := svc.GetMenu(context.Background())

	require.ErrorIs(t, err, dbErr)
	cache.AssertNotCalled(t, "Set", mock.Anything, mock.Anything)
}

func validDishInput() domain.DishInput {
	return domain.DishInput{
		CategoryID:  starters.ID,
		Name:        "Pulpo a la Gallega",
		Description: "Galician octopus",
		Price:       12000,
		ImageURL:    "https://cdn.example.com/pulpo.jpg",
		IsAvailable: true,
	}
}

func TestMenuService_CreateDish_InvalidatesCache(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	in := validDishInput()
	in.Name = "  Pulpo a la Gallega  "
	normalized := validDishInput()
	created := domain.Dish{ID: 10, CategoryID: normalized.CategoryID, Name: normalized.Name}

	repo.On("CreateDish", mock.Anything, normalized).Return(created, nil).Once()
	cache.On("Invalidate", mock.Anything).Return(nil).Once()

	dish, err := svc.CreateDish(context.Background(), in)

	require.NoError(t, err)
	assert.Equal(t, created, dish)
}

func TestMenuService_CreateDish_Validation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domain.DishInput)
		field  string
	}{
		{"missing category", func(in *domain.DishInput) { in.CategoryID = 0 }, "category_id"},
		{"blank name", func(in *domain.DishInput) { in.Name = "   " }, "name"},
		{"negative price", func(in *domain.DishInput) { in.Price = -1 }, "price"},
		{"unsupported image url", func(in *domain.DishInput) { in.ImageURL = "javascript:alert(1)" }, "image_url"},
		{"negative sort order", func(in *domain.DishInput) { in.SortOrder = -5 }, "sort_order"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, cache := newMenuService(t)
			in := validDishInput()
			tt.mutate(&in)

			_, err := svc.CreateDish(context.Background(), in)

			requireFieldError(t, err, tt.field)
			repo.AssertNotCalled(t, "CreateDish", mock.Anything, mock.Anything)
			cache.AssertNotCalled(t, "Invalidate", mock.Anything)
		})
	}
}

func TestMenuService_UpdateDish_KeepsCacheWhenDishMissing(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	repo.On("UpdateDish", mock.Anything, int64(42), validDishInput()).Return(domain.Dish{}, domain.ErrNotFound).Once()

	_, err := svc.UpdateDish(context.Background(), 42, validDishInput())

	require.ErrorIs(t, err, domain.ErrNotFound)
	cache.AssertNotCalled(t, "Invalidate", mock.Anything)
}

func TestMenuService_DeleteDish_SucceedsEvenIfInvalidationFails(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	repo.On("DeleteDish", mock.Anything, int64(7)).Return(nil).Once()
	cache.On("Invalidate", mock.Anything).Return(errors.New("redis down")).Once()

	err := svc.DeleteDish(context.Background(), 7)

	require.NoError(t, err)
}

func TestMenuService_DeleteDish_RejectsInvalidID(t *testing.T) {
	svc, repo, _ := newMenuService(t)

	err := svc.DeleteDish(context.Background(), 0)

	requireFieldError(t, err, "id")
	repo.AssertNotCalled(t, "DeleteDish", mock.Anything, mock.Anything)
}

func TestMenuService_CreateCategory_NormalizesSlug(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	expectedInput := domain.CategoryInput{Slug: "tapas-bar", Name: "Tapas", SortOrder: 6}
	repo.On("CreateCategory", mock.Anything, expectedInput).Return(domain.Category{ID: 6, Slug: "tapas-bar", Name: "Tapas"}, nil).Once()
	cache.On("Invalidate", mock.Anything).Return(nil).Once()

	category, err := svc.CreateCategory(context.Background(), domain.CategoryInput{Slug: "  Tapas-Bar ", Name: " Tapas ", SortOrder: 6})

	require.NoError(t, err)
	assert.Equal(t, "tapas-bar", category.Slug)
}

func TestMenuService_CreateCategory_RejectsInvalidSlug(t *testing.T) {
	for _, slug := range []string{"", "double--dash", "-leading", "spaces here", "ümlaut"} {
		t.Run(slug, func(t *testing.T) {
			svc, repo, _ := newMenuService(t)

			_, err := svc.CreateCategory(context.Background(), domain.CategoryInput{Slug: slug, Name: "Name"})

			requireFieldError(t, err, "slug")
			repo.AssertNotCalled(t, "CreateCategory", mock.Anything, mock.Anything)
		})
	}
}

func TestMenuService_DeleteCategory_PropagatesNotEmpty(t *testing.T) {
	svc, repo, cache := newMenuService(t)
	repo.On("DeleteCategory", mock.Anything, int64(2)).Return(domain.ErrCategoryNotEmpty).Once()

	err := svc.DeleteCategory(context.Background(), 2)

	require.ErrorIs(t, err, domain.ErrCategoryNotEmpty)
	cache.AssertNotCalled(t, "Invalidate", mock.Anything)
}

func TestMenuService_ListDishes_PassesCategoryFilter(t *testing.T) {
	svc, repo, _ := newMenuService(t)
	categoryID := int64(3)
	repo.On("ListDishes", mock.Anything, domain.DishFilter{CategoryID: &categoryID}).Return([]domain.Dish{{ID: 1}}, nil).Once()

	dishes, err := svc.ListDishes(context.Background(), &categoryID)

	require.NoError(t, err)
	assert.Len(t, dishes, 1)
}
