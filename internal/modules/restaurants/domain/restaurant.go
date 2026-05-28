package domain

import "time"

const (
	TypeRestaurant = "restaurant"
	TypeBar        = "bar"
	TypeClub       = "club"
	TypeOther      = "other"

	StatusDraft     = "draft"
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

type Restaurant struct {
	ID          string
	OwnerID     string
	Name        string
	Slug        string
	Type        string
	Description string
	Address     Address
	Contact     Contact
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Address struct {
	Line1      string
	City       string
	Country    string
	PostalCode string
}

type Contact struct {
	Email string
	Phone string
}

func IsKnownType(value string) bool {
	switch value {
	case TypeRestaurant, TypeBar, TypeClub, TypeOther:
		return true
	default:
		return false
	}
}

func IsKnownStatus(value string) bool {
	switch value {
	case StatusDraft, StatusActive, StatusSuspended:
		return true
	default:
		return false
	}
}
