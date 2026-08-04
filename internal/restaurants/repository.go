package restaurants

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ListFilter struct {
	Status string
	Type   string
	Search string
}

type Repository interface {
	List(ctx context.Context, filter ListFilter) ([]Restaurant, error)
	Get(ctx context.Context, id string) (Restaurant, error)
	Create(ctx context.Context, restaurant Restaurant, initialAdmin StaffMember) (Restaurant, error)
	ListRoles(ctx context.Context, restaurantID string) ([]Role, error)
	ListGrades(ctx context.Context, restaurantID string) ([]Grade, error)
	ListActivities(ctx context.Context, restaurantID string) ([]Activity, error)
	ListStaff(ctx context.Context, restaurantID string) ([]StaffMember, error)
	AssignStaffRole(ctx context.Context, member StaffMember) (StaffMember, error)
	GetInitialAdmin(ctx context.Context, restaurantID string) (StaffMember, error)
	CreateRegistrationCode(ctx context.Context, code RegistrationCode) (RegistrationCode, error)
	GetRegistrationCode(ctx context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (RegistrationCode, error)
	MarkRegistrationCodeUsed(ctx context.Context, codeID string, usedAt time.Time) error
	RegisterStaff(ctx context.Context, member StaffMember) (StaffMember, error)
	CreateStaffUser(ctx context.Context, member StaffMember) (StaffMember, error)
	GetStaffByPhone(ctx context.Context, restaurantID string, phone string) (StaffMember, error)
}

type GORMRepository struct {
	db *gorm.DB
}

func NewGORMRepository(db *gorm.DB) *GORMRepository {
	return &GORMRepository{db: db}
}

func (r *GORMRepository) List(ctx context.Context, filter ListFilter) ([]Restaurant, error) {
	query := r.db.WithContext(ctx).Model(&restaurantRecord{})
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	if restaurantType := strings.TrimSpace(filter.Type); restaurantType != "" {
		query = query.Where("type = ?", restaurantType)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR slug ILIKE ?", like, like)
	}

	var records []restaurantRecord
	if err := query.Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, err
	}

	restaurants := make([]Restaurant, 0, len(records))
	for _, record := range records {
		restaurants = append(restaurants, record.toModel())
	}
	return restaurants, nil
}

func (r *GORMRepository) Get(ctx context.Context, id string) (Restaurant, error) {
	var record restaurantRecord
	err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Restaurant{}, ErrRestaurantNotFound
	}
	if err != nil {
		return Restaurant{}, err
	}
	return record.toModel(), nil
}

func (r *GORMRepository) Create(ctx context.Context, restaurant Restaurant, initialAdmin StaffMember) (Restaurant, error) {
	provisionLegacyAccount := restaurant.OrganizationID == ""
	if provisionLegacyAccount {
		restaurant.OrganizationID = "organization_" + restaurant.ID
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if provisionLegacyAccount {
			if err := provisionOrganizationForLegacyCreate(tx, restaurant, initialAdmin); err != nil {
				return err
			}
		}
		if err := tx.Create(newRestaurantRecord(restaurant)).Error; err != nil {
			return err
		}

		roles := defaultRoles(restaurant.ID)
		roleRecords := make([]roleRecord, 0, len(roles))
		for _, role := range roles {
			roleRecords = append(roleRecords, newRoleRecord(role))
		}
		if err := tx.Create(&roleRecords).Error; err != nil {
			return err
		}

		grades := defaultGrades(restaurant.ID)
		gradeRecords := make([]gradeRecord, 0, len(grades))
		for _, grade := range grades {
			gradeRecords = append(gradeRecords, newGradeRecord(grade))
		}
		if err := tx.Create(&gradeRecords).Error; err != nil {
			return err
		}

		activities := defaultActivities()
		activityRecords := make([]activityRecord, 0, len(activities))
		for _, activity := range activities {
			activityRecords = append(activityRecords, newActivityRecord(restaurant.ID, activity))
		}
		if err := tx.Create(&activityRecords).Error; err != nil {
			return err
		}

		if initialAdmin.UpdatedAt.IsZero() {
			initialAdmin.UpdatedAt = initialAdmin.CreatedAt
		}
		if err := tx.Create(newStaffRecord(initialAdmin)).Error; err != nil {
			return err
		}
		if provisionLegacyAccount {
			return provisionMembershipsForLegacyCreate(tx, restaurant, initialAdmin)
		}
		return nil
	})
	if err != nil {
		return Restaurant{}, err
	}
	return restaurant, nil
}

