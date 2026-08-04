package restaurants

import (
	"context"
	"strings"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu                sync.RWMutex
	restaurants       map[string]Restaurant
	roles             map[string][]Role
	grades            map[string][]Grade
	activities        map[string][]Activity
	staff             map[string][]StaffMember
	registrationCodes map[string]RegistrationCode
}

func NewMemoryRepository() *MemoryRepository {
	now := time.Now().UTC()
	restaurant := Restaurant{
		ID: "restaurant_demo", OwnerID: "owner_demo", Name: "MEZANI Demo Restaurant", Slug: "mezani-demo",
		Type: TypeRestaurant, Description: "Demo establishment for MEZANI Resto integrations.",
		Address: Address{Line1: "1 Avenue Demo", City: "Kinshasa", Country: "CD"},
		Contact: Contact{Email: "demo@mezani.app", Phone: "+243000000000"},
		Status:  StatusActive, CreatedAt: now, UpdatedAt: now,
	}

	repository := &MemoryRepository{
		restaurants: map[string]Restaurant{restaurant.ID: restaurant},
		roles:       make(map[string][]Role), grades: make(map[string][]Grade), activities: make(map[string][]Activity),
		staff: make(map[string][]StaffMember), registrationCodes: make(map[string]RegistrationCode),
	}
	repository.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	repository.grades[restaurant.ID] = defaultGrades(restaurant.ID)
	repository.activities[restaurant.ID] = defaultActivities()
	repository.staff[restaurant.ID] = []StaffMember{{
		ID: restaurant.ID + "_staff_admin", RestaurantID: restaurant.ID, UserID: "user_demo_admin",
		RoleID: restaurant.ID + "_role_admin", GradeID: restaurant.ID + "_grade_owner", GradeName: "Gerant",
		FirstName: "Demo", LastName: "Admin", Email: "admin@mezani.app", Phone: "+243000000001",
		Status: StaffStatusActive, CreatedAt: now, UpdatedAt: now,
	}}
	return repository
}

func (r *MemoryRepository) List(_ context.Context, filter ListFilter) ([]Restaurant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]Restaurant, 0, len(r.restaurants))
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
		items = append(items, restaurant)
	}
	return items, nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (Restaurant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	restaurant, ok := r.restaurants[id]
	if !ok {
		return Restaurant{}, ErrRestaurantNotFound
	}
	return restaurant, nil
}

func (r *MemoryRepository) Create(_ context.Context, restaurant Restaurant, initialAdmin StaffMember) (Restaurant, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if initialAdmin.UpdatedAt.IsZero() {
		initialAdmin.UpdatedAt = initialAdmin.CreatedAt
	}
	if initialAdmin.GradeID == "" {
		initialAdmin.GradeID = restaurant.ID + "_grade_owner"
	}
	r.restaurants[restaurant.ID] = restaurant
	r.roles[restaurant.ID] = defaultRoles(restaurant.ID)
	r.grades[restaurant.ID] = defaultGrades(restaurant.ID)
	r.activities[restaurant.ID] = defaultActivities()
	if grade, ok := r.findGrade(restaurant.ID, initialAdmin.GradeID); ok {
		initialAdmin.GradeID = grade.ID
		initialAdmin.GradeName = grade.Name
	}
	r.staff[restaurant.ID] = []StaffMember{initialAdmin}
	return restaurant, nil
}

func (r *MemoryRepository) ListRoles(_ context.Context, restaurantID string) ([]Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items, ok := r.roles[restaurantID]
	if !ok {
		return nil, ErrRestaurantNotFound
	}
	return append([]Role(nil), items...), nil
}

func (r *MemoryRepository) ListGrades(_ context.Context, restaurantID string) ([]Grade, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items, ok := r.grades[restaurantID]
	if !ok {
		return nil, ErrRestaurantNotFound
	}
	return append([]Grade(nil), items...), nil
}

func (r *MemoryRepository) ListActivities(_ context.Context, restaurantID string) ([]Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items, ok := r.activities[restaurantID]
	if !ok {
		return nil, ErrRestaurantNotFound
	}
	return append([]Activity(nil), items...), nil
}

func (r *MemoryRepository) ListStaff(_ context.Context, restaurantID string) ([]StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items, ok := r.staff[restaurantID]
	if !ok {
		return nil, ErrRestaurantNotFound
	}
	return append([]StaffMember(nil), items...), nil
}

func (r *MemoryRepository) AssignStaffRole(_ context.Context, member StaffMember) (StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return StaffMember{}, ErrRestaurantNotFound
	}
	if !r.roleExists(member.RestaurantID, member.RoleID) {
		return StaffMember{}, ErrRestaurantRoleNotFound
	}
	members := r.staff[member.RestaurantID]
	for index, existing := range members {
		if existing.UserID != member.UserID {
			continue
		}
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
	r.staff[member.RestaurantID] = append(members, member)
	return member, nil
}

