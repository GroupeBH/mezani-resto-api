package domain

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
)

func IsKnownStatus(status string) bool {
	switch status {
	case StatusPendingPayment,
		StatusReceived,
		StatusConfirmed,
		StatusPreparing,
		StatusReady,
		StatusInDelivery,
		StatusDelivered,
		StatusServed,
		StatusCancelled:
		return true
	default:
		return false
	}
}

type Order struct {
	ID          string
	Status      string
	TotalAmount float64
}

type Status struct {
	OrderID              string
	Status               string
	EstimatedWaitMinutes int
	Message              string
}
