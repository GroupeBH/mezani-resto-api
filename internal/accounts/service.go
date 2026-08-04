package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"mezani-resto-api/internal/shared/validation"
)

type IDGenerator interface {
	New(prefix string) string
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type Service struct {
	repository Repository
	ids        IDGenerator
	hasher     PasswordHasher
	now        func() time.Time
}

func NewService(repository Repository, ids IDGenerator, hasher PasswordHasher) *Service {
	return &Service{repository: repository, ids: ids, hasher: hasher, now: func() time.Time { return time.Now().UTC() }}
}

type ValidateActivationInput struct {
	Key   string
	Email string
	Phone string
}

type ActivationValidation struct {
	Valid             bool
	OrganizationID    string
	MaxEstablishments *int
	Role              string
	Plan              *SubscriptionPlan
}

type RegisterInput struct {
	Key              string
	FirstName        string
	LastName         string
	Name             string
	Email            string
	Phone            string
	Username         string
	Password         string
	OrganizationName string
}

type LoginInput struct {
	Identifier string
	Password   string
}

type IssueActivationKeyInput struct {
	OrganizationID    string
	AssignedEmail     string
	AssignedPhone     string
	AssignedRole      string
	Permissions       []string
	MaxUses           int
	MaxEstablishments *int
	ExpiresAt         *time.Time
}

type UpdateOrganizationInput struct {
	Status            *string
	MaxEstablishments *int
}

type IssuedActivationKey struct {
	Key           string
	ActivationKey ActivationKey
}

type CreateEstablishmentInput struct {
	Name                string
	Type                string
	Slug                string
	Phone               string
	Email               string
	Address             string
	Commune             string
	District            string
	City                string
	Country             string
	LogoURL             string
	PrimaryCurrency     string
	AcceptedCurrencies  []string
	ExchangeRate        *float64
	Timezone            string
	PaymentMethods      []string
	OperationalFeatures []string
}

type UpdateEstablishmentInput struct {
	Name                *string
	Type                *string
	Slug                *string
	Phone               *string
	Email               *string
	Address             *string
	Commune             *string
	District            *string
	City                *string
	Country             *string
	LogoURL             *string
	PrimaryCurrency     *string
	AcceptedCurrencies  *[]string
	ExchangeRate        **float64
	Timezone            *string
	PaymentMethods      *[]string
	OperationalFeatures *[]string
	Status              *string
}

type AddMemberInput struct {
	UserID      string
	FirstName   string
	LastName    string
	Email       string
	Phone       string
	Role        string
	Permissions []string
}

type UpdateMemberInput struct {
	Role        *string
	Permissions *[]string
	Status      *string
}

func (s *Service) ValidateActivation(ctx context.Context, input ValidateActivationInput) (ActivationValidation, error) {
	if strings.TrimSpace(input.Key) == "" {
		return ActivationValidation{}, validation.Errors{"key": "activation key is required"}
	}
	key, err := s.repository.GetActivationKey(ctx, hashActivationKey(input.Key))
	if err != nil {
		return ActivationValidation{}, err
	}
	if err := validateActivationKey(key, input.Email, input.Phone, s.now()); err != nil {
		return ActivationValidation{}, err
	}
	var plan *SubscriptionPlan
	if key.PlanID != "" {
		item, err := s.repository.GetSubscriptionPlan(ctx, key.PlanID)
		if err != nil {
			return ActivationValidation{}, err
		}
		plan = &item
	}
	return ActivationValidation{Valid: true, OrganizationID: key.OrganizationID, MaxEstablishments: key.MaxEstablishments, Role: key.AssignedRole, Plan: plan}, nil
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (Registration, error) {
	input.FirstName, input.LastName = normalizedName(input.FirstName, input.LastName, input.Name)
	if details := validateRegister(input); details.HasAny() {
		return Registration{}, details
	}
	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return Registration{}, err
	}
	now := s.now()
	organizationName := strings.TrimSpace(input.OrganizationName)
	if organizationName == "" {
		organizationName = strings.TrimSpace(input.FirstName + " " + input.LastName)
	}
	if organizationName == "" {
		organizationName = "Organisation MEZANI"
	}
	command := RegisterCommand{
		KeyHash: hashActivationKey(input.Key), Now: now,
		User: User{
			ID: s.ids.New("user"), FirstName: strings.TrimSpace(input.FirstName), LastName: strings.TrimSpace(input.LastName),
			Email: strings.ToLower(strings.TrimSpace(input.Email)), Phone: strings.TrimSpace(input.Phone), Username: strings.TrimSpace(input.Username),
			PasswordHash: passwordHash, Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		},
		Organization: Organization{
			ID: s.ids.New("organization"), Name: organizationName, Slug: slugify(organizationName) + "-" + s.ids.New("account"),
			Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		},
		OrganizationMembershipID: s.ids.New("organization_membership"),
		SubscriptionID:           s.ids.New("organization_subscription"),
	}
	return s.repository.Register(ctx, command)
}

func (s *Service) Login(ctx context.Context, input LoginInput) (Registration, error) {
	if strings.TrimSpace(input.Identifier) == "" || input.Password == "" {
		return Registration{}, ErrInvalidCredentials
	}
	registration, err := s.repository.GetLogin(ctx, strings.TrimSpace(input.Identifier))
	if err != nil {
		return Registration{}, ErrInvalidCredentials
	}
	if registration.User.Status != StatusActive || registration.User.PasswordHash == "" || s.hasher.Compare(registration.User.PasswordHash, input.Password) != nil {
		return Registration{}, ErrInvalidCredentials
	}
	return registration, nil
}

func (s *Service) CurrentOrganization(ctx context.Context, userID, organizationID string) (Organization, OrganizationMembership, error) {
	return s.repository.GetCurrentOrganization(ctx, userID, organizationID)
}

func (s *Service) ListEstablishments(ctx context.Context, userID, organizationID string) ([]Establishment, error) {
	if _, _, err := s.repository.GetCurrentOrganization(ctx, userID, organizationID); err != nil {
		return nil, err
	}
	return s.repository.ListEstablishments(ctx, userID, organizationID)
}

func (s *Service) GetEstablishment(ctx context.Context, userID, organizationID, establishmentID string) (Establishment, error) {
	access, err := s.AuthorizeEstablishment(ctx, userID, organizationID, establishmentID, PermissionEstablishmentRead)
	if err != nil {
		return Establishment{}, err
	}
	establishment := access.Establishment
	establishment.Role = access.Membership.Role
	establishment.Permissions = append([]string(nil), access.Membership.Permissions...)
	return establishment, nil
}

func (s *Service) CreateEstablishment(ctx context.Context, userID, organizationID string, input CreateEstablishmentInput) (Establishment, error) {
	if details := validateCreateEstablishment(input); details.HasAny() {
		return Establishment{}, details
	}
	organization, organizationMembership, err := s.repository.GetCurrentOrganization(ctx, userID, organizationID)
	if err != nil {
		return Establishment{}, err
	}
	if organization.Status == StatusSuspended {
		return Establishment{}, ErrOrganizationSuspended
	}
	if (organizationMembership.Role != RoleOwner && organizationMembership.Role != RoleManager) ||
		!HasPermission(organizationMembership.Permissions, PermissionEstablishmentCreate) {
		return Establishment{}, ErrForbidden
	}
	role := RoleManager
	if organizationMembership.Role == RoleOwner {
		role = RoleOwner
	}
	now := s.now()
	establishment := Establishment{
		ID: s.ids.New("establishment"), OrganizationID: organizationID,
		Name: strings.TrimSpace(input.Name), Type: strings.ToUpper(strings.TrimSpace(input.Type)), Slug: strings.TrimSpace(input.Slug),
		Phone: strings.TrimSpace(input.Phone), Email: strings.ToLower(strings.TrimSpace(input.Email)), Address: strings.TrimSpace(input.Address),
		Commune: strings.TrimSpace(input.Commune), District: strings.TrimSpace(input.District), City: defaultString(input.City, "Kinshasa"),
		Country: defaultString(input.Country, "CD"), LogoURL: strings.TrimSpace(input.LogoURL), PrimaryCurrency: strings.ToUpper(defaultString(input.PrimaryCurrency, "CDF")),
		AcceptedCurrencies: normalizeCurrencies(input.AcceptedCurrencies), ExchangeRate: input.ExchangeRate,
		Timezone: defaultString(input.Timezone, "Africa/Kinshasa"), PaymentMethods: compactStrings(input.PaymentMethods),
		OperationalFeatures: compactStrings(input.OperationalFeatures), Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		Role: role, Permissions: PermissionsForRole(role),
	}
	if establishment.Slug == "" {
		establishment.Slug = slugify(establishment.Name) + "-" + s.ids.New("site")
	}
	command := CreateEstablishmentCommand{
		Establishment: establishment,
		Membership: EstablishmentMembership{
			ID: s.ids.New("establishment_membership"), UserID: userID, EstablishmentID: establishment.ID,
			Role: role, Permissions: PermissionsForRole(role), Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		},
		Organization: organization,
		Creator:      organizationMembership,
	}
	return s.repository.CreateEstablishment(ctx, command)
}

func (s *Service) UpdateEstablishment(ctx context.Context, userID, organizationID, establishmentID string, input UpdateEstablishmentInput) (Establishment, error) {
	access, err := s.AuthorizeEstablishment(ctx, userID, organizationID, establishmentID, PermissionEstablishmentUpdate)
	if err != nil {
		return Establishment{}, err
	}
	if input.Type != nil {
		value := strings.ToUpper(strings.TrimSpace(*input.Type))
		if !knownEstablishmentType(value) {
			return Establishment{}, validation.Errors{"type": "unsupported establishment type"}
		}
		input.Type = &value
	}
	if input.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*input.Status))
		if status != StatusActive && status != "INACTIVE" && status != StatusSuspended {
			return Establishment{}, validation.Errors{"status": "status must be ACTIVE, INACTIVE or SUSPENDED"}
		}
		input.Status = &status
	}
	if input.PrimaryCurrency != nil {
		currency := strings.ToUpper(strings.TrimSpace(*input.PrimaryCurrency))
		if currency != "CDF" && currency != "USD" {
			return Establishment{}, validation.Errors{"primary_currency": "primary_currency must be CDF or USD"}
		}
		input.PrimaryCurrency = &currency
	}
	establishment, err := s.repository.UpdateEstablishment(ctx, organizationID, establishmentID, input, s.now())
	if err != nil {
		return Establishment{}, err
	}
	establishment.Role = access.Membership.Role
	establishment.Permissions = append([]string(nil), access.Membership.Permissions...)
	return establishment, nil
}

