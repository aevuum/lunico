package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

const MenuKey = "menu:public:v1"

type MenuCache struct {
	client goredis.UniversalClient
	ttl    time.Duration
}

func NewMenuCache(client goredis.UniversalClient, ttl time.Duration) *MenuCache {
	return &MenuCache{client: client, ttl: ttl}
}

func (c *MenuCache) Get(ctx context.Context) ([]domain.MenuSection, bool, error) {
	data, err := c.client.Get(ctx, MenuKey).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read menu cache: %w", err)
	}
	var sections []domain.MenuSection
	if err := json.Unmarshal(data, &sections); err != nil {
		return nil, false, fmt.Errorf("decode menu cache: %w", err)
	}
	return sections, true, nil
}

func (c *MenuCache) Set(ctx context.Context, sections []domain.MenuSection) error {
	data, err := json.Marshal(sections)
	if err != nil {
		return fmt.Errorf("encode menu cache: %w", err)
	}
	if err := c.client.Set(ctx, MenuKey, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("write menu cache: %w", err)
	}
	return nil
}

func (c *MenuCache) Invalidate(ctx context.Context) error {
	if err := c.client.Del(ctx, MenuKey).Err(); err != nil {
		return fmt.Errorf("invalidate menu cache: %w", err)
	}
	return nil
}
