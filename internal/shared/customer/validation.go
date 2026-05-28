package customer

import (
	"strings"

	"mezani-resto-api/internal/shared/validation"
)

func ValidateGuestDetails(guest GuestDetails, details validation.Errors) {
	if strings.TrimSpace(guest.FirstName) == "" {
		details.Add("guest_details.first_name", "first_name is required")
	}
	if strings.TrimSpace(guest.LastName) == "" {
		details.Add("guest_details.last_name", "last_name is required")
	}
	if strings.TrimSpace(guest.Email) == "" {
		details.Add("guest_details.email", "email is required")
	}
	if strings.TrimSpace(guest.Phone) == "" {
		details.Add("guest_details.phone", "phone is required")
	}
}
