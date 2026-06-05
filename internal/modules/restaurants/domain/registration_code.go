package domain

import "time"

const (
	RegistrationCodePurposeOwnerRegistration = "owner_registration"
)

type RegistrationCode struct {
	ID           string
	RestaurantID string
	StaffID      string
	CodeHash     string
	Purpose      string
	ExpiresAt    time.Time
	UsedAt       *time.Time
	CreatedAt    time.Time
}

func (c RegistrationCode) IsUsable(now time.Time) bool {
	return c.UsedAt == nil && now.Before(c.ExpiresAt)
}
