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
	mu                sync.RWMutex
	restaurants       map[string]domain.Restaurant
	roles             map[string][]domain.Role
	grades            map[string][]domain.Grade
	activities        map[string][]domain.Activity
	staff             map[string][]domain.StaffMember
	registrationCodes map[string]domain.RegistrationCode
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
		roles:             make(map[string][]domain.Role),
		grades:            make(map[string][]domain.Grade),
		activities:        make(map[string][]domain.Activity),
		staff:             make(map[string][]domain.StaffMember),
		registrationCodes: make(map[string]domain.RegistrationCode),
	}
	repository.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	repository.grades[restaurant.ID] = defaultGrades(restaurant.ID)
	repository.activities[restaurant.ID] = defaultActivities()
	repository.staff[restaurant.ID] = []domain.StaffMember{
		{
			ID:           restaurant.ID + "_staff_admin",
			RestaurantID: restaurant.ID,
			UserID:       "user_demo_admin",
			RoleID:       restaurant.ID + "_role_admin",
			GradeID:      restaurant.ID + "_grade_owner",
			GradeName:    "Gerant",
			FirstName:    "Demo",
			LastName:     "Admin",
			Email:        "admin@mezani.app",
			Phone:        "+243000000001",
			Status:       domain.StaffStatusActive,
			CreatedAt:    now,
			UpdatedAt:    now,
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

	if initialAdmin.UpdatedAt.IsZero() {
		initialAdmin.UpdatedAt = initialAdmin.CreatedAt
	}
	r.restaurants[restaurant.ID] = restaurant
	r.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	r.grades[restaurant.ID] = defaultGrades(restaurant.ID)
	r.activities[restaurant.ID] = defaultActivities()
	if initialAdmin.GradeID == "" {
		initialAdmin.GradeID = restaurant.ID + "_grade_owner"
	}
	if grade, ok := r.findGrade(restaurant.ID, initialAdmin.GradeID); ok {
		initialAdmin.GradeID = grade.ID
		initialAdmin.GradeName = grade.Name
	}
	r.staff[restaurant.ID] = []domain.StaffMember{initialAdmin}

	return restaurant, nil
}

func (r *Repository) ListGrades(_ context.Context, restaurantID string) ([]domain.Grade, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	grades, ok := r.grades[restaurantID]
	if !ok {
		return nil, usecase.ErrRestaurantNotFound
	}

	return append([]domain.Grade(nil), grades...), nil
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
			member.GradeID = existing.GradeID
			member.GradeName = existing.GradeName
			member.Username = existing.Username
			member.PasswordHash = existing.PasswordHash
			member.RegisteredAt = existing.RegisteredAt
			if member.UpdatedAt.IsZero() {
				member.UpdatedAt = time.Now().UTC()
			}
			members[index] = member
			r.staff[member.RestaurantID] = members
			return member, nil
		}
	}

	r.staff[member.RestaurantID] = append(members, member)
	return member, nil
}

func (r *Repository) GetInitialAdmin(_ context.Context, restaurantID string) (domain.StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, ok := r.restaurants[restaurantID]; !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantNotFound
	}

	adminRoleID := restaurantID + "_role_admin"
	for _, member := range r.staff[restaurantID] {
		if member.RoleID == adminRoleID {
			return member, nil
		}
	}

	return domain.StaffMember{}, usecase.ErrRestaurantStaffNotFound
}

func (r *Repository) CreateRegistrationCode(_ context.Context, code domain.RegistrationCode) (domain.RegistrationCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.restaurants[code.RestaurantID]; !ok {
		return domain.RegistrationCode{}, usecase.ErrRestaurantNotFound
	}

	r.registrationCodes[code.ID] = code
	return code, nil
}

func (r *Repository) GetRegistrationCode(_ context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (domain.RegistrationCode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, code := range r.registrationCodes {
		if code.RestaurantID == restaurantID && code.CodeHash == codeHash && code.Purpose == purpose && code.IsUsable(now) {
			return code, nil
		}
	}

	return domain.RegistrationCode{}, usecase.ErrRegistrationCodeInvalid
}

func (r *Repository) MarkRegistrationCodeUsed(_ context.Context, codeID string, usedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	code, ok := r.registrationCodes[codeID]
	if !ok {
		return usecase.ErrRegistrationCodeInvalid
	}

	code.UsedAt = &usedAt
	r.registrationCodes[codeID] = code
	return nil
}

func (r *Repository) RegisterStaff(_ context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantNotFound
	}
	if err := r.ensureUniqueCredentials(member); err != nil {
		return domain.StaffMember{}, err
	}

	members := r.staff[member.RestaurantID]
	for index, existing := range members {
		if existing.ID == member.ID {
			member.UserID = existing.UserID
			member.RoleID = existing.RoleID
			member.GradeID = existing.GradeID
			member.GradeName = existing.GradeName
			member.FirstName = existing.FirstName
			member.LastName = existing.LastName
			member.CreatedAt = existing.CreatedAt
			members[index] = member
			r.staff[member.RestaurantID] = members
			return member, nil
		}
	}

	return domain.StaffMember{}, usecase.ErrRestaurantStaffNotFound
}