func (r *MemoryRepository) GetInitialAdmin(_ context.Context, restaurantID string) (StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.restaurants[restaurantID]; !ok {
		return StaffMember{}, ErrRestaurantNotFound
	}
	for _, member := range r.staff[restaurantID] {
		if member.RoleID == restaurantID+"_role_admin" {
			return member, nil
		}
	}
	return StaffMember{}, ErrRestaurantStaffNotFound
}

func (r *MemoryRepository) CreateRegistrationCode(_ context.Context, code RegistrationCode) (RegistrationCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.restaurants[code.RestaurantID]; !ok {
		return RegistrationCode{}, ErrRestaurantNotFound
	}
	r.registrationCodes[code.ID] = code
	return code, nil
}

func (r *MemoryRepository) GetRegistrationCode(_ context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (RegistrationCode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, code := range r.registrationCodes {
		if code.RestaurantID == restaurantID && code.CodeHash == codeHash && code.Purpose == purpose && code.IsUsable(now) {
			return code, nil
		}
	}
	return RegistrationCode{}, ErrRegistrationCodeInvalid
}

func (r *MemoryRepository) MarkRegistrationCodeUsed(_ context.Context, codeID string, usedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	code, ok := r.registrationCodes[codeID]
	if !ok || code.UsedAt != nil {
		return ErrRegistrationCodeInvalid
	}
	code.UsedAt = &usedAt
	r.registrationCodes[codeID] = code
	return nil
}

func (r *MemoryRepository) RegisterStaff(_ context.Context, member StaffMember) (StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return StaffMember{}, ErrRestaurantNotFound
	}
	if err := r.ensureUniqueCredentials(member); err != nil {
		return StaffMember{}, err
	}
	members := r.staff[member.RestaurantID]
	for index, existing := range members {
		if existing.ID != member.ID {
			continue
		}
		member.UserID, member.RoleID = existing.UserID, existing.RoleID
		member.GradeID, member.GradeName = existing.GradeID, existing.GradeName
		member.FirstName, member.LastName, member.CreatedAt = existing.FirstName, existing.LastName, existing.CreatedAt
		members[index] = member
		r.staff[member.RestaurantID] = members
		return member, nil
	}
	return StaffMember{}, ErrRestaurantStaffNotFound
}

func (r *MemoryRepository) CreateStaffUser(_ context.Context, member StaffMember) (StaffMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.restaurants[member.RestaurantID]; !ok {
		return StaffMember{}, ErrRestaurantNotFound
	}
	if !r.roleExists(member.RestaurantID, member.RoleID) {
		return StaffMember{}, ErrRestaurantRoleNotFound
	}
	grade, ok := r.findGrade(member.RestaurantID, member.GradeID)
	if !ok {
		return StaffMember{}, ErrRestaurantGradeNotFound
	}
	if err := r.ensureUniqueCredentials(member); err != nil {
		return StaffMember{}, err
	}
	member.GradeID, member.GradeName = grade.ID, grade.Name
	r.staff[member.RestaurantID] = append(r.staff[member.RestaurantID], member)
	return member, nil
}

func (r *MemoryRepository) GetStaffByPhone(_ context.Context, restaurantID string, phone string) (StaffMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.restaurants[restaurantID]; !ok {
		return StaffMember{}, ErrRestaurantNotFound
	}
	phone = normalizeLookup(phone)
	for _, member := range r.staff[restaurantID] {
		if normalizeLookup(member.Phone) == phone {
			return member, nil
		}
	}
	return StaffMember{}, ErrInvalidCredentials
}

func (r *MemoryRepository) ensureUniqueCredentials(member StaffMember) error {
	phone, username := normalizeLookup(member.Phone), normalizeLookup(member.Username)
	for _, existing := range r.staff[member.RestaurantID] {
		if existing.ID == member.ID {
			continue
		}
		if phone != "" && normalizeLookup(existing.Phone) == phone {
			return ErrRestaurantUserAlreadyExists
		}
		if username != "" && normalizeLookup(existing.Username) == username {
			return ErrRestaurantUserAlreadyExists
		}
	}
	return nil
}

func normalizeLookup(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

func (r *MemoryRepository) roleExists(restaurantID string, roleID string) bool {
	for _, role := range r.roles[restaurantID] {
		if role.ID == roleID {
			return true
		}
	}
	return false
}

func (r *MemoryRepository) findGrade(restaurantID string, gradeID string) (Grade, bool) {
	for _, grade := range r.grades[restaurantID] {
		if grade.ID == gradeID || grade.Code == gradeID {
			return grade, true
		}
	}
	return Grade{}, false
}
