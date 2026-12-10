//go:build integration

package redis_test

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	rediscache "github.com/aevuum/lunico/backend/core-service/internal/repository/redis"
)

func TestMenuCache(t *testing.T) {
	ctx := context.Background()
	container, err := tcredis.Run(ctx, "redis:7-alpine")
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)

	uri, err := container.ConnectionString(ctx)
	require.NoError(t, err)
	opts, err := goredis.ParseURL(uri)
	require.NoError(t, err)
	client := goredis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })

	cache := rediscache.NewMenuCache(client, time.Minute)

	_, ok, err := cache.Get(ctx)
	require.NoError(t, err)
	assert.False(t, ok, "empty cache is a miss")

	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sections := []domain.MenuSection{{
		Category: domain.Category{ID: 1, Slug: "tapas", Name: "Tapas", SortOrder: 1, CreatedAt: createdAt, UpdatedAt: createdAt},
		Dishes: []domain.Dish{{
			ID: 1, CategoryID: 1, Name: "Gambas al Ajillo", Price: 7200, IsAvailable: true,
			CreatedAt: createdAt, UpdatedAt: createdAt,
		}},
	}}
	require.NoError(t, cache.Set(ctx, sections))

	cached, ok, err := cache.Get(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, sections, cached)

	ttl, err := client.TTL(ctx, rediscache.MenuKey).Result()
	require.NoError(t, err)
	assert.Greater(t, ttl, time.Duration(0))
	assert.LessOrEqual(t, ttl, time.Minute)

	require.NoError(t, cache.Invalidate(ctx))
	_, ok, err = cache.Get(ctx)
	require.NoError(t, err)
	assert.False(t, ok, "invalidated cache is a miss")

	require.NoError(t, client.Set(ctx, rediscache.MenuKey, "{not json", time.Minute).Err())
	_, _, err = cache.Get(ctx)
	require.Error(t, err)
}
