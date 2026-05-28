package domain

import "time"

const (
	EventTypeOrderCreated       = "order.created"
	EventTypeOrderStatusUpdated = "order.status_updated"
)

type Event struct {
	Type         string    `json:"type"`
	RestaurantID string    `json:"restaurant_id"`
	OrderID      string    `json:"order_id"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	OccurredAt   time.Time `json:"occurred_at"`
}
