package orders

import (
	"context"
	"fmt"
	"testing"

	"mezani-resto-api/internal/shared/customer"
)

type orderTestIDs struct{ next int }

func (g *orderTestIDs) New(prefix string) string {
	g.next++
	return fmt.Sprintf("%s_%d", prefix, g.next)
}

func TestCreateIsIdempotentAndStatusTransitionsAreStored(t *testing.T) {
	service := NewService(&orderTestIDs{}, nil)
	input := CreateInput{RestaurantID: "resto_1", ClientOrderID: "device-order-1", OrderType: TypeTableOrder, TableNumber: "T4", Items: []ItemInput{{ItemID: "item_1", Quantity: 2, Note: "sans piment"}}, GuestDetails: customer.GuestDetails{FirstName: "Client", LastName: "Comptoir", Email: "client@example.com", Phone: "+243810000000"}}
	first, err := service.Create(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(context.Background(), input)
	if err != nil || first.ID != second.ID {
		t.Fatalf("expected idempotent create, got first=%+v second=%+v err=%v", first, second, err)
	}

	if _, err := service.UpdateStatus(context.Background(), UpdateStatusInput{RestaurantID: "resto_1", OrderID: first.ID, Status: StatusPreparing}); err != nil {
		t.Fatal(err)
	}
	status, err := service.GetStatus(context.Background(), StatusInput{RestaurantID: "resto_1", OrderID: first.ID})
	if err != nil || status.Status != StatusPreparing {
		t.Fatalf("expected preparing status, got %+v err=%v", status, err)
	}
	if len(service.List(context.Background(), "resto_1")) != 1 {
		t.Fatal("idempotent create must store one order")
	}
}

func TestOrderCannotSkipFromReceivedToReady(t *testing.T) {
	service := NewService(&orderTestIDs{}, nil)
	order, err := service.Create(context.Background(), CreateInput{RestaurantID: "resto_1", OrderType: TypePickup, Items: []ItemInput{{ItemID: "item_1", Quantity: 1}}, GuestDetails: customer.GuestDetails{FirstName: "A", LastName: "B", Email: "a@example.com", Phone: "+243810000001"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateStatus(context.Background(), UpdateStatusInput{RestaurantID: "resto_1", OrderID: order.ID, Status: StatusReady}); err != ErrInvalidTransition {
		t.Fatalf("expected invalid transition, got %v", err)
	}
}
