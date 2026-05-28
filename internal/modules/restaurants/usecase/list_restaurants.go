package usecase

import (
	"context"

	"mezani-resto-api/internal/modules/restaurants/domain"
)

type ListRestaurants struct {
	repository Repository
}

func NewListRestaurants(repository Repository) ListRestaurants {
	return ListRestaurants{repository: repository}
}

func (uc ListRestaurants) Execute(ctx context.Context, filter ListRestaurantsFilter) ([]domain.Restaurant, error) {
	return uc.repository.List(ctx, filter)
}
