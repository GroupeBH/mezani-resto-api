package usecase

import (
	"context"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type AssignStaffRoleInput struct {
	RestaurantID string
	UserID       string
	RoleID       string
	FirstName    string
	LastName     string
	Email        string
	Phone        string
}

type AssignStaffRole struct {
	repository Repository
	ids        IDGenerator
}

func NewAssignStaffRole(repository Repository, ids IDGenerator) AssignStaffRole {
	return AssignStaffRole{
		repository: repository,
		ids:        ids,
	}
}

func (uc AssignStaffRole) Execute(ctx context.Context, input AssignStaffRoleInput) (domain.StaffMember, error) {
	if details := validateAssignStaffRole(input); details.HasAny() {
		return domain.StaffMember{}, details
	}

	member := domain.StaffMember{
		ID:           uc.ids.New("staff"),
		RestaurantID: strings.TrimSpace(input.RestaurantID),
		UserID:       strings.TrimSpace(input.UserID),
		RoleID:       strings.TrimSpace(input.RoleID),
		FirstName:    strings.TrimSpace(input.FirstName),
		LastName:     strings.TrimSpace(input.LastName),
		Email:        strings.TrimSpace(input.Email),
		Phone:        strings.TrimSpace(input.Phone),
		Status:       domain.StaffStatusActive,
		CreatedAt:    time.Now().UTC(),
	}

	return uc.repository.AssignStaffRole(ctx, member)
}

func validateAssignStaffRole(input AssignStaffRoleInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.UserID) == "" {
		details.Add("user_id", "user_id is required")
	}
	if strings.TrimSpace(input.RoleID) == "" {
		details.Add("role_id", "role_id is required")
	}
	if strings.TrimSpace(input.FirstName) == "" {
		details.Add("first_name", "first_name is required")
	}
	if strings.TrimSpace(input.LastName) == "" {
		details.Add("last_name", "last_name is required")
	}
	if strings.TrimSpace(input.Email) == "" {
		details.Add("email", "email is required")
	}

	return details
}
