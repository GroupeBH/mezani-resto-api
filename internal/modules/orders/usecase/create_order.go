package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/orders/domain"
	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type ItemInput struct {
	ItemID   string
	Quantity int
}

type CreateOrderInput struct {
	RestaurantID    string
	Items           []ItemInput
	OrderType       string
	DeliveryAddress string
	TableNumber     string
	GuestDetails    customer.GuestDetails
}

type CreateOrder struct {
	ids       IDGenerator
	publisher OrderEventPublisher
}

type OrderEventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

type CreateOrderOption func(*CreateOrder)

func NewCreateOrder(ids IDGenerator, options ...CreateOrderOption) CreateOrder {
	uc := CreateOrder{ids: ids}
	for _, option := range options {
		option(&uc)
	}
	return uc
}

func WithOrderEventPublisher(publisher OrderEventPublisher) CreateOrderOption {
	return func(uc *CreateOrder) {
		uc.publisher = publisher
	}
}

func (uc CreateOrder) Execute(ctx context.Context, input CreateOrderInput) (domain.Order, error) {
	if details := validateCreate(input); details.HasAny() {
		return domain.Order{}, details
	}

	order := domain.Order{
		ID:          uc.ids.New("order"),
		Status:      domain.StatusPendingPayment,
		TotalAmount: estimateTotal(input.Items),
	}

	if uc.publisher != nil {
		if err := uc.publisher.Publish(ctx, domain.Event{
			Type:         domain.EventTypeOrderCreated,
			RestaurantID: input.RestaurantID,
			OrderID:      order.ID,
			Status:       order.Status,
			Message:      "order has been created and is pending payment",
			OccurredAt:   time.Now().UTC(),
		}); err != nil {
			return domain.Order{}, err
		}
	}

	return order, nil
}

func validateCreate(input CreateOrderInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if len(input.Items) == 0 {
		details.Add("items", "at least one item is required")
	}
	for index, item := range input.Items {
		if strings.TrimSpace(item.ItemID) == "" {
			details.Add(fmt.Sprintf("items[%d].item_id", index), "item_id is required")
		}
		if item.Quantity <= 0 {
			details.Add(fmt.Sprintf("items[%d].quantity", index), "quantity must be greater than zero")
		}
	}

	switch input.OrderType {
	case domain.TypeDelivery:
		if strings.TrimSpace(input.DeliveryAddress) == "" {
			details.Add("delivery_address", "delivery_address is required for delivery orders")
		}
	case domain.TypePickup:
	case domain.TypeTableOrder:
		if strings.TrimSpace(input.TableNumber) == "" {
			details.Add("table_number", "table_number is required for table orders")
		}
	default:
		details.Add("order_type", "must be delivery, pickup or table_order")
	}

	customer.ValidateGuestDetails(input.GuestDetails, details)

	return details
}

func estimateTotal(items []ItemInput) float64 {
	total := 0.0
	for _, item := range items {
		total += float64(item.Quantity) * 10.00
	}
	return total
}
