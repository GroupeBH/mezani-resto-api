package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"mezani-resto-api/internal/modules/restaurants/domain"
	"mezani-resto-api/internal/shared/validation"
)

const (
	defaultRegistrationCodeTTL = 15 * time.Minute
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type IssueRegistrationCodeInput struct {
	RestaurantID string
}

type IssueRegistrationCodeOutput struct {
	Code      string
	ExpiresAt time.Time
	Staff     domain.StaffMember
}

type IssueRegistrationCode struct {
	repository Repository
	ids        IDGenerator
	ttl        time.Duration
}

func NewIssueRegistrationCode(repository Repository, ids IDGenerator, ttl time.Duration) IssueRegistrationCode {
	if ttl <= 0 {
		ttl = defaultRegistrationCodeTTL
	}
	return IssueRegistrationCode{
		repository: repository,
		ids:        ids,
		ttl:        ttl,
	}
}

func (uc IssueRegistrationCode) Execute(ctx context.Context, input IssueRegistrationCodeInput) (IssueRegistrationCodeOutput, error) {
	restaurantID := strings.TrimSpace(input.RestaurantID)
	if restaurantID == "" {
		details := validation.NewErrors()
		details.Add("restaurant_id", "restaurant_id is required")
		return IssueRegistrationCodeOutput{}, details
	}

	admin, err := uc.repository.GetInitialAdmin(ctx, restaurantID)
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
	registrationCode := domain.RegistrationCode{
		ID:           uc.ids.New("restaurant_otp"),
		RestaurantID: restaurantID,
		StaffID:      admin.ID,
		CodeHash:     hashOneTimeCode(code),
		Purpose:      domain.RegistrationCodePurposeOwnerRegistration,
		ExpiresAt:    now.Add(uc.ttl),
		CreatedAt:    now,
	}

	if _, err := uc.repository.CreateRegistrationCode(ctx, registrationCode); err != nil {
		return IssueRegistrationCodeOutput{}, err
	}

	return IssueRegistrationCodeOutput{
		Code:      code,
		ExpiresAt: registrationCode.ExpiresAt,
		Staff:     admin,
	}, nil
}

type RegisterOwnerInput struct {
	RestaurantID string
	Code         string
	Email        string
	Username     string
	Phone        string
	Password     string
}

type RegisterOwner struct {
	repository Repository
	hasher     PasswordHasher
}

func NewRegisterOwner(repository Repository, hasher PasswordHasher) RegisterOwner {
	return RegisterOwner{
		repository: repository,
		hasher:     hasher,
	}
}

func (uc RegisterOwner) Execute(ctx context.Context, input RegisterOwnerInput) (domain.StaffMember, error) {
	if details := validateRegisterOwner(input); details.HasAny() {
		return domain.StaffMember{}, details
	}

	now := time.Now().UTC()
	code, err := uc.repository.GetRegistrationCode(
		ctx,
		strings.TrimSpace(input.RestaurantID),
		hashOneTimeCode(strings.TrimSpace(input.Code)),
		domain.RegistrationCodePurposeOwnerRegistration,
		now,
	)
	if err != nil {
		return domain.StaffMember{}, err
	}
	if !code.IsUsable(now) {
		return domain.StaffMember{}, ErrRegistrationCodeInvalid
	}

	admin, err := uc.repository.GetInitialAdmin(ctx, strings.TrimSpace(input.RestaurantID))
	if err != nil {
		return domain.StaffMember{}, err
	}
	if admin.ID != code.StaffID {
		return domain.StaffMember{}, ErrRegistrationCodeInvalid
	}
	if admin.PasswordHash != "" || admin.RegisteredAt != nil {
		return domain.StaffMember{}, ErrRestaurantUserAlreadyRegistered
	}

	passwordHash, err := uc.hasher.Hash(input.Password)
	if err != nil {
		return domain.StaffMember{}, err
	}

	admin.Email = strings.TrimSpace(input.Email)
	admin.Username = strings.TrimSpace(input.Username)
	admin.Phone = strings.TrimSpace(input.Phone)
	admin.PasswordHash = passwordHash
	admin.Status = domain.StaffStatusActive
	admin.RegisteredAt = &now
	admin.UpdatedAt = now

	registered, err := uc.repository.RegisterStaff(ctx, admin)
	if err != nil {
		return domain.StaffMember{}, err
	}

	if err := uc.repository.MarkRegistrationCodeUsed(ctx, code.ID, now); err != nil {
		return domain.StaffMember{}, err
	}

	return registered, nil
}

type LoginStaffInput struct {
	RestaurantID string
	Phone        string
	Password     string
}

type LoginStaff struct {
	repository Repository
	hasher     PasswordHasher
}

func NewLoginStaff(repository Repository, hasher PasswordHasher) LoginStaff {
	return LoginStaff{
		repository: repository,
		hasher:     hasher,
	}
}

func (uc LoginStaff) Execute(ctx context.Context, input LoginStaffInput) (domain.StaffMember, error) {
	if details := validateLoginStaff(input); details.HasAny() {
		return domain.StaffMember{}, details
	}

	member, err := uc.repository.GetStaffByPhone(ctx, strings.TrimSpace(input.RestaurantID), strings.TrimSpace(input.Phone))
	if err != nil {
		return domain.StaffMember{}, err
	}
	if member.Status != domain.StaffStatusActive || member.PasswordHash == "" {
		return domain.StaffMember{}, ErrInvalidCredentials
	}
	if err := uc.hasher.Compare(member.PasswordHash, input.Password); err != nil {
		return domain.StaffMember{}, ErrInvalidCredentials
	}

	return member, nil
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

type CreateStaffUser struct {
	repository Repository
	ids        IDGenerator
	hasher     PasswordHasher
}

func NewCreateStaffUser(repository Repository, ids IDGenerator, hasher PasswordHasher) CreateStaffUser {
	return CreateStaffUser{
		repository: repository,
		ids:        ids,
		hasher:     hasher,
	}
}

func (uc CreateStaffUser) Execute(ctx context.Context, input CreateStaffUserInput) (domain.StaffMember, error) {
	if details := validateCreateStaffUser(input); details.HasAny() {
		return domain.StaffMember{}, details
	}
	if err := uc.ensureCanManageStaff(ctx, strings.TrimSpace(input.RestaurantID), strings.TrimSpace(input.ActorRoleID)); err != nil {
		return domain.StaffMember{}, err
	}
	gradeID, err := uc.resolveGradeID(ctx, strings.TrimSpace(input.RestaurantID), strings.TrimSpace(input.GradeID))
	if err != nil {
		return domain.StaffMember{}, err
	}

	passwordHash, err := uc.hasher.Hash(input.Password)
	if err != nil {
		return domain.StaffMember{}, err
	}

	now := time.Now().UTC()
	member := domain.StaffMember{
		ID:           uc.ids.New("staff"),
		RestaurantID: strings.TrimSpace(input.RestaurantID),
		UserID:       uc.ids.New("user"),
		RoleID:       strings.TrimSpace(input.RoleID),
		GradeID:      gradeID,
		FirstName:    strings.TrimSpace(input.FirstName),
		LastName:     strings.TrimSpace(input.LastName),
		Email:        strings.TrimSpace(input.Email),
		Username:     strings.TrimSpace(input.Username),
		Phone:        strings.TrimSpace(input.Phone),
		PasswordHash: passwordHash,
		Status:       domain.StaffStatusActive,
		CreatedAt:    now,
		RegisteredAt: &now,
		UpdatedAt:    now,
	}

	return uc.repository.CreateStaffUser(ctx, member)
}

func (uc CreateStaffUser) ensureCanManageStaff(ctx context.Context, restaurantID string, actorRoleID string) error {
	roles, err := uc.repository.ListRoles(ctx, restaurantID)
	if err != nil {
		return err
	}

	for _, role := range roles {
		if role.ID != actorRoleID {
			continue
		}
		for _, permission := range role.Permissions {
			if permission == domain.PermissionStaffManage {
				return nil
			}
		}
		return ErrForbidden
	}

	return ErrForbidden
}

func (uc CreateStaffUser) resolveGradeID(ctx context.Context, restaurantID string, gradeID string) (string, error) {
	grades, err := uc.repository.ListGrades(ctx, restaurantID)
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

func validateRegisterOwner(input RegisterOwnerInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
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

func validateLoginStaff(input LoginStaffInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
	if strings.TrimSpace(input.Phone) == "" {
		details.Add("phone", "phone is required")
	}
	if strings.TrimSpace(input.Password) == "" {
		details.Add("password", "password is required")
	}
	return details
}

func validateCreateStaffUser(input CreateStaffUserInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.RestaurantID) == "" {
		details.Add("restaurant_id", "restaurant_id is required")
	}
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
	max := big.NewInt(1000000)
	value, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func hashOneTimeCode(code string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}
