package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type GetRestaurantInput struct {
	RestaurantID string
}

type GetRestaurant struct {
	repository Repository
}

func NewGetRestaurant(repository Repository) GetRestaurant {
	return GetRestaurant{repository: repository}
}

func (uc GetRestaurant) Execute(ctx context.Context, input GetRestaurantInput) (domain.Restaurant, error) {
	if strings.TrimSpace(input.RestaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return domain.Restaurant{}, details
	}

	return uc.repository.Get(ctx, input.RestaurantID)
}