func (s *Service) ArchiveEstablishment(ctx context.Context, userID, organizationID, establishmentID string) error {
	if _, err := s.AuthorizeEstablishment(ctx, userID, organizationID, establishmentID, PermissionEstablishmentArchive); err != nil {
		return err
	}
	return s.repository.ArchiveEstablishment(ctx, organizationID, establishmentID, s.now())
}

func (s *Service) ListMembers(ctx context.Context, userID, organizationID, establishmentID string) ([]EstablishmentMembership, error) {
	if _, err := s.AuthorizeEstablishment(ctx, userID, organizationID, establishmentID, PermissionMemberRead); err != nil {
		return nil, err
	}
	return s.repository.ListMembers(ctx, establishmentID)
}

func (s *Service) AddMember(ctx context.Context, actorUserID, organizationID, establishmentID string, input AddMemberInput) (EstablishmentMembership, error) {
	access, err := s.AuthorizeEstablishment(ctx, actorUserID, organizationID, establishmentID, PermissionMemberCreate)
	if err != nil {
		return EstablishmentMembership{}, err
	}
	input.Role = strings.ToUpper(strings.TrimSpace(input.Role))
	if !knownMembershipRole(input.Role) || input.Role == RoleOwner {
		return EstablishmentMembership{}, validation.Errors{"role": "role is invalid or cannot be assigned"}
	}
	if strings.TrimSpace(input.UserID) == "" && strings.TrimSpace(input.Email) == "" && strings.TrimSpace(input.Phone) == "" {
		return EstablishmentMembership{}, validation.Errors{"identity": "user_id, email or phone is required"}
	}
	if len(input.Permissions) == 0 {
		input.Permissions = PermissionsForRole(input.Role)
	}
	if !permissionsAreSubset(input.Permissions, access.Membership.Permissions) {
		return EstablishmentMembership{}, ErrForbidden
	}
	now := s.now()
	return s.repository.AddMember(ctx, AddMemberCommand{
		OrganizationID: organizationID,
		Membership: EstablishmentMembership{
			ID: s.ids.New("establishment_membership"), UserID: strings.TrimSpace(input.UserID), EstablishmentID: establishmentID,
			Role: input.Role, Permissions: compactStrings(input.Permissions), Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		},
		User: User{
			ID: s.ids.New("user"), FirstName: strings.TrimSpace(input.FirstName), LastName: strings.TrimSpace(input.LastName),
			Email: strings.ToLower(strings.TrimSpace(input.Email)), Phone: strings.TrimSpace(input.Phone), Status: StatusInvited,
			CreatedAt: now, UpdatedAt: now,
		},
		OrganizationMembershipID: s.ids.New("organization_membership"),
	})
}

