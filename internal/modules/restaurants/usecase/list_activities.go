package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type ListActivitiesInput struct {
	RestaurantID string
}

type ListActivities struct {
	repository Repository
}

func NewListActivities(repository Repository) ListActivities {
	return ListActivities{repository: repository}
}

func (uc ListActivities) Execute(ctx context.Context, input ListActivitiesInput) ([]domain.Activity, error) {
	if strings.TrimSpace(input.RestaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return nil, details
	}

	return uc.repository.ListActivities(ctx, input.RestaurantID)
}
