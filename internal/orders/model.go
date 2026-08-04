package orders

import "time"

const (
	TypeDelivery   = "delivery"
	TypePickup     = "pickup"
	TypeTableOrder = "table_order"

	StatusPendingPayment = "pending_payment"
	StatusReceived       = "received"
	StatusConfirmed      = "confirmed"
	StatusPreparing      = "preparing"
	StatusReady          = "ready"
	StatusInDelivery     = "in_delivery"
	StatusDelivered      = "delivered"
	StatusServed         = "served"
	StatusCancelled      = "cancelled"

	EventTypeOrderCreated       = "order.created"
	EventTypeOrderStatusUpdated = "order.status_updated"
)

type OrderItem struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
	Note     string `json:"note,omitempty"`
}

type Order struct {
	ID              string      `json:"order_id"`
	RestaurantID    string      `json:"restaurant_id"`
	ClientOrderID   string      `json:"client_order_id,omitempty"`
	Status          string      `json:"status"`
	TotalAmount     float64     `json:"total_amount"`
	OrderType       string      `json:"order_type"`
	DeliveryAddress string      `json:"delivery_address,omitempty"`
	TableNumber     string      `json:"table_number,omitempty"`
	Items           []OrderItem `json:"items"`
	GuestName       string      `json:"guest_name"`
	GuestPhone      string      `json:"guest_phone"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type Status struct {
	OrderID              string
	Status               string
	EstimatedWaitMinutes int
	Message              string
}

type Event struct {
	Type         string    `json:"type"`
	RestaurantID string    `json:"restaurant_id"`
	OrderID      string    `json:"order_id"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	OccurredAt   time.Time `json:"occurred_at"`
}

func IsKnownStatus(status string) bool {
	switch status {
	case StatusPendingPayment, StatusReceived, StatusConfirmed, StatusPreparing,
		StatusReady, StatusInDelivery, StatusDelivered, StatusServed, StatusCancelled:
		return true
	default:
		return false
	}
}
