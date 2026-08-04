package menu

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Repository interface {
	ListItems(ctx context.Context, filter ListFilter) ([]Item, error)
	CreateItem(ctx context.Context, item Item) (Item, error)
	SetAvailability(ctx context.Context, restaurantID string, itemID string, available bool) (Item, error)
}

type MemoryRepository struct {
	mu    sync.RWMutex
	items []Item
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		items: []Item{
			{
				RestaurantID: "restaurant_demo",
				ID:           "item_signature_burger",
				CategoryID:   "cat_mains",
				Name:         "Signature burger",
				Description:  "House burger with fries",
				Price:        25000,
				Currency:     "CDF",
				SaleUnit:     "portion",
				Allergens:    []string{"gluten", "milk"},
				IsAvailable:  true,
			},
			{
				RestaurantID: "restaurant_demo",
				ID:           "item_fresh_juice",
				CategoryID:   "cat_drinks",
				Name:         "Fresh juice",
				Description:  "Seasonal fruit juice",
				Price:        5000,
				Currency:     "CDF",
				SaleUnit:     "verre",
				Allergens:    []string{},
				IsAvailable:  true,
			},
		},
	}
}

func (r *MemoryRepository) ListItems(_ context.Context, filter ListFilter) ([]Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Item, 0, len(r.items))
	categoryID := strings.TrimSpace(filter.CategoryID)

	for _, item := range r.items {
		if item.RestaurantID != filter.RestaurantID {
			continue
		}
		if categoryID != "" && item.CategoryID != categoryID {
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *MemoryRepository) CreateItem(_ context.Context, item Item) (Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, item)
	return item, nil
}

func (r *MemoryRepository) SetAvailability(_ context.Context, restaurantID, itemID string, available bool) (Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.items {
		item := &r.items[index]
		if item.RestaurantID == restaurantID && item.ID == itemID {
			item.IsAvailable = available
			return *item, nil
		}
	}
	return Item{}, fmt.Errorf("menu item not found")
}

type CachedRepository struct {
	next      Repository
	client    *redis.Client
	ttl       time.Duration
	keyPrefix string
	logger    *slog.Logger
}

func NewCachedRepository(next Repository, client *redis.Client, ttl time.Duration, keyPrefix string, logger *slog.Logger) *CachedRepository {
	return &CachedRepository{
		next:      next,
		client:    client,
		ttl:       ttl,
		keyPrefix: strings.TrimSuffix(keyPrefix, ":"),
		logger:    logger,
	}
}

func (r *CachedRepository) ListItems(ctx context.Context, filter ListFilter) ([]Item, error) {
	if r.client == nil || r.ttl <= 0 {
		return r.next.ListItems(ctx, filter)
	}

	key := r.cacheKey(filter)
	cached, err := r.client.Get(ctx, key).Bytes()
	if err == nil {
		var items []Item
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

func (r *CachedRepository) CreateItem(ctx context.Context, item Item) (Item, error) {
	created, err := r.next.CreateItem(ctx, item)
	if err == nil {
		_ = r.client.Del(ctx, r.cacheKey(ListFilter{RestaurantID: item.RestaurantID}), r.cacheKey(ListFilter{RestaurantID: item.RestaurantID, CategoryID: item.CategoryID})).Err()
	}
	return created, err
}

func (r *CachedRepository) SetAvailability(ctx context.Context, restaurantID, itemID string, available bool) (Item, error) {
	updated, err := r.next.SetAvailability(ctx, restaurantID, itemID, available)
	if err == nil {
		_ = r.client.Del(ctx, r.cacheKey(ListFilter{RestaurantID: restaurantID}), r.cacheKey(ListFilter{RestaurantID: restaurantID, CategoryID: updated.CategoryID})).Err()
	}
	return updated, err
}

func (r *CachedRepository) cacheKey(filter ListFilter) string {
	categoryID := strings.TrimSpace(filter.CategoryID)
	if categoryID == "" {
		categoryID = "all"
	}
	return fmt.Sprintf("%s:cache:menu:restaurant:%s:category:%s", r.keyPrefix, filter.RestaurantID, categoryID)
}

func (r *CachedRepository) debug(message string, args ...any) {
	if r.logger != nil {
		r.logger.Debug(message, args...)
	}
}
