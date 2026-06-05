package usecase

import (
	"context"
	"strings"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type ListGradesInput struct {
	RestaurantID string
}

type ListGrades struct {
	repository Repository
}

func NewListGrades(repository Repository) ListGrades {
	return ListGrades{repository: repository}
}

func (uc ListGrades) Execute(ctx context.Context, input ListGradesInput) ([]domain.Grade, error) {
	if strings.TrimSpace(input.RestaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return nil, details
	}

	return uc.repository.ListGrades(ctx, input.RestaurantID)
}
