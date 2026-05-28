package usecase

import (
	"context"

	"mezani-resto-api/internal/modules/restaurants/domain"
)

type Repository interface {
	List(ctx context.Context, filter ListRestaurantsFilter) ([]domain.Restaurant, error)
	Get(ctx context.Context, id string) (domain.Restaurant, error)
	Create(ctx context.Context, restaurant domain.Restaurant, initialAdmin domain.StaffMember) (domain.Restaurant, error)
	ListRoles(ctx context.Context, restaurantID string) ([]domain.Role, error)
	ListActivities(ctx context.Context, restaurantID string) ([]domain.Activity, error)
	ListStaff(ctx context.Context, restaurantID string) ([]domain.StaffMember, error)
	AssignStaffRole(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error)
}

type ListRestaurantsFilter struct {
	Status string
	Type   string
	Search string
}
