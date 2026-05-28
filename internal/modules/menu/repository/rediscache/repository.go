package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"mezani-resto-api/internal/modules/menu/domain"
	"mezani-resto-api/internal/modules/menu/usecase"
)

type Repository struct {
	next      usecase.ItemRepository
	client    *redis.Client
	ttl       time.Duration
	keyPrefix string
	logger    *slog.Logger
}

func NewRepository(next usecase.ItemRepository, client *redis.Client, ttl time.Duration, keyPrefix string, logger *slog.Logger) Repository {
	return Repository{
		next:      next,
		client:    client,
		ttl:       ttl,
		keyPrefix: strings.TrimSuffix(keyPrefix, ":"),
		logger:    logger,
	}
}

func (r Repository) ListItems(ctx context.Context, filter usecase.ListItemsFilter) ([]domain.Item, error) {
	if r.client == nil || r.ttl <= 0 {
		return r.next.ListItems(ctx, filter)
	}

	key := r.cacheKey(filter)
	cached, err := r.client.Get(ctx, key).Bytes()
	if err == nil {
		var items []domain.Item
		if unmarshalErr := json.Unmarshal(cached, &items); unmarshalErr == nil {
			return items, nil
		} else {
			r.debug("menu cache decode failed", "error", unmarshalErr, "key", key)
		}
	}
	if err != nil && err != redis.Nil {
		r.debug("menu cache read failed", "error", err, "key", key)
	}

	items, err := r.next.ListItems(ctx, filter)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(items)
	if err != nil {
		r.debug("menu cache encode failed", "error", err, "key", key)
		return items, nil
	}

	if err := r.client.Set(ctx, key, payload, r.ttl).Err(); err != nil {
		r.debug("menu cache write failed", "error", err, "key", key)
	}

	return items, nil
}

func (r Repository) cacheKey(filter usecase.ListItemsFilter) string {
	categoryID := strings.TrimSpace(filter.CategoryID)
	if categoryID == "" {
		categoryID = "all"
	}

	return fmt.Sprintf(
		"%s:cache:menu:restaurant:%s:category:%s",
		r.keyPrefix,
		filter.RestaurantID,
		categoryID,
	)
}

func (r Repository) debug(message string, args ...any) {
	if r.logger != nil {
		r.logger.Debug(message, args...)
	}
}