func provisionOrganizationForLegacyCreate(tx *gorm.DB, restaurant Restaurant, initialAdmin StaffMember) error {
	if err := tx.Exec(`
		INSERT INTO users (id, first_name, last_name, email, phone, username, password_hash, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?)
		ON CONFLICT (id) DO NOTHING
	`, initialAdmin.UserID, initialAdmin.FirstName, initialAdmin.LastName, initialAdmin.Email, initialAdmin.Phone,
		initialAdmin.Username, initialAdmin.PasswordHash, initialAdmin.CreatedAt, initialAdmin.UpdatedAt).Error; err != nil {
		return err
	}
	return tx.Exec(`
		INSERT INTO organizations (id, name, slug, owner_user_id, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'ACTIVE', ?, ?)
		ON CONFLICT (id) DO NOTHING
	`, restaurant.OrganizationID, restaurant.Name, "legacy-"+restaurant.ID, initialAdmin.UserID, restaurant.CreatedAt, restaurant.UpdatedAt).Error
}

func provisionMembershipsForLegacyCreate(tx *gorm.DB, restaurant Restaurant, initialAdmin StaffMember) error {
	permissions := `{"establishment:read","establishment:create","establishment:update","establishment:archive","member:read","member:create","member:update","member:remove","report:read","order:read","order:create","payment:process","stock:manage"}`
	if err := tx.Exec(`
		INSERT INTO organization_memberships (id, user_id, organization_id, role, permissions, status, created_at, updated_at)
		VALUES (?, ?, ?, 'OWNER', ?, 'ACTIVE', ?, ?)
		ON CONFLICT (user_id, organization_id) DO NOTHING
	`, "organization_membership_"+restaurant.ID+"_"+initialAdmin.UserID, initialAdmin.UserID, restaurant.OrganizationID,
		permissions, restaurant.CreatedAt, restaurant.UpdatedAt).Error; err != nil {
		return err
	}
	return tx.Exec(`
		INSERT INTO establishment_memberships (id, user_id, establishment_id, role, permissions, status, created_at, updated_at)
		VALUES (?, ?, ?, 'OWNER', ?, 'ACTIVE', ?, ?)
		ON CONFLICT (user_id, establishment_id) DO NOTHING
	`, "establishment_membership_"+restaurant.ID+"_"+initialAdmin.UserID, initialAdmin.UserID, restaurant.ID,
		permissions, restaurant.CreatedAt, restaurant.UpdatedAt).Error
}

func (r *GORMRepository) ListRoles(ctx context.Context, restaurantID string) ([]Role, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}
	var records []roleRecord
	if err := r.db.WithContext(ctx).Where("restaurant_id = ?", restaurantID).Order("name ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	roles := make([]Role, 0, len(records))
	for _, record := range records {
		roles = append(roles, record.toModel())
	}
	return roles, nil
}

func (r *GORMRepository) ListGrades(ctx context.Context, restaurantID string) ([]Grade, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}
	var records []gradeRecord
	if err := r.db.WithContext(ctx).Where("restaurant_id = ?", restaurantID).Order("sort_order ASC, name ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	grades := make([]Grade, 0, len(records))
	for _, record := range records {
		grades = append(grades, record.toModel())
	}
	return grades, nil
}

func (r *GORMRepository) ListActivities(ctx context.Context, restaurantID string) ([]Activity, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}
	var records []activityRecord
	if err := r.db.WithContext(ctx).Where("restaurant_id = ?", restaurantID).Order("code ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	activities := make([]Activity, 0, len(records))
	for _, record := range records {
		activities = append(activities, record.toModel())
	}
	return activities, nil
}

func (r *GORMRepository) ListStaff(ctx context.Context, restaurantID string) ([]StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return nil, err
	}
	var records []staffRecord
	if err := r.db.WithContext(ctx).Where("restaurant_id = ?", restaurantID).Order("first_name ASC, last_name ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	gradeNames, err := r.gradeNames(ctx, restaurantID)
	if err != nil {
		return nil, err
	}
	members := make([]StaffMember, 0, len(records))
	for _, record := range records {
		member := record.toModel()
		member.GradeName = gradeNames[member.GradeID]
		members = append(members, member)
	}
	return members, nil
}

