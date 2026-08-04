package bookings

import (
	"context"
	"errors"
	"testing"

	"mezani-resto-api/internal/shared/customer"
)

type bookingIDs struct{ value string }

func (ids bookingIDs) New(string) string { return ids.value }

func TestBookingLifecycleAndTableConflict(t *testing.T) {
	service := NewService(bookingIDs{value: "booking_1"})
	input := CreateInput{
		RestaurantID: "resto_1", Date: "2026-08-01", Time: "19:30", TableNumber: "T4", NumberOfGuests: 4,
		GuestDetails: customer.GuestDetails{FirstName: "Amina", LastName: "K.", Phone: "+243810000000"},
	}
	created, err := service.Create(context.Background(), input)
	if err != nil || created.TableNumber != "T4" {
		t.Fatalf("create booking: %#v, %v", created, err)
	}
	if _, err := service.Create(context.Background(), input); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected table conflict, got %v", err)
	}
	confirmed, err := service.UpdateStatus(context.Background(), UpdateStatusInput{RestaurantID: "resto_1", BookingID: created.ID, Status: StatusConfirmed})
	if err != nil || confirmed.Status != StatusConfirmed {
		t.Fatalf("confirm booking: %#v, %v", confirmed, err)
	}
	if _, err := service.UpdateStatus(context.Background(), UpdateStatusInput{RestaurantID: "resto_1", BookingID: created.ID, Status: StatusCompleted}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected transition conflict, got %v", err)
	}
}
