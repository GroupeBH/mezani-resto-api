package usecase

import (
	"context"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/orders/domain"
	"mezani-resto-api/internal/shared/validation"
)

type UpdateOrderStatusInput struct {
	RestaurantID string
	OrderID      string
	Status       string
	Message      string
}

type UpdateOrderStatus struct {
	publisher OrderEventPublisher
}

func NewUpdateOrderStatus(publisher OrderEventPublisher) UpdateOrderStatus {
	return UpdateOrderStatus{publisher: publisher}
}

func (uc UpdateOrderStatus) Execute(ctx context.Context, input UpdateOrderStatusInput) (domain.Event, error) {
	if details := validateUpdateStatus(input); details.HasAny() {
		return domain.Event{}, details
	}
	if uc.publisher == nil {
		return domain.Event{}, ErrRealtimeUnavailable
	}

	event := domain.Event{
		Type:         domain.EventTypeOrderStatusUpdated,
		RestaurantID: input.RestaurantID,
		OrderID:      input.OrderID,
		Status:       input.Status,
		Message:      input.Message,
		OccurredAt:   time.Now().UTC(),
	}
	if event.Message == "" {
		event.Message = "order status updated"
	}

	if err := uc.publisher.Publish(ctx, event); err != nil {
		return domain.Event{}, err
	}

	return event, nil
}

func validateUpdateStatus(input UpdateOrderStatusInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.OrderID) == "" {
		details.Add("order_id", "order_id is required")
	}
	if !domain.IsKnownStatus(input.Status) {
		details.Add("status", "status is not supported")
	}

	return details
}
