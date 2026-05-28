package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/payments/domain"
	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type ProcessPaymentInput struct {
	OrderID            string
	BookingID          string
	Amount             float64
	PaymentMethod      string
	TransactionDetails map[string]any
}

type ProcessPayment struct {
	ids IDGenerator
}

func NewProcessPayment(ids IDGenerator) ProcessPayment {
	return ProcessPayment{ids: ids}
}

func (uc ProcessPayment) Execute(_ context.Context, input ProcessPaymentInput) (domain.Transaction, error) {
	if details := validateProcess(input); details.HasAny() {
		return domain.Transaction{}, details
	}

	return domain.Transaction{
		ID:      uc.ids.New("txn"),
		Status:  domain.StatusProcessing,
		Message: "payment request accepted",
	}, nil
}

func validateProcess(input ProcessPaymentInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.OrderID) == "" && strings.TrimSpace(input.BookingID) == "" {
		details.Add("target", "order_id or booking_id is required")
	}
	if input.Amount <= 0 {
		details.Add("amount", "must be greater than zero")
	}
	if strings.TrimSpace(input.PaymentMethod) == "" {
		details.Add("payment_method", "payment_method is required")
	}

	return details
}
