package restaurants

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"mezani-resto-api/internal/shared/validation"
)

const defaultRegistrationCodeTTL = 15 * time.Minute

type IDGenerator interface {
	New(prefix string) string
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type Service struct {
	repository      Repository
	ids             IDGenerator
	hasher          PasswordHasher
	registrationTTL time.Duration
}

func NewService(repository Repository, ids IDGenerator, hasher PasswordHasher, registrationTTL time.Duration) *Service {
	if registrationTTL <= 0 {
		registrationTTL = defaultRegistrationCodeTTL
	}
	return &Service{repository: repository, ids: ids, hasher: hasher, registrationTTL: registrationTTL}
}

type CreateInput struct {
	Name         string
	Slug         string
	Type         string
	Description  string
	Address      Address
	Contact      Contact
	InitialAdmin StaffInput
}

type StaffInput struct {
	UserID    string
	FirstName string
	LastName  string
	Email     string
	Phone     string
}

type AssignStaffRoleInput struct {
	RestaurantID string
	UserID       string
	RoleID       string
	FirstName    string
	LastName     string
	Email        string
	Phone        string
}

type IssueRegistrationCodeOutput struct {
	Code      string
	ExpiresAt time.Time
	Staff     StaffMember
}

type RegisterOwnerInput struct {
	RestaurantID string
	Code         string
	Email        string
	Username     string
	Phone        string
	Password     string
}

type LoginInput struct {
	RestaurantID string
	Phone        string
	Password     string
}

type CreateStaffUserInput struct {
	RestaurantID string
	ActorRoleID  string
	RoleID       string
	GradeID      string
	FirstName    string
	LastName     string
	Email        string
	Username     string
	Phone        string
	Password     string
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]Restaurant, error) {
	return s.repository.List(ctx, filter)
}

