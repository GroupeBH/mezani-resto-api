package domain

import "time"

const (
	StaffStatusActive  = "active"
	StaffStatusInvited = "invited"
	StaffStatusBlocked = "blocked"
)

type StaffMember struct {
	ID           string
	RestaurantID string
	UserID       string
	RoleID       string
	FirstName    string
	LastName     string
	Email        string
	Phone        string
	Status       string
	CreatedAt    time.Time
}
