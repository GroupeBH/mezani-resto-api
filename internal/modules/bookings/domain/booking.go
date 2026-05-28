package domain

const StatusPending = "pending"

type Booking struct {
	ID      string
	Status  string
	Message string
}
