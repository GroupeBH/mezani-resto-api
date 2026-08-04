package orders

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/redis/go-redis/v9"
)

type RedisEventBus struct {
	client    *redis.Client
	keyPrefix string
	logger    *slog.Logger
}

func NewRedisEventBus(client *redis.Client, keyPrefix string, logger *slog.Logger) *RedisEventBus {
	return &RedisEventBus{client: client, keyPrefix: strings.TrimSuffix(keyPrefix, ":"), logger: logger}
}

func (b *RedisEventBus) Publish(ctx context.Context, event Event) error {
	if b.client == nil {
		return nil
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := b.client.Publish(ctx, b.channel(event.RestaurantID, event.OrderID), payload).Err(); err != nil {
		b.warn("order realtime publish failed", "error", err, "order_id", event.OrderID)
		return err
	}
	return nil
}

func (b *RedisEventBus) Subscribe(ctx context.Context, restaurantID string, orderID string) (<-chan Event, func() error, error) {
	pubsub := b.client.Subscribe(ctx, b.channel(restaurantID, orderID))
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, nil, err
	}

	output := make(chan Event, 16)
	messages := pubsub.Channel()
	go func() {
		defer close(output)
		defer func() { _ = pubsub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case message, ok := <-messages:
				if !ok {
					return
				}
				var event Event
				if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
					b.warn("order realtime payload decode failed", "error", err)
					continue
				}
				select {
				case output <- event:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return output, pubsub.Close, nil
}

func (b *RedisEventBus) channel(restaurantID string, orderID string) string {
	return fmt.Sprintf("%s:realtime:orders:restaurant:%s:order:%s", b.keyPrefix, restaurantID, orderID)
}

func (b *RedisEventBus) warn(message string, args ...any) {
	if b.logger != nil {
		b.logger.Warn(message, args...)
	}
}