func (s *Service) UpdateMember(ctx context.Context, actorUserID, organizationID, establishmentID, membershipID string, input UpdateMemberInput) (EstablishmentMembership, error) {
	access, err := s.AuthorizeEstablishment(ctx, actorUserID, organizationID, establishmentID, PermissionMemberUpdate)
	if err != nil {
		return EstablishmentMembership{}, err
	}
	if input.Role != nil {
		role := strings.ToUpper(strings.TrimSpace(*input.Role))
		if !knownMembershipRole(role) || role == RoleOwner {
			return EstablishmentMembership{}, validation.Errors{"role": "role is invalid or cannot be assigned"}
		}
		input.Role = &role
		if input.Permissions == nil {
			permissions := PermissionsForRole(role)
			input.Permissions = &permissions
		}
	}
	if input.Permissions != nil && !permissionsAreSubset(*input.Permissions, access.Membership.Permissions) {
		return EstablishmentMembership{}, ErrForbidden
	}
	if input.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*input.Status))
		if status != StatusActive && status != StatusInvited && status != StatusSuspended {
			return EstablishmentMembership{}, validation.Errors{"status": "status must be ACTIVE, INVITED or SUSPENDED"}
		}
		input.Status = &status
	}
	return s.repository.UpdateMember(ctx, establishmentID, membershipID, input, s.now())
}

