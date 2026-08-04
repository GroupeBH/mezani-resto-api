package bookings

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"mezani-resto-api/internal/shared/customer"
	"mezani-resto-api/internal/shared/validation"
)

var (
	ErrNotFound = errors.New("booking not found")
	ErrConflict = errors.New("booking conflict")
)

type IDGenerator interface {
	New(prefix string) string
}

type CreateInput struct {
	RestaurantID   string
	Date           string
	Time           string
	TableNumber    string
	NumberOfGuests int
	GuestDetails   customer.GuestDetails
}

type UpdateStatusInput struct {
	RestaurantID string
	BookingID    string
	Status       string
}

type Service struct {
	ids      IDGenerator
	mu       sync.RWMutex
	bookings map[string][]Booking
}

func NewService(ids IDGenerator) *Service {
	return &Service{ids: ids, bookings: make(map[string][]Booking)}
}

func (s *Service) Create(_ context.Context, input CreateInput) (Booking, error) {
	if details := validateCreate(input); details.HasAny() {
		return Booking{}, details
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	tableNumber := strings.TrimSpace(input.TableNumber)
	for _, existing := range s.bookings[input.RestaurantID] {
		if tableNumber != "" && existing.TableNumber == tableNumber && existing.Date == input.Date && existing.Time == input.Time && existing.Status != StatusCancelled {
			return Booking{}, ErrConflict
		}
	}
	booking := Booking{ID: s.ids.New("booking"), RestaurantID: input.RestaurantID, Date: input.Date, Time: input.Time, TableNumber: tableNumber, NumberOfGuests: input.NumberOfGuests, GuestName: strings.TrimSpace(input.GuestDetails.FirstName + " " + input.GuestDetails.LastName), GuestPhone: input.GuestDetails.Phone, Status: StatusPending, Message: "booking request received and awaiting confirmation", CreatedAt: time.Now().UTC()}
	s.bookings[input.RestaurantID] = append(s.bookings[input.RestaurantID], booking)
	return booking, nil
}

func (s *Service) List(_ context.Context, restaurantID string) []Booking {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Booking(nil), s.bookings[restaurantID]...)
}

func (s *Service) UpdateStatus(_ context.Context, input UpdateStatusInput) (Booking, error) {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.BookingID) == "" {
		details.Add("booking_id", "booking_id is required")
	}
	if !isKnownStatus(input.Status) {
		details.Add("status", "must be confirmed, seated, completed or cancelled")
	}
	if details.HasAny() {
		return Booking{}, details
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.bookings[input.RestaurantID] {
		booking := &s.bookings[input.RestaurantID][index]
		if booking.ID != input.BookingID {
			continue
		}
		if !canTransition(booking.Status, input.Status) {
			return Booking{}, ErrConflict
		}
		booking.Status = input.Status
		booking.Message = "booking status updated"
		return *booking, nil
	}
	return Booking{}, ErrNotFound
}

func isKnownStatus(status string) bool {
	switch status {
	case StatusConfirmed, StatusSeated, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}

func canTransition(current, next string) bool {
	if current == next {
		return true
	}
	switch current {
	case StatusPending:
		return next == StatusConfirmed || next == StatusCancelled
	case StatusConfirmed:
		return next == StatusSeated || next == StatusCancelled
	case StatusSeated:
		return next == StatusCompleted
	default:
		return false
	}
}

func validateCreate(input CreateInput) validation.Errors {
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