func (r *GORMRepository) AssignStaffRole(ctx context.Context, member StaffMember) (StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, member.RestaurantID); err != nil {
		return StaffMember{}, err
	}
	if err := r.ensureRoleExists(ctx, member.RestaurantID, member.RoleID); err != nil {
		return StaffMember{}, err
	}
	if member.UpdatedAt.IsZero() {
		member.UpdatedAt = time.Now().UTC()
	}
	record := newStaffRecord(member)
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "restaurant_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"role_id", "first_name", "last_name", "email", "phone", "status", "updated_at"}),
	}).Create(record).Error
	if err != nil {
		return StaffMember{}, err
	}
	return r.staffByUserID(ctx, member.RestaurantID, member.UserID)
}

func (r *GORMRepository) GetInitialAdmin(ctx context.Context, restaurantID string) (StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, restaurantID); err != nil {
		return StaffMember{}, err
	}
	var record staffRecord
	err := r.db.WithContext(ctx).
		Where("restaurant_id = ? AND role_id = ?", restaurantID, restaurantID+"_role_admin").
		Order("created_at ASC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return StaffMember{}, ErrRestaurantStaffNotFound
	}
	if err != nil {
		return StaffMember{}, err
	}
	return r.withGradeName(ctx, record)
}

func (r *GORMRepository) CreateRegistrationCode(ctx context.Context, code RegistrationCode) (RegistrationCode, error) {
	if err := r.ensureRestaurantExists(ctx, code.RestaurantID); err != nil {
		return RegistrationCode{}, err
	}
	if err := r.db.WithContext(ctx).Create(newRegistrationCodeRecord(code)).Error; err != nil {
		return RegistrationCode{}, err
	}
	return code, nil
}

func (r *GORMRepository) GetRegistrationCode(ctx context.Context, restaurantID string, codeHash string, purpose string, now time.Time) (RegistrationCode, error) {
	var record registrationCodeRecord
	err := r.db.WithContext(ctx).
		Where("restaurant_id = ? AND code_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?", restaurantID, codeHash, purpose, now).
		Order("created_at DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return RegistrationCode{}, ErrRegistrationCodeInvalid
	}
	if err != nil {
		return RegistrationCode{}, err
	}
	return record.toModel(), nil
}

func (r *GORMRepository) MarkRegistrationCodeUsed(ctx context.Context, codeID string, usedAt time.Time) error {
	result := r.db.WithContext(ctx).Model(&registrationCodeRecord{}).
		Where("id = ? AND used_at IS NULL", codeID).Update("used_at", usedAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRegistrationCodeInvalid
	}
	return nil
}

func (r *GORMRepository) RegisterStaff(ctx context.Context, member StaffMember) (StaffMember, error) {
	updates := map[string]any{
		"email": member.Email, "username": member.Username, "phone": member.Phone,
		"password_hash": member.PasswordHash, "status": member.Status,
		"registered_at": member.RegisteredAt, "updated_at": member.UpdatedAt,
	}
	result := r.db.WithContext(ctx).Model(&staffRecord{}).
		Where("restaurant_id = ? AND id = ?", member.RestaurantID, member.ID).Updates(updates)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return StaffMember{}, ErrRestaurantUserAlreadyExists
	}
	if result.Error != nil {
		return StaffMember{}, result.Error
	}
	if result.RowsAffected == 0 {
		return StaffMember{}, ErrRestaurantStaffNotFound
	}
	return r.staffByID(ctx, member.RestaurantID, member.ID)
}

func (r *GORMRepository) CreateStaffUser(ctx context.Context, member StaffMember) (StaffMember, error) {
	if err := r.ensureRestaurantExists(ctx, member.RestaurantID); err != nil {
		return StaffMember{}, err
	}
	if err := r.ensureRoleExists(ctx, member.RestaurantID, member.RoleID); err != nil {
		return StaffMember{}, err
	}
	if err := r.ensureGradeExists(ctx, member.RestaurantID, member.GradeID); err != nil {
		return StaffMember{}, err
	}
	err := r.db.WithContext(ctx).Create(newStaffRecord(member)).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return StaffMember{}, ErrRestaurantUserAlreadyExists
	}
	if err != nil {
		return StaffMember{}, err
	}
	return r.staffByID(ctx, member.RestaurantID, member.ID)
}