func (s *Service) Get(ctx context.Context, restaurantID string) (Restaurant, error) {
	if strings.TrimSpace(restaurantID) == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return Restaurant{}, details
	}
	return s.repository.Get(ctx, restaurantID)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Restaurant, error) {
	if details := validateCreate(input); details.HasAny() {
		return Restaurant{}, details
	}

	now := time.Now().UTC()
	restaurant := Restaurant{
		ID: s.ids.New("restaurant"), OwnerID: strings.TrimSpace(input.InitialAdmin.UserID),
		Name: strings.TrimSpace(input.Name), Slug: strings.TrimSpace(input.Slug), Type: strings.TrimSpace(input.Type),
		Description: strings.TrimSpace(input.Description), Address: input.Address, Contact: input.Contact,
		Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	initialAdmin := StaffMember{
		ID: s.ids.New("staff"), RestaurantID: restaurant.ID, UserID: strings.TrimSpace(input.InitialAdmin.UserID),
		RoleID: restaurant.ID + "_role_admin", GradeID: restaurant.ID + "_grade_owner",
		FirstName: strings.TrimSpace(input.InitialAdmin.FirstName), LastName: strings.TrimSpace(input.InitialAdmin.LastName),
		Email: strings.TrimSpace(input.InitialAdmin.Email), Phone: strings.TrimSpace(input.InitialAdmin.Phone),
		Status: StaffStatusActive, CreatedAt: now, UpdatedAt: now,
	}
	return s.repository.Create(ctx, restaurant, initialAdmin)
}

func (s *Service) ListRoles(ctx context.Context, restaurantID string) ([]Role, error) {
	if details := validateRestaurantID(restaurantID); details.HasAny() {
		return nil, details
	}
	return s.repository.ListRoles(ctx, restaurantID)
}

func (s *Service) ListGrades(ctx context.Context, restaurantID string) ([]Grade, error) {
	if details := validateRestaurantID(restaurantID); details.HasAny() {
		return nil, details
	}
	return s.repository.ListGrades(ctx, restaurantID)
}

func (s *Service) ListActivities(ctx context.Context, restaurantID string) ([]Activity, error) {
	if details := validateRestaurantID(restaurantID); details.HasAny() {
		return nil, details
	}
	return s.repository.ListActivities(ctx, restaurantID)
}

func (s *Service) ListStaff(ctx context.Context, restaurantID string) ([]StaffMember, error) {
	if details := validateRestaurantID(restaurantID); details.HasAny() {
		return nil, details
	}
	return s.repository.ListStaff(ctx, restaurantID)
}

func (s *Service) AssignStaffRole(ctx context.Context, input AssignStaffRoleInput) (StaffMember, error) {
	if details := validateAssignStaffRole(input); details.HasAny() {
		return StaffMember{}, details
	}
	now := time.Now().UTC()
	member := StaffMember{
		ID: s.ids.New("staff"), RestaurantID: strings.TrimSpace(input.RestaurantID), UserID: strings.TrimSpace(input.UserID),
		RoleID: strings.TrimSpace(input.RoleID), FirstName: strings.TrimSpace(input.FirstName), LastName: strings.TrimSpace(input.LastName),
		Email: strings.TrimSpace(input.Email), Phone: strings.TrimSpace(input.Phone), Status: StaffStatusActive,
		CreatedAt: now, UpdatedAt: now,
	}
	return s.repository.AssignStaffRole(ctx, member)
}

func (s *Service) IssueRegistrationCode(ctx context.Context, restaurantID string) (IssueRegistrationCodeOutput, error) {
	restaurantID = strings.TrimSpace(restaurantID)
	if details := validateRestaurantID(restaurantID); details.HasAny() {
		return IssueRegistrationCodeOutput{}, details
	}
	admin, err := s.repository.GetInitialAdmin(ctx, restaurantID)
	if err != nil {
		return IssueRegistrationCodeOutput{}, err
	}
	if admin.PasswordHash != "" || admin.RegisteredAt != nil {
		return IssueRegistrationCodeOutput{}, ErrRestaurantUserAlreadyRegistered
	}
	code, err := newOneTimeCode()
	if err != nil {
		return IssueRegistrationCodeOutput{}, err
	}
	now := time.Now().UTC()
	registrationCode := RegistrationCode{
		ID: s.ids.New("restaurant_otp"), RestaurantID: restaurantID, StaffID: admin.ID,
		CodeHash: hashOneTimeCode(code), Purpose: RegistrationCodePurposeOwnerRegistration,
		ExpiresAt: now.Add(s.registrationTTL), CreatedAt: now,
	}
	if _, err := s.repository.CreateRegistrationCode(ctx, registrationCode); err != nil {
		return IssueRegistrationCodeOutput{}, err
	}
	return IssueRegistrationCodeOutput{Code: code, ExpiresAt: registrationCode.ExpiresAt, Staff: admin}, nil
}

func (s *Service) RegisterOwner(ctx context.Context, input RegisterOwnerInput) (StaffMember, error) {
	if details := validateRegisterOwner(input); details.HasAny() {
		return StaffMember{}, details
	}
	now := time.Now().UTC()
	restaurantID := strings.TrimSpace(input.RestaurantID)
	code, err := s.repository.GetRegistrationCode(ctx, restaurantID, hashOneTimeCode(input.Code), RegistrationCodePurposeOwnerRegistration, now)
	if err != nil {
		return StaffMember{}, err
	}
	if !code.IsUsable(now) {
		return StaffMember{}, ErrRegistrationCodeInvalid
	}
	admin, err := s.repository.GetInitialAdmin(ctx, restaurantID)
	if err != nil {
		return StaffMember{}, err
	}
	if admin.ID != code.StaffID {
		return StaffMember{}, ErrRegistrationCodeInvalid
	}
	if admin.PasswordHash != "" || admin.RegisteredAt != nil {
		return StaffMember{}, ErrRestaurantUserAlreadyRegistered
	}
	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return StaffMember{}, err
	}
	admin.Email, admin.Username, admin.Phone = strings.TrimSpace(input.Email), strings.TrimSpace(input.Username), strings.TrimSpace(input.Phone)
	admin.PasswordHash, admin.Status, admin.RegisteredAt, admin.UpdatedAt = passwordHash, StaffStatusActive, &now, now
	registered, err := s.repository.RegisterStaff(ctx, admin)
	if err != nil {
		return StaffMember{}, err
	}
	if err := s.repository.MarkRegistrationCodeUsed(ctx, code.ID, now); err != nil {
		return StaffMember{}, err
	}
	return registered, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (StaffMember, error) {
	if details := validateLogin(input); details.HasAny() {
		return StaffMember{}, details
	}
	member, err := s.repository.GetStaffByPhone(ctx, strings.TrimSpace(input.RestaurantID), strings.TrimSpace(input.Phone))
	if err != nil {
		return StaffMember{}, err
	}
	if member.Status != StaffStatusActive || member.PasswordHash == "" || s.hasher.Compare(member.PasswordHash, input.Password) != nil {
		return StaffMember{}, ErrInvalidCredentials
	}
	return member, nil
}

func (s *Service) CreateStaffUser(ctx context.Context, input CreateStaffUserInput) (StaffMember, error) {
	if details := validateCreateStaffUser(input); details.HasAny() {
		return StaffMember{}, details
	}
	restaurantID := strings.TrimSpace(input.RestaurantID)
	if err := s.ensureCanManageStaff(ctx, restaurantID, strings.TrimSpace(input.ActorRoleID)); err != nil {
		return StaffMember{}, err
	}
	gradeID, err := s.resolveGradeID(ctx, restaurantID, strings.TrimSpace(input.GradeID))
	if err != nil {
		return StaffMember{}, err
	}
	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return StaffMember{}, err
	}
	now := time.Now().UTC()
	member := StaffMember{
		ID: s.ids.New("staff"), RestaurantID: restaurantID, UserID: s.ids.New("user"),
		RoleID: strings.TrimSpace(input.RoleID), GradeID: gradeID, FirstName: strings.TrimSpace(input.FirstName),
		LastName: strings.TrimSpace(input.LastName), Email: strings.TrimSpace(input.Email), Username: strings.TrimSpace(input.Username),
		Phone: strings.TrimSpace(input.Phone), PasswordHash: passwordHash, Status: StaffStatusActive,
		CreatedAt: now, RegisteredAt: &now, UpdatedAt: now,
	}
	return s.repository.CreateStaffUser(ctx, member)
}

