package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/orders/domain"
	"mezani-resto-api/internal/shared/validation"
)

type GetOrderStatusInput struct {
	OrderID string
}

type GetOrderStatus struct{}

func NewGetOrderStatus() GetOrderStatus {
	return GetOrderStatus{}
}

func (uc GetOrderStatus) Execute(_ context.Context, input GetOrderStatusInput) (domain.Status, error) {
	if strings.TrimSpace(input.OrderID) == "" {
		details := validation.NewErrors()
		details.Add("order_id", "order_id is required")
		return domain.Status{}, details
	}

	return domain.Status{
		OrderID:              input.OrderID,
		Status:               domain.StatusReceived,
		EstimatedWaitMinutes: 25,
		Message:              "order has been received by the restaurant",
	}, nil
}
