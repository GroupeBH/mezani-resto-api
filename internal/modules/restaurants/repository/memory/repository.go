package memory

import (
	"context"
	"strings"
	"sync"
	"time"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/modules/restaurants/usecase"
)

type Repository struct {
	mu          sync.RWMutex
	restaurants map[string]domain.Restaurant
	roles       map[string][]domain.Role
	activities  map[string][]domain.Activity
	staff       map[string][]domain.StaffMember
}

func NewRepository() *Repository {
	now := time.Now().UTC()
	restaurant := domain.Restaurant{
		ID:          "restaurant_demo",
		OwnerID:     "owner_demo",
		Name:        "MEZANI Demo Restaurant",
		Slug:        "mezani-demo",
		Type:        domain.TypeRestaurant,
		Description: "Demo establishment for MEZANI Resto integrations.",
		Address: domain.Address{
			Line1:   "1 Avenue Demo",
			City:    "Kinshasa",
			Country: "CD",
		},
		Contact: domain.Contact{
			Email: "demo@mezani.app",
			Phone: "+243000000000",
		},
		Status:    domain.StatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	repository := &Repository{
		restaurants: map[string]domain.Restaurant{
			restaurant.ID: restaurant,
		},
		roles:      make(map[string][]domain.Role),
		activities: make(map[string][]domain.Activity),
		staff:      make(map[string][]domain.StaffMember),
	}
	repository.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	repository.activities[restaurant.ID] = defaultActivities()
	repository.staff[restaurant.ID] = []domain.StaffMember{
		{
			ID:           restaurant.ID + "_staff_admin",
			RestaurantID: restaurant.ID,
			UserID:       "user_demo_admin",
			RoleID:       restaurant.ID + "_role_admin",
			FirstName:    "Demo",
			LastName:     "Admin",
			Email:        "admin@mezani.app",
			Phone:        "+243000000001",
			Status:       domain.StaffStatusActive,
			CreatedAt:    now,
		},
	}

	return repository
}

func (r *Repository) List(_ context.Context, filter usecase.ListRestaurantsFilter) ([]domain.Restaurant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	restaurants := make([]domain.Restaurant, 0, len(r.restaurants))
	search := strings.ToLower(strings.TrimSpace(filter.Search))

	for _, restaurant := range r.restaurants {
		if filter.Status != "" && restaurant.Status != filter.Status {
			continue
		}
		if filter.Type != "" && restaurant.Type != filter.Type {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(restaurant.Name), search) && !strings.Contains(strings.ToLower(restaurant.Slug), search) {
			continue
		}
		restaurants = append(restaurants, restaurant)
	}

	return restaurants, nil
}

func (r *Repository) Get(_ context.Context, id string) (domain.Restaurant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	restaurant, ok := r.restaurants[id]
	if !ok {
		return domain.Restaurant{}, usecase.ErrRestaurantNotFound
	}

	return restaurant, nil
}

func (r *Repository) Create(_ context.Context, restaurant domain.Restaurant, initialAdmin domain.StaffMember) (domain.Restaurant, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.restaurants[restaurant.ID] = restaurant
	r.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	r.activities[restaurant.ID] = defaultActivities()
	r.staff[restaurant.ID] = []domain.StaffMember{initialAdmin}

	return restaurant, nil
}

func (r *Repository) ListRoles(_ context.Context, restaurantID string) ([]domain.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roles, ok := r.roles[restaurantID]
	if !ok {
		return nil, usecase.ErrRestaurantNotFound
	}

	return append([]domain.Role(nil), roles...), nil
}

func (r *Repository) ListActivities(_ context.Context, restaurantID string) ([]domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	activities, ok := r.activities[restaurantID]
	if !ok {
		return nil, usecase.ErrRestaurantNotFound
	}

	return append([]domain.Activity(nil), activities...), nil
}

func (r *Repository) ListStaff(_ context.Context, restaurantID string) ([]domain.StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	staff, ok := r.staff[restaurantID]
	if !ok {
		return nil, usecase.ErrRestaurantNotFound
	}

	return append([]domain.StaffMember(nil), staff...), nil
}

func (r *Repository) AssignStaffRole(_ context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantNotFound
	}
	if !r.roleExists(member.RestaurantID, member.RoleID) {
		return domain.StaffMember{}, usecase.ErrRestaurantRoleNotFound
	}

	members := r.staff[member.RestaurantID]
	for index, existing := range members {
		if existing.UserID == member.UserID {
			member.ID = existing.ID
			member.CreatedAt = existing.CreatedAt
			members[index] = member
			r.staff[member.RestaurantID] = members
			return member, nil
		}
	}

	r.staff[member.RestaurantID] = append(members, member)
	return member, nil
}

func (r *Repository) roleExists(restaurantID string, roleID string) bool {
	for _, role := range r.roles[restaurantID] {
		if role.ID == roleID {
			return true
		}
	}
	return false
}

func defaultRoles(restaurantID string) []domain.Role {
	return []domain.Role{
		{
			ID:           restaurantID + "_role_admin",
			RestaurantID: restaurantID,
			Name:         "Administrateur",
			Description:  "Full restaurant administration access.",
			Permissions: []string{
				domain.PermissionRestaurantManage,
				domain.PermissionMenuManage,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
				domain.PermissionStockManage,
				domain.PermissionReportsRead,
				domain.PermissionStaffManage,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_manager",
			RestaurantID: restaurantID,
			Name:         "Manager",
			Description:  "Operational management access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionMenuManage,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
				domain.PermissionReportsRead,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_waiter",
			RestaurantID: restaurantID,
			Name:         "Serveur",
			Description:  "POS and table service access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionOrdersManage,
				domain.PermissionBookingsManage,
			},
			IsSystem: true,
		},
		{
			ID:           restaurantID + "_role_kitchen",
			RestaurantID: restaurantID,
			Name:         "Cuisine",
			Description:  "Kitchen order workflow access.",
			Permissions: []string{
				domain.PermissionRestaurantRead,
				domain.PermissionOrdersManage,
			},
			IsSystem: true,
		},
	}
}

func defaultActivities() []domain.Activity {
	return []domain.Activity{
		{
			Code:        domain.ActivityTableBooking,
			Name:        "Reservations",
			Description: "Table booking and scheduling.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityDelivery,
			Name:        "Delivery",
			Description: "Delivery orders and delivery workflow.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityPickup,
			Name:        "Click & Collect",
			Description: "Pickup order workflow.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityDineIn,
			Name:        "Dine-in",
			Description: "On-site table ordering.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityPOS,
			Name:        "POS",
			Description: "Point of sale and staff ordering.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityStock,
			Name:        "Stock",
			Description: "Inventory and stock movements.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityReports,
			Name:        "Reports",
			Description: "Sales, operations and staff reporting.",
			Enabled:     true,
		},
		{
			Code:        domain.ActivityPayments,
			Name:        "Payments",
			Description: "Payment collection and reconciliation.",
			Enabled:     true,
		},
	}
}
