package usecase

import (
	"context"
	"time"

	"mezani-resto-api/internal/modules/restaurants/domain"
)

type Repository interface {
	List(ctx context.Context, filter ListRestaurantsFilter) ([]domain.Restaurant, error)
	Get(ctx context.Context, id string) (domain.Restaurant, error)
	Create(ctx context.Context, restaurant domain.Restaurant, initialAdmin domain.StaffMember) (domain.Restaurant, error)
	ListRoles(ctx context.Context, restaurantID string) ([]domain.Role, error)
	ListGrades(ctx context.Context, restaurantID string) ([]domain.Grade, error)
	ListActivities(ctx context.Context, restaurantID string) ([]domain.Activity, error)
	ListStaff(ctx context.Context, restaurantID string) ([]domain.StaffMember, error)
	AssignStaffRole(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error)
	GetInitialAdmin(ctx context.Context, restaurantID string) (domain.StaffMember, error)
	CreateRegistrationCode(ctx context.Context, code domain.RegistrationCode) (domain.RegistrationCode, error)
	GetRegistrationCode(ctx context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (domain.RegistrationCode, error)
	MarkRegistrationCodeUsed(ctx context.Context, codeID string, usedAt time.Time) error
	RegisterStaff(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error)
	CreateStaffUser(ctx context.Context, member domain.StaffMember) (domain.StaffMember, error)
	GetStaffByPhone(ctx context.Context, restaurantID string, phone string) (domain.StaffMember, error)
}

type ListRestaurantsFilter struct {
	Status string
	Type   string
	Search string
}