func (s *Service) ensureCanManageStaff(ctx context.Context, restaurantID string, actorRoleID string) error {
	roles, err := s.repository.ListRoles(ctx, restaurantID)
	if err != nil {
		return err
	}
	for _, role := range roles {
		if role.ID != actorRoleID {
			continue
		}
		for _, permission := range role.Permissions {
			if permission == PermissionStaffManage {
				return nil
			}
		}
		return ErrForbidden
	}
	return ErrForbidden
}

func (s *Service) resolveGradeID(ctx context.Context, restaurantID string, gradeID string) (string, error) {
	grades, err := s.repository.ListGrades(ctx, restaurantID)
	if err != nil {
		return "", err
	}
	for _, grade := range grades {
		if grade.ID == gradeID || grade.Code == gradeID {
			return grade.ID, nil
		}
	}
	return "", ErrRestaurantGradeNotFound
}

func validateCreate(input CreateInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.Name) == "" {
		details.Add("name", "name is required")
	}
	if strings.TrimSpace(input.Slug) == "" {
		details.Add("slug", "slug is required")
	}
	if !IsKnownType(strings.TrimSpace(input.Type)) {
		details.Add("type", "type must be restaurant, bar, club or other")
	}
	if strings.TrimSpace(input.Contact.Email) == "" {
		details.Add("contact.email", "contact email is required")
	}
	if strings.TrimSpace(input.Contact.Phone) == "" {
		details.Add("contact.phone", "contact phone is required")
	}
	if strings.TrimSpace(input.InitialAdmin.UserID) == "" {
		details.Add("initial_admin.user_id", "initial admin user_id is required")
	}
	if strings.TrimSpace(input.InitialAdmin.FirstName) == "" {
		details.Add("initial_admin.first_name", "initial admin first_name is required")
	}
	if strings.TrimSpace(input.InitialAdmin.LastName) == "" {
		details.Add("initial_admin.last_name", "initial admin last_name is required")
	}
	if strings.TrimSpace(input.InitialAdmin.Email) == "" {
		details.Add("initial_admin.email", "initial admin email is required")
	}
	if strings.TrimSpace(input.InitialAdmin.Phone) == "" {
		details.Add("initial_admin.phone", "initial admin phone is required")
	}
	return details
}

func validateRestaurantID(restaurantID string) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(restaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	return details
}

func validateAssignStaffRole(input AssignStaffRoleInput) validation.Errors {
	details := validateRestaurantID(input.RestaurantID)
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

func validateRegisterOwner(input RegisterOwnerInput) validation.Errors {
	details := validateRestaurantID(input.RestaurantID)
	if strings.TrimSpace(input.Code) == "" {
		details.Add("code", "code is required")
	}
	if strings.TrimSpace(input.Email) == "" {
		details.Add("email", "email is required")
	}
	if strings.TrimSpace(input.Username) == "" {
		details.Add("username", "username is required")
	}
	if strings.TrimSpace(input.Phone) == "" {
		details.Add("phone", "phone is required")
	}
	if len(strings.TrimSpace(input.Password)) < 8 {
		details.Add("password", "password must contain at least 8 characters")
	}
	return details
}

func validateLogin(input LoginInput) validation.Errors {
	details := validateRestaurantID(input.RestaurantID)
	if strings.TrimSpace(input.Phone) == "" {
		details.Add("phone", "phone is required")
	}
	if strings.TrimSpace(input.Password) == "" {
		details.Add("password", "password is required")
	}
	return details
}

func validateCreateStaffUser(input CreateStaffUserInput) validation.Errors {
	details := validateRestaurantID(input.RestaurantID)
	if strings.TrimSpace(input.ActorRoleID) == "" {
		details.Add("actor_role_id", "actor_role_id is required")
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
	if strings.TrimSpace(input.GradeID) == "" {
		details.Add("grade_id", "grade_id or position is required")
	}
	if strings.TrimSpace(input.Phone) == "" {
		details.Add("phone", "phone is required")
	}
	if len(strings.TrimSpace(input.Password)) < 8 {
		details.Add("password", "password must contain at least 8 characters")
	}
	return details
}

func newOneTimeCode() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func hashOneTimeCode(code string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}
