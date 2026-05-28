package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type ListRolesInput struct {
	RestaurantID string
}

type ListRoles struct {
	repository Repository
}

func NewListRoles(repository Repository) ListRoles {
	return ListRoles{repository: repository}
}

func (uc ListRoles) Execute(ctx context.Context, input ListRolesInput) ([]domain.Role, error) {
	if strings.TrimSpace(input.RestaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return nil, details
	}

	return uc.repository.ListRoles(ctx, input.RestaurantID)
}