func (r *GORMRepository) GetStaffByPhone(ctx context.Context, restaurantID string, phone string) (StaffMember, error) {
	var record staffRecord
	err := r.db.WithContext(ctx).
		Where("restaurant_id = ? AND LOWER(phone) = LOWER(?)", restaurantID, strings.TrimSpace(phone)).
		First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return StaffMember{}, ErrInvalidCredentials
	}
	if err != nil {
		return StaffMember{}, err
	}
	return r.withGradeName(ctx, record)
}

func (r *GORMRepository) ensureRestaurantExists(ctx context.Context, restaurantID string) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&restaurantRecord{}).Where("id = ?", restaurantID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrRestaurantNotFound
	}
	return nil
}

func (r *GORMRepository) ensureRoleExists(ctx context.Context, restaurantID string, roleID string) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&roleRecord{}).Where("restaurant_id = ? AND id = ?", restaurantID, roleID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrRestaurantRoleNotFound
	}
	return nil
}

func (r *GORMRepository) ensureGradeExists(ctx context.Context, restaurantID string, gradeID string) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&gradeRecord{}).Where("restaurant_id = ? AND id = ?", restaurantID, gradeID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrRestaurantGradeNotFound
	}
	return nil
}

func (r *GORMRepository) staffByID(ctx context.Context, restaurantID string, id string) (StaffMember, error) {
	var record staffRecord
	err := r.db.WithContext(ctx).Where("restaurant_id = ? AND id = ?", restaurantID, id).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return StaffMember{}, ErrRestaurantStaffNotFound
	}
	if err != nil {
		return StaffMember{}, err
	}
	return r.withGradeName(ctx, record)
}

func (r *GORMRepository) staffByUserID(ctx context.Context, restaurantID string, userID string) (StaffMember, error) {
	var record staffRecord
	err := r.db.WithContext(ctx).Where("restaurant_id = ? AND user_id = ?", restaurantID, userID).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return StaffMember{}, ErrRestaurantStaffNotFound
	}
	if err != nil {
		return StaffMember{}, err
	}
	return r.withGradeName(ctx, record)
}

func (r *GORMRepository) withGradeName(ctx context.Context, record staffRecord) (StaffMember, error) {
	member := record.toModel()
	if member.GradeID == "" {
		return member, nil
	}
	var grade gradeRecord
	err := r.db.WithContext(ctx).Select("name").Where("restaurant_id = ? AND id = ?", member.RestaurantID, member.GradeID).First(&grade).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return StaffMember{}, err
	}
	member.GradeName = grade.Name
	return member, nil
}

func (r *GORMRepository) gradeNames(ctx context.Context, restaurantID string) (map[string]string, error) {
	var grades []gradeRecord
	if err := r.db.WithContext(ctx).Select("id", "name").Where("restaurant_id = ?", restaurantID).Find(&grades).Error; err != nil {
		return nil, err
	}
	names := make(map[string]string, len(grades))
	for _, grade := range grades {
		names[grade.ID] = grade.Name
	}
	return names, nil
}

