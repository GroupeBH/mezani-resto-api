package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type ListStaffInput struct {
	RestaurantID string
}

type ListStaff struct {
	repository Repository
}

func NewListStaff(repository Repository) ListStaff {
	return ListStaff{repository: repository}
}

func (uc ListStaff) Execute(ctx context.Context, input ListStaffInput) ([]domain.StaffMember, error) {
	if strings.TrimSpace(input.RestaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return nil, details
	}

	return uc.repository.ListStaff(ctx, input.RestaurantID)
}
