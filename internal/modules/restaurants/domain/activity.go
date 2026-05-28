package domain

const (
	ActivityTableBooking = "table_booking"
	ActivityDelivery     = "delivery"
	ActivityPickup       = "pickup"
	ActivityDineIn       = "dine_in"
	ActivityPOS          = "pos"
	ActivityStock        = "stock"
	ActivityReports      = "reports"
	ActivityPayments     = "payments"
)

type Activity struct {
	Code        string
	Name        string
	Description string
	Enabled     bool
}
