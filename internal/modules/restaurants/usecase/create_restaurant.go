package usecase

import (
	"context"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type CreateRestaurantInput struct {
	Name         string
	Slug         string
	Type         string
	Description  string
	Address      domain.Address
	Contact      domain.Contact
	InitialAdmin StaffInput
}

type StaffInput struct {
	UserID    string
	FirstName string
	LastName  string
	Email     string
	Phone     string
}

type CreateRestaurant struct {
	repository Repository
	ids        IDGenerator
}

func NewCreateRestaurant(repository Repository, ids IDGenerator) CreateRestaurant {
	return CreateRestaurant{
		repository: repository,
		ids:        ids,
	}
}

func (uc CreateRestaurant) Execute(ctx context.Context, input CreateRestaurantInput) (domain.Restaurant, error) {
	if details := validateCreate(input); details.HasAny() {
		return domain.Restaurant{}, details
	}

	now := time.Now().UTC()
	restaurant := domain.Restaurant{
		ID:          uc.ids.New("restaurant"),
		OwnerID:     strings.TrimSpace(input.InitialAdmin.UserID),
		Name:        strings.TrimSpace(input.Name),
		Slug:        strings.TrimSpace(input.Slug),
		Type:        strings.TrimSpace(input.Type),
		Description: strings.TrimSpace(input.Description),
		Address:     input.Address,
		Contact:     input.Contact,
		Status:      domain.StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	initialAdmin := domain.StaffMember{
		ID:           uc.ids.New("staff"),
		RestaurantID: restaurant.ID,
		UserID:       strings.TrimSpace(input.InitialAdmin.UserID),
		RoleID:       restaurant.ID + "_role_admin",
		GradeID:      restaurant.ID + "_grade_owner",
		FirstName:    strings.TrimSpace(input.InitialAdmin.FirstName),
		LastName:     strings.TrimSpace(input.InitialAdmin.LastName),
		Email:        strings.TrimSpace(input.InitialAdmin.Email),
		Phone:        strings.TrimSpace(input.InitialAdmin.Phone),
		Status:       domain.StaffStatusActive,
		CreatedAt:    now,
	}

	return uc.repository.Create(ctx, restaurant, initialAdmin)
}

func validateCreate(input CreateRestaurantInput) validation.Errors {
	details := validation.NewErrors()

	if strings.TrimSpace(input.Name) == "" {
		details.Add("name", "name is required")
	}
	if strings.TrimSpace(input.Slug) == "" {
		details.Add("slug", "slug is required")
	}
	if !domain.IsKnownType(strings.TrimSpace(input.Type)) {
		details.Add("type", "type must be restaurant, bar, club or other")
	}
	if strings.TrimSpace(input.Contact.Email) == "" {
		details.Add("contact.email", "contact email is required")
	}
	if strings.TrimSpace(input.Contact.Phone) == "" {
		details.Add("contact.phone", "contact phone is required")
	}
	validateInitialAdmin(input.InitialAdmin, details)

	return details
}

func validateInitialAdmin(input StaffInput, details validation.Errors) {
	if strings.TrimSpace(input.UserID) == "" {
		details.Add("initial_admin.user_id", "initial admin user_id is required")
	}
	if strings.TrimSpace(input.FirstName) == "" {
		details.Add("initial_admin.first_name", "initial admin first_name is required")
	}
	if strings.TrimSpace(input.LastName) == "" {
		details.Add("initial_admin.last_name", "initial admin last_name is required")
	}
	if strings.TrimSpace(input.Email) == "" {
		details.Add("initial_admin.email", "initial admin email is required")
	}
	if strings.TrimSpace(input.Phone) == "" {
		details.Add("initial_admin.phone", "initial admin phone is required")
	}
}
