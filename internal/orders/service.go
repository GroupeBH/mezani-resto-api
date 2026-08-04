package orders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

var (
	ErrRealtimeUnavailable = errors.New("order realtime is unavailable")
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvalidTransition   = errors.New("invalid order status transition")
)

type IDGenerator interface {
	New(prefix string) string
}

type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(ctx context.Context, restaurantID string, orderID string) (<-chan Event, func() error, error)
}

type ItemInput struct {
	ItemID   string
	Quantity int
	Note     string
}

type CreateInput struct {
	RestaurantID    string
	Items           []ItemInput
	OrderType       string
	DeliveryAddress string
	TableNumber     string
	GuestDetails    customer.GuestDetails
	ClientOrderID   string
}

type StatusInput struct {
	RestaurantID string
	OrderID      string
}

type StreamInput struct {
	RestaurantID string
	OrderID      string
}

type UpdateStatusInput struct {
	RestaurantID string
	OrderID      string
	Status       string
	Message      string
}

type Service struct {
	ids      IDGenerator
	eventBus EventBus
	mu       sync.RWMutex
	orders   map[string][]Order
}

func NewService(ids IDGenerator, eventBus EventBus) *Service {
	return &Service{ids: ids, eventBus: eventBus, orders: make(map[string][]Order)}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Order, error) {
	if details := validateCreate(input); details.HasAny() {
		return Order{}, details
	}

	s.mu.Lock()
	if input.ClientOrderID != "" {
		for _, existing := range s.orders[input.RestaurantID] {
			if existing.ClientOrderID == input.ClientOrderID {
				s.mu.Unlock()
				return existing, nil
			}
		}
	}
	now := time.Now().UTC()
	items := make([]OrderItem, 0, len(input.Items))
	for _, item := range input.Items {
		items = append(items, OrderItem{ItemID: item.ItemID, Quantity: item.Quantity, Note: strings.TrimSpace(item.Note)})
	}
	order := Order{
		ID: s.ids.New("order"), RestaurantID: input.RestaurantID, ClientOrderID: strings.TrimSpace(input.ClientOrderID),
		Status: StatusReceived, TotalAmount: estimateTotal(input.Items), OrderType: input.OrderType,
		DeliveryAddress: input.DeliveryAddress, TableNumber: input.TableNumber, Items: items,
		GuestName:  strings.TrimSpace(input.GuestDetails.FirstName + " " + input.GuestDetails.LastName),
		GuestPhone: input.GuestDetails.Phone, CreatedAt: now, UpdatedAt: now,
	}
	s.orders[input.RestaurantID] = append(s.orders[input.RestaurantID], order)
	s.mu.Unlock()
	if s.eventBus != nil {
		if err := s.eventBus.Publish(ctx, Event{
			Type:         EventTypeOrderCreated,
			RestaurantID: input.RestaurantID,
			OrderID:      order.ID,
			Status:       order.Status,
			Message:      "order has been received by the restaurant",
			OccurredAt:   now,
		}); err != nil {
			return Order{}, err
		}
	}

	return order, nil
}

func (s *Service) List(_ context.Context, restaurantID string) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Order(nil), s.orders[restaurantID]...)
}

func (s *Service) GetStatus(_ context.Context, input StatusInput) (Status, error) {
	if strings.TrimSpace(input.OrderID) == "" {
		details := validation.NewErrors()
		details.Add("order_id", "order_id is required")
		return Status{}, details
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, order := range s.orders[input.RestaurantID] {
		if order.ID == input.OrderID {
			return Status{OrderID: order.ID, Status: order.Status, EstimatedWaitMinutes: 25, Message: "order status loaded"}, nil
		}
	}
	return Status{}, ErrOrderNotFound
}

func (s *Service) Stream(ctx context.Context, input StreamInput) (<-chan Event, func() error, error) {
	if details := validateStream(input); details.HasAny() {
		return nil, nil, details
	}
	if s.eventBus == nil {
		return nil, nil, ErrRealtimeUnavailable
	}
	return s.eventBus.Subscribe(ctx, input.RestaurantID, input.OrderID)
}

func (s *Service) UpdateStatus(ctx context.Context, input UpdateStatusInput) (Event, error) {
	if details := validateUpdateStatus(input); details.HasAny() {
		return Event{}, details
	}
	s.mu.Lock()
	var order *Order
	for index := range s.orders[input.RestaurantID] {
		if s.orders[input.RestaurantID][index].ID == input.OrderID {
			order = &s.orders[input.RestaurantID][index]
			break
		}
	}
	if order == nil {
		s.mu.Unlock()
		return Event{}, ErrOrderNotFound
	}
	if !canTransition(order.Status, input.Status) {
		s.mu.Unlock()
		return Event{}, ErrInvalidTransition
	}
	order.Status = input.Status
	order.UpdatedAt = time.Now().UTC()
	s.mu.Unlock()

	event := Event{
		Type:         EventTypeOrderStatusUpdated,
		RestaurantID: input.RestaurantID,
		OrderID:      input.OrderID,
		Status:       input.Status,
		Message:      input.Message,
		OccurredAt:   time.Now().UTC(),
	}
	if event.Message == "" {
		event.Message = "order status updated"
	}
	if s.eventBus != nil {
		if err := s.eventBus.Publish(ctx, event); err != nil {
			return Event{}, err
		}
	}

	return event, nil
}

func canTransition(current string, next string) bool {
	if next == StatusCancelled {
		return current != StatusServed && current != StatusDelivered && current != StatusCancelled
	}
	switch current {
	case StatusPendingPayment:
		return next == StatusReceived || next == StatusConfirmed
	case StatusReceived:
		return next == StatusConfirmed || next == StatusPreparing
	case StatusConfirmed:
		return next == StatusPreparing
	case StatusPreparing:
		return next == StatusReady
	case StatusReady:
		return next == StatusServed || next == StatusInDelivery
	case StatusInDelivery:
		return next == StatusDelivered
	default:
		return false
	}
}

func validateCreate(input CreateInput) validation.Errors {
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
	case TypeDelivery:
		if strings.TrimSpace(input.DeliveryAddress) == "" {
			details.Add("delivery_address", "delivery_address is required for delivery orders")
		}
	case TypePickup:
	case TypeTableOrder:
		if strings.TrimSpace(input.TableNumber) == "" {
			details.Add("table_number", "table_number is required for table orders")
		}
	default:
		details.Add("order_type", "must be delivery, pickup or table_order")
	}
	customer.ValidateGuestDetails(input.GuestDetails, details)
	return details
}

func validateStream(input StreamInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.OrderID) == "" {
		details.Add("order_id", "order_id is required")
	}
	return details
}

func validateUpdateStatus(input UpdateStatusInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.OrderID) == "" {
		details.Add("order_id", "order_id is required")
	}
	if !IsKnownStatus(input.Status) {
		details.Add("status", "status is not supported")
	}
	return details
}

func estimateTotal(items []ItemInput) float64 {
	total := 0.0
	for _, item := range items {
		total += float64(item.Quantity) * 10
	}
	return total
}
