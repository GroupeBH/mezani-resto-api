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
	GradeID      string
	GradeName    string
	FirstName    string
	LastName     string
	Email        string
	Username     string
	Phone        string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
	RegisteredAt *time.Time
	UpdatedAt    time.Time
}
