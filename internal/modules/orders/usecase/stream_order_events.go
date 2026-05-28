package usecase

import (
	"context"
	"errors"
	"strings"

	"mezani-resto-api/internal/modules/orders/domain"
	"mezani-resto-api/internal/shared/validation"
)

var ErrRealtimeUnavailable = errors.New("order realtime is unavailable")

type OrderEventSubscriber interface {
	Subscribe(ctx context.Context, restaurantID string, orderID string) (<-chan domain.Event, func() error, error)
}

type StreamOrderEventsInput struct {
	RestaurantID string
	OrderID      string
}

type StreamOrderEvents struct {
	subscriber OrderEventSubscriber
}

func NewStreamOrderEvents(subscriber OrderEventSubscriber) StreamOrderEvents {
	return StreamOrderEvents{subscriber: subscriber}
}

func (uc StreamOrderEvents) Execute(ctx context.Context, input StreamOrderEventsInput) (<-chan domain.Event, func() error, error) {
	if details := validateStream(input); details.HasAny() {
		return nil, nil, details
	}
	if uc.subscriber == nil {
		return nil, nil, ErrRealtimeUnavailable
	}

	return uc.subscriber.Subscribe(ctx, input.RestaurantID, input.OrderID)
}

func validateStream(input StreamOrderEventsInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.OrderID) == "" {
		details.Add("order_id", "order_id is required")
	}

	return details
}