func (s *Service) RemoveMember(ctx context.Context, actorUserID, organizationID, establishmentID, membershipID string) error {
	if _, err := s.AuthorizeEstablishment(ctx, actorUserID, organizationID, establishmentID, PermissionMemberRemove); err != nil {
		return err
	}
	return s.repository.RemoveMember(ctx, establishmentID, membershipID, s.now())
}

func (s *Service) AuthorizeEstablishment(ctx context.Context, userID, organizationID, establishmentID, permission string) (EstablishmentAccess, error) {
	organization, _, err := s.repository.GetCurrentOrganization(ctx, userID, organizationID)
	if err != nil {
		return EstablishmentAccess{}, err
	}
	if organization.Status == StatusSuspended {
		return EstablishmentAccess{}, ErrOrganizationSuspended
	}
	access, err := s.repository.GetEstablishmentAccess(ctx, userID, organizationID, establishmentID)
	if err != nil {
		return EstablishmentAccess{}, err
	}
	if access.Membership.Status != StatusActive || access.Establishment.Status == StatusSuspended {
		return EstablishmentAccess{}, ErrForbidden
	}
	if permission != "" && !HasPermission(access.Membership.Permissions, permission) {
		return EstablishmentAccess{}, ErrForbidden
	}
	return access, nil
}

func (s *Service) IssueActivationKey(ctx context.Context, input IssueActivationKeyInput) (IssuedActivationKey, error) {
	if input.MaxUses <= 0 {
		input.MaxUses = 1
	}
	role := strings.ToUpper(strings.TrimSpace(input.AssignedRole))
	if role == "" {
		role = RoleOwner
	}
	if role != RoleOwner && role != RoleManager {
		return IssuedActivationKey{}, validation.Errors{"assigned_role": "assigned_role must be OWNER or MANAGER"}
	}
	if input.MaxEstablishments != nil && *input.MaxEstablishments <= 0 {
		return IssuedActivationKey{}, validation.Errors{"max_establishments": "max_establishments must be greater than zero"}
	}
	raw, err := newActivationKey()
	if err != nil {
		return IssuedActivationKey{}, err
	}
	permissions := compactStrings(input.Permissions)
	if len(permissions) == 0 {
		permissions = PermissionsForRole(role)
	}
	now := s.now()
	key := ActivationKey{
		ID: s.ids.New("activation_key"), KeyHash: hashActivationKey(raw), OrganizationID: strings.TrimSpace(input.OrganizationID),
		AssignedEmail: strings.ToLower(strings.TrimSpace(input.AssignedEmail)), AssignedPhone: strings.TrimSpace(input.AssignedPhone),
		AssignedRole: role, Permissions: permissions, MaxUses: input.MaxUses, MaxEstablishments: input.MaxEstablishments,
		ExpiresAt: input.ExpiresAt, Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	created, err := s.repository.CreateActivationKey(ctx, key)
	if err != nil {
		return IssuedActivationKey{}, err
	}
	return IssuedActivationKey{Key: raw, ActivationKey: created}, nil
}

func (s *Service) RevokeActivationKey(ctx context.Context, keyID string) error {
	return s.repository.RevokeActivationKey(ctx, strings.TrimSpace(keyID), s.now())
}

func (s *Service) UpdateOrganization(ctx context.Context, organizationID string, input UpdateOrganizationInput) (Organization, error) {
	organizationID = strings.TrimSpace(organizationID)
	if organizationID == "" {
		return Organization{}, ErrOrganizationNotFound
	}
	if input.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*input.Status))
		if status != StatusActive && status != StatusSuspended && status != StatusTrial {
			return Organization{}, validation.Errors{"status": "status must be ACTIVE, SUSPENDED or TRIAL"}
		}
		input.Status = &status
	}
	if input.MaxEstablishments != nil && *input.MaxEstablishments < 0 {
		return Organization{}, validation.Errors{"max_establishments": "max_establishments cannot be negative"}
	}
	return s.repository.UpdateOrganization(ctx, organizationID, input, s.now())
}