func (r *Repository) CreateStaffUser(_ context.Context, member domain.StaffMember) (domain.StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantNotFound
	}
	if !r.roleExists(member.RestaurantID, member.RoleID) {
		return domain.StaffMember{}, usecase.ErrRestaurantRoleNotFound
	}
	grade, ok := r.findGrade(member.RestaurantID, member.GradeID)
	if !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantGradeNotFound
	}
	if err := r.ensureUniqueCredentials(member); err != nil {
		return domain.StaffMember{}, err
	}

	member.GradeID = grade.ID
	member.GradeName = grade.Name
	r.staff[member.RestaurantID] = append(r.staff[member.RestaurantID], member)
	return member, nil
}

func (r *Repository) GetStaffByPhone(_ context.Context, restaurantID string, phone string) (domain.StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, ok := r.restaurants[restaurantID]; !ok {
		return domain.StaffMember{}, usecase.ErrRestaurantNotFound
	}

	normalizedPhone := normalizeLookup(phone)
	for _, member := range r.staff[restaurantID] {
		if normalizeLookup(member.Phone) == normalizedPhone {
			return member, nil
		}
	}

	return domain.StaffMember{}, usecase.ErrInvalidCredentials
}

func (r *Repository) ensureUniqueCredentials(member domain.StaffMember) error {
	phone := normalizeLookup(member.Phone)
	username := normalizeLookup(member.Username)
	for _, existing := range r.staff[member.RestaurantID] {
		if existing.ID == member.ID {
			continue
		}
		if phone != "" && normalizeLookup(existing.Phone) == phone {
			return usecase.ErrRestaurantUserAlreadyExists
		}
		if username != "" && normalizeLookup(existing.Username) == username {
			return usecase.ErrRestaurantUserAlreadyExists
		}
	}
	return nil
}

func normalizeLookup(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func (r *Repository) roleExists(restaurantID string, roleID string) bool {
	for _, role := range r.roles[restaurantID] {
		if role.ID == roleID {
			return true
		}
	}
	return false
}

func (r *Repository) findGrade(restaurantID string, gradeID string) (domain.Grade, bool) {
	for _, grade := range r.grades[restaurantID] {
		if grade.ID == gradeID || grade.Code == gradeID {
			return grade, true
		}
	}
	return domain.Grade{}, false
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

func defaultGrades(restaurantID string) []domain.Grade {
	return []domain.Grade{
		{
			ID:           restaurantID + "_grade_owner",
			RestaurantID: restaurantID,
			Code:         "owner",
			Name:         "Gerant",
			Description:  "Responsable principal du restaurant.",
			SortOrder:    10,
			IsSystem:     true,
		},
		{
			ID:           restaurantID + "_grade_manager",
			RestaurantID: restaurantID,
			Code:         "manager",
			Name:         "Manager",
			Description:  "Responsable operationnel.",
			SortOrder:    20,
			IsSystem:     true,
		},
		{
			ID:           restaurantID + "_grade_cashier",
			RestaurantID: restaurantID,
			Code:         "cashier",
			Name:         "Caissier",
			Description:  "Gestion de caisse et encaissement.",
			SortOrder:    30,
			IsSystem:     true,
		},
		{
			ID:           restaurantID + "_grade_waiter",
			RestaurantID: restaurantID,
			Code:         "waiter",
			Name:         "Serveur",
			Description:  "Service en salle.",
			SortOrder:    40,
			IsSystem:     true,
		},
		{
			ID:           restaurantID + "_grade_kitchen",
			RestaurantID: restaurantID,
			Code:         "kitchen",
			Name:         "Cuisine",
			Description:  "Preparation en cuisine.",
			SortOrder:    50,
			IsSystem:     true,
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
