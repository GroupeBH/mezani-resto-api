package usecase

import (
	"context"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/bookings/domain"
	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type CreateBookingInput struct {
	RestaurantID   string
	Date           string
	Time           string
	NumberOfGuests int
	GuestDetails   customer.GuestDetails
}

type CreateBooking struct {
	ids IDGenerator
}

func NewCreateBooking(ids IDGenerator) CreateBooking {
	return CreateBooking{ids: ids}
}

func (uc CreateBooking) Execute(_ context.Context, input CreateBookingInput) (domain.Booking, error) {
	if details := validateCreate(input); details.HasAny() {
		return domain.Booking{}, details
	}

	return domain.Booking{
		ID:      uc.ids.New("booking"),
		Status:  domain.StatusPending,
		Message: "booking request received and awaiting confirmation",
	}, nil
}

func validateCreate(input CreateBookingInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if _, err := time.Parse(time.DateOnly, input.Date); err != nil {
		details.Add("date", "date must use YYYY-MM-DD")
	}
	if _, err := time.Parse("15:04", input.Time); err != nil {
		details.Add("time", "time must use HH:MM")
	}
	if input.NumberOfGuests <= 0 {
		details.Add("number_of_guests", "must be greater than zero")
	}
	customer.ValidateGuestDetails(input.GuestDetails, details)

	return details
}
