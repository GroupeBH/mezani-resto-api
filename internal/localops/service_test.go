package localops

import (
	"context"
	"fmt"
	"testing"
)

type testIDs struct{ next int }

func (g *testIDs) New(prefix string) string { g.next++; return fmt.Sprintf("%s_%d", prefix, g.next) }

func TestMixedCurrencySaleCreatesDebtAndUpdatesCash(t *testing.T) {
	service := NewService(&testIDs{})
	ctx := context.Background()
	session, err := service.OpenCash(ctx, OpenCashInput{RestaurantID: "resto_1", Opening: MoneyBalance{CDF: 10000, USD: 5}, ActorID: "staff_1"})
	if err != nil {
		t.Fatal(err)
	}

	sale, debt, err := service.RecordSale(ctx, RecordSaleInput{
		RestaurantID: "resto_1", CashSessionID: session.ID, IdempotencyKey: "offline_1",
		TotalAmount: 30000, TotalCurrency: "CDF", CDFPerUSD: 2800,
		Tenders:  []Tender{{Method: "cash", Currency: "CDF", Amount: 10000}, {Method: "mobile_money", Currency: "USD", Amount: 5, Provider: "mpesa", Reference: "MP-1"}},
		Customer: &Customer{Name: "Amina", Phone: "+243810000000"}, ActorID: "staff_1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sale.PaidAmount != 24000 || sale.CreditAmount != 6000 {
		t.Fatalf("unexpected sale totals: %+v", sale)
	}
	if debt == nil || debt.Balance != 6000 {
		t.Fatalf("expected a 6000 CDF debt, got %+v", debt)
	}

	current, err := service.CurrentCash(ctx, "resto_1")
	if err != nil {
		t.Fatal(err)
	}
	if current.ExpectedBalance.CDF != 20000 || current.ExpectedBalance.USD != 5 {
		t.Fatalf("unexpected expected cash: %+v", current.ExpectedBalance)
	}

	replayed, _, err := service.RecordSale(ctx, RecordSaleInput{RestaurantID: "resto_1", CashSessionID: session.ID, IdempotencyKey: "offline_1", TotalAmount: 1, TotalCurrency: "CDF"})
	if err != nil || replayed.ID != sale.ID {
		t.Fatalf("idempotent replay should return the first sale, got %+v err=%v", replayed, err)
	}
}

func TestLossMovementRequiresReasonAndUpdatesStock(t *testing.T) {
	service := NewService(&testIDs{})
	ctx := context.Background()
	item, err := service.CreateStockItem(ctx, CreateStockItemInput{RestaurantID: "resto_1", Name: "Primus", Category: "Boissons", SaleUnit: "casier", BaseUnit: "bouteille", UnitsPerSaleUnit: 24, Quantity: 48, AlertQuantity: 12, ActorID: "staff_1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.MoveStock(ctx, MoveStockInput{RestaurantID: "resto_1", ItemID: item.ID, Type: "breakage", Quantity: 2, ActorID: "staff_1"}); err == nil {
		t.Fatal("expected breakage without reason to fail")
	}
	movement, err := service.MoveStock(ctx, MoveStockInput{RestaurantID: "resto_1", ItemID: item.ID, Type: "breakage", Quantity: 2, Reason: "Bouteilles cassees au service", ActorID: "staff_1"})
	if err != nil {
		t.Fatal(err)
	}
	if movement.NewStock != 46 {
		t.Fatalf("expected stock 46, got %v", movement.NewStock)
	}
}