type restaurantRecord struct {
	ID                  string `gorm:"primaryKey"`
	OrganizationID      string
	OwnerID             string
	Name                string
	Slug                string
	Type                string
	Description         string
	AddressLine1        string
	AddressCommune      string
	AddressDistrict     string
	AddressCity         string
	AddressCountry      string
	AddressPostalCode   string
	ContactEmail        string
	ContactPhone        string
	LogoURL             string
	PrimaryCurrency     string
	AcceptedCurrencies  stringArray `gorm:"type:text[]"`
	ExchangeRate        *float64
	Timezone            string
	PaymentMethods      stringArray `gorm:"type:text[]"`
	OperationalFeatures stringArray `gorm:"type:text[]"`
	Status              string
	ArchivedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (restaurantRecord) TableName() string { return "restaurants" }

type roleRecord struct {
	ID           string `gorm:"primaryKey"`
	RestaurantID string
	Name         string
	Description  string
	Permissions  stringArray `gorm:"type:text[]"`
	IsSystem     bool
}

func (roleRecord) TableName() string { return "restaurant_roles" }

type gradeRecord struct {
	ID           string `gorm:"primaryKey"`
	RestaurantID string
	Code         string
	Name         string
	Description  string
	SortOrder    int
	IsSystem     bool
}

func (gradeRecord) TableName() string { return "restaurant_staff_grades" }

type activityRecord struct {
	RestaurantID string `gorm:"primaryKey"`
	Code         string `gorm:"primaryKey"`
	Name         string
	Description  string
	Enabled      bool
}

func (activityRecord) TableName() string { return "restaurant_activities" }

type staffRecord struct {
	ID           string `gorm:"primaryKey"`
	RestaurantID string
	UserID       string
	RoleID       string
	GradeID      string
	FirstName    string
	LastName     string
	Email        string
	Username     string
	Phone        string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
	RegisteredAt *time.Time
	UpdatedAt    time.Time
}

func (staffRecord) TableName() string { return "restaurant_staff" }

type registrationCodeRecord struct {
	ID           string `gorm:"primaryKey"`
	RestaurantID string
	StaffID      string
	CodeHash     string
	Purpose      string
	ExpiresAt    time.Time
	UsedAt       *time.Time
	CreatedAt    time.Time
}

func (registrationCodeRecord) TableName() string { return "restaurant_registration_codes" }

func newRestaurantRecord(model Restaurant) *restaurantRecord {
	return &restaurantRecord{
		ID: model.ID, OrganizationID: model.OrganizationID, OwnerID: model.OwnerID, Name: model.Name, Slug: model.Slug, Type: model.Type,
		Description: model.Description, AddressLine1: model.Address.Line1, AddressCity: model.Address.City,
		AddressCommune: model.Address.Commune, AddressDistrict: model.Address.District,
		AddressCountry: model.Address.Country, AddressPostalCode: model.Address.PostalCode,
		ContactEmail: model.Contact.Email, ContactPhone: model.Contact.Phone, Status: model.Status,
		LogoURL: model.LogoURL, PrimaryCurrency: model.PrimaryCurrency, AcceptedCurrencies: stringArray(model.AcceptedCurrencies),
		ExchangeRate: model.ExchangeRate, Timezone: model.Timezone, PaymentMethods: stringArray(model.PaymentMethods),
		OperationalFeatures: stringArray(model.OperationalFeatures), ArchivedAt: model.ArchivedAt,
		CreatedAt: model.CreatedAt, UpdatedAt: model.UpdatedAt,
	}
}

func (r restaurantRecord) toModel() Restaurant {
	return Restaurant{
		ID: r.ID, OrganizationID: r.OrganizationID, OwnerID: r.OwnerID, Name: r.Name, Slug: r.Slug, Type: r.Type, Description: r.Description,
		Address: Address{Line1: r.AddressLine1, Commune: r.AddressCommune, District: r.AddressDistrict, City: r.AddressCity, Country: r.AddressCountry, PostalCode: r.AddressPostalCode},
		Contact: Contact{Email: r.ContactEmail, Phone: r.ContactPhone}, Status: r.Status,
		LogoURL: r.LogoURL, PrimaryCurrency: r.PrimaryCurrency, AcceptedCurrencies: []string(r.AcceptedCurrencies),
		ExchangeRate: r.ExchangeRate, Timezone: r.Timezone, PaymentMethods: []string(r.PaymentMethods),
		OperationalFeatures: []string(r.OperationalFeatures), ArchivedAt: r.ArchivedAt,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func newRoleRecord(model Role) roleRecord {
	return roleRecord{ID: model.ID, RestaurantID: model.RestaurantID, Name: model.Name, Description: model.Description, Permissions: stringArray(model.Permissions), IsSystem: model.IsSystem}
}

func (r roleRecord) toModel() Role {
	return Role{ID: r.ID, RestaurantID: r.RestaurantID, Name: r.Name, Description: r.Description, Permissions: []string(r.Permissions), IsSystem: r.IsSystem}
}

func newGradeRecord(model Grade) gradeRecord {
	return gradeRecord{ID: model.ID, RestaurantID: model.RestaurantID, Code: model.Code, Name: model.Name, Description: model.Description, SortOrder: model.SortOrder, IsSystem: model.IsSystem}
}

func (r gradeRecord) toModel() Grade {
	return Grade{ID: r.ID, RestaurantID: r.RestaurantID, Code: r.Code, Name: r.Name, Description: r.Description, SortOrder: r.SortOrder, IsSystem: r.IsSystem}
}

func newActivityRecord(restaurantID string, model Activity) activityRecord {
	return activityRecord{RestaurantID: restaurantID, Code: model.Code, Name: model.Name, Description: model.Description, Enabled: model.Enabled}
}

func (r activityRecord) toModel() Activity {
	return Activity{Code: r.Code, Name: r.Name, Description: r.Description, Enabled: r.Enabled}
}

func newStaffRecord(model StaffMember) *staffRecord {
	return &staffRecord{
		ID: model.ID, RestaurantID: model.RestaurantID, UserID: model.UserID, RoleID: model.RoleID,
		GradeID: model.GradeID, FirstName: model.FirstName, LastName: model.LastName, Email: model.Email,
		Username: model.Username, Phone: model.Phone, PasswordHash: model.PasswordHash, Status: model.Status,
		CreatedAt: model.CreatedAt, RegisteredAt: model.RegisteredAt, UpdatedAt: model.UpdatedAt,
	}
}

func (r staffRecord) toModel() StaffMember {
	return StaffMember{
		ID: r.ID, RestaurantID: r.RestaurantID, UserID: r.UserID, RoleID: r.RoleID, GradeID: r.GradeID,
		FirstName: r.FirstName, LastName: r.LastName, Email: r.Email, Username: r.Username, Phone: r.Phone,
		PasswordHash: r.PasswordHash, Status: r.Status, CreatedAt: r.CreatedAt, RegisteredAt: r.RegisteredAt, UpdatedAt: r.UpdatedAt,
	}
}

func newRegistrationCodeRecord(model RegistrationCode) *registrationCodeRecord {
	return &registrationCodeRecord{ID: model.ID, RestaurantID: model.RestaurantID, StaffID: model.StaffID, CodeHash: model.CodeHash, Purpose: model.Purpose, ExpiresAt: model.ExpiresAt, UsedAt: model.UsedAt, CreatedAt: model.CreatedAt}
}

func (r registrationCodeRecord) toModel() RegistrationCode {
	return RegistrationCode{ID: r.ID, RestaurantID: r.RestaurantID, StaffID: r.StaffID, CodeHash: r.CodeHash, Purpose: r.Purpose, ExpiresAt: r.ExpiresAt, UsedAt: r.UsedAt, CreatedAt: r.CreatedAt}
}

type stringArray []string

func (a stringArray) Value() (driver.Value, error) {
	values := make([]string, 0, len(a))
	for _, value := range a {
		escaped := strings.ReplaceAll(value, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		values = append(values, `"`+escaped+`"`)
	}
	return "{" + strings.Join(values, ",") + "}", nil
}

func (a *stringArray) Scan(src any) error {
	var raw string
	switch value := src.(type) {
	case string:
		raw = value
	case []byte:
		raw = string(value)
	case nil:
		*a = nil
		return nil
	default:
		return fmt.Errorf("scan postgres string array from %T", src)
	}

	raw = strings.TrimSpace(raw)
	if raw == "{}" || raw == "" {
		*a = stringArray{}
		return nil
	}
	if len(raw) < 2 || raw[0] != '{' || raw[len(raw)-1] != '}' {
		return fmt.Errorf("invalid postgres string array %q", raw)
	}

	var values []string
	var current strings.Builder
	quoted, escaped := false, false
	for _, char := range raw[1 : len(raw)-1] {
		switch {
		case escaped:
			current.WriteRune(char)
			escaped = false
		case char == '\\':
			escaped = true
		case char == '"':
			quoted = !quoted
		case char == ',' && !quoted:
			values = append(values, current.String())
			current.Reset()
		default:
			current.WriteRune(char)
		}
	}
	if quoted || escaped {
		return fmt.Errorf("invalid postgres string array %q", raw)
	}
	values = append(values, current.String())
	*a = stringArray(values)
	return nil
}