func validateActivationKey(key ActivationKey, email, phone string, now time.Time) error {
	switch key.Status {
	case StatusRevoked:
		return ErrActivationKeyRevoked
	case StatusExpired:
		return ErrActivationKeyExpired
	case StatusUsed:
		return ErrActivationKeyUsed
	case StatusActive:
	default:
		return ErrActivationKeyInvalid
	}
	if key.ExpiresAt != nil && !now.Before(*key.ExpiresAt) {
		return ErrActivationKeyExpired
	}
	if key.UsedCount >= key.MaxUses {
		return ErrActivationKeyUsed
	}
	if key.AssignedEmail != "" && !strings.EqualFold(key.AssignedEmail, strings.TrimSpace(email)) {
		return ErrActivationIdentityMismatch
	}
	if key.AssignedPhone != "" && key.AssignedPhone != strings.TrimSpace(phone) {
		return ErrActivationIdentityMismatch
	}
	return nil
}

func permissionsAreSubset(requested, allowed []string) bool {
	for _, permission := range requested {
		if !HasPermission(allowed, permission) {
			return false
		}
	}
	return true
}

func validateRegister(input RegisterInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.Key) == "" {
		details.Add("key", "activation key is required")
	}
	if strings.TrimSpace(input.FirstName) == "" && strings.TrimSpace(input.LastName) == "" {
		details.Add("name", "name is required")
	}
	if strings.TrimSpace(input.Email) == "" && strings.TrimSpace(input.Phone) == "" {
		details.Add("identity", "email or phone is required")
	}
	if len(input.Password) < 8 {
		details.Add("password", "password must contain at least 8 characters")
	}
	return details
}

func validateCreateEstablishment(input CreateEstablishmentInput) validation.Errors {
	details := validation.NewErrors()
	if strings.TrimSpace(input.Name) == "" {
		details.Add("name", "name is required")
	}
	if !knownEstablishmentType(strings.ToUpper(strings.TrimSpace(input.Type))) {
		details.Add("type", "unsupported establishment type")
	}
	if currency := strings.ToUpper(defaultString(input.PrimaryCurrency, "CDF")); currency != "CDF" && currency != "USD" {
		details.Add("primary_currency", "primary_currency must be CDF or USD")
	}
	return details
}

func knownEstablishmentType(value string) bool {
	switch value {
	case "RESTAURANT", "BAR", "MAQUIS", "LOUNGE", "TERRACE", "FAST_FOOD", "CAFE", "OTHER":
		return true
	default:
		return false
	}
}

func knownMembershipRole(value string) bool {
	switch value {
	case RoleOwner, RoleManager, RoleCashier, RoleWaiter, RoleBartender, RoleKitchen, RoleStorekeeper, RoleAccountant:
		return true
	default:
		return false
	}
}

func normalizedName(firstName, lastName, name string) (string, string) {
	if strings.TrimSpace(firstName) != "" || strings.TrimSpace(lastName) != "" {
		return strings.TrimSpace(firstName), strings.TrimSpace(lastName)
	}
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

var slugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = slugInvalid.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if value == "" {
		return "establishment"
	}
	return value
}

func newActivationKey() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "MZ-" + base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashActivationKey(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func normalizeCurrencies(values []string) []string {
	if len(values) == 0 {
		return []string{"CDF"}
	}
	result := make([]string, 0, len(values))
	for _, value := range compactStrings(values) {
		value = strings.ToUpper(value)
		if value == "CDF" || value == "USD" {
			result = append(result, value)
		}
	}
	if len(result) == 0 {
		return []string{"CDF"}
	}
	return compactStrings(result)
}

func activationError(err error) bool {
	return errors.Is(err, ErrActivationKeyInvalid) || errors.Is(err, ErrActivationKeyExpired) ||
		errors.Is(err, ErrActivationKeyRevoked) || errors.Is(err, ErrActivationKeyUsed) ||
		errors.Is(err, ErrActivationIdentityMismatch)
}
