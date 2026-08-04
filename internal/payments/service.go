package payments

import (
	"context"
	"strings"

	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type ProcessInput struct {
	EstablishmentID    string
	OrderID            string
	BookingID          string
	Amount             float64
	PaymentMethod      string
	TransactionDetails map[string]any
}

type Service struct {
	ids IDGenerator
}

func NewService(ids IDGenerator) *Service {
	return &Service{ids: ids}
}

func (s *Service) Process(_ context.Context, input ProcessInput) (Transaction, error) {
	if details := validateProcess(input); details.HasAny() {
		return Transaction{}, details
	}

	return Transaction{
		ID:              s.ids.New("txn"),
		EstablishmentID: strings.TrimSpace(input.EstablishmentID),
		Status:          StatusProcessing,
		Message:         "payment request accepted",
	}, nil
}

func validateProcess(input ProcessInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.EstablishmentID) == "" {
		details.Add("establishment_id", "establishment_id is required")
	}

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
