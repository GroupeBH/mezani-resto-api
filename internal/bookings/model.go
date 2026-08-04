package bookings

import "time"

const (
	StatusPending   = "pending"
	StatusConfirmed = "confirmed"
	StatusSeated    = "seated"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

type Booking struct {
	ID             string    `json:"booking_id"`
	RestaurantID   string    `json:"restaurant_id"`
	Date           string    `json:"date"`
	Time           string    `json:"time"`
	TableNumber    string    `json:"table_number,omitempty"`
	NumberOfGuests int       `json:"number_of_guests"`
	GuestName      string    `json:"guest_name"`
	GuestPhone     string    `json:"guest_phone"`
	Status         string    `json:"status"`
	Message        string    `json:"message"`
	CreatedAt      time.Time `json:"created_at"`
}
