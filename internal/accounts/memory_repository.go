package accounts

import (
	"context"
	"strings"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu                      sync.RWMutex
	users                   map[string]User
	organizations           map[string]Organization
	organizationMemberships map[string]OrganizationMembership
	establishments          map[string]Establishment
	memberships             map[string]EstablishmentMembership
	activationKeys          map[string]ActivationKey
	subscriptionPlans       map[string]SubscriptionPlan
	subscriptionCheckouts   map[string]SubscriptionCheckout
	subscriptions           map[string]OrganizationSubscription
}

func NewMemoryRepository() *MemoryRepository {
	repository := &MemoryRepository{
		users: make(map[string]User), organizations: make(map[string]Organization),
		organizationMemberships: make(map[string]OrganizationMembership), establishments: make(map[string]Establishment),
		memberships: make(map[string]EstablishmentMembership), activationKeys: make(map[string]ActivationKey),
		subscriptionPlans: make(map[string]SubscriptionPlan), subscriptionCheckouts: make(map[string]SubscriptionCheckout),
		subscriptions: make(map[string]OrganizationSubscription),
	}
	repository.seedDefaultSubscriptionPlans(time.Now().UTC())
	return repository
}

func (r *MemoryRepository) seedDefaultSubscriptionPlans(now time.Time) {
	liteLimit := 1
	standardLimit := 3
	for _, plan := range []SubscriptionPlan{
		{
			ID: "plan_lite", Code: "LITE", Name: "MEZANI Lite", Description: "10 USD/month for one establishment.",
			PriceAmountMinor: 1000, Currency: "USD", BillingPeriodMonths: 1, MaxEstablishments: &liteLimit,
			Status: StatusActive, SortOrder: 10, CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "plan_standard", Code: "STANDARD", Name: "MEZANI Standard", Description: "30 USD/month for up to three establishments.",
			PriceAmountMinor: 3000, Currency: "USD", BillingPeriodMonths: 1, MaxEstablishments: &standardLimit,
			Status: StatusActive, SortOrder: 20, CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "plan_pro", Code: "PRO", Name: "MEZANI Pro", Description: "100 USD/month for unlimited establishments.",
			PriceAmountMinor: 10000, Currency: "USD", BillingPeriodMonths: 1, MaxEstablishments: nil,
			Status: StatusActive, SortOrder: 30, CreatedAt: now, UpdatedAt: now,
		},
	} {
		r.subscriptionPlans[plan.ID] = cloneSubscriptionPlan(plan)
	}
}

func (r *MemoryRepository) GetActivationKey(_ context.Context, keyHash string) (ActivationKey, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key, ok := r.activationKeys[keyHash]
	if !ok {
		return ActivationKey{}, ErrActivationKeyInvalid
	}
	return cloneActivationKey(key), nil
}

func (r *MemoryRepository) CreateActivationKey(_ context.Context, key ActivationKey) (ActivationKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.activationKeys[key.KeyHash]; exists {
		return ActivationKey{}, ErrConflict
	}
	if key.OrganizationID != "" {
		if _, exists := r.organizations[key.OrganizationID]; !exists {
			return ActivationKey{}, ErrOrganizationNotFound
		}
	}
	r.activationKeys[key.KeyHash] = cloneActivationKey(key)
	return cloneActivationKey(key), nil
}

func (r *MemoryRepository) RevokeActivationKey(_ context.Context, keyID string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for hash, key := range r.activationKeys {
		if key.ID != keyID {
			continue
		}
		key.Status, key.UpdatedAt = StatusRevoked, now
		r.activationKeys[hash] = key
		return nil
	}
	return ErrActivationKeyInvalid
}

func (r *MemoryRepository) UpdateOrganization(_ context.Context, organizationID string, input UpdateOrganizationInput, now time.Time) (Organization, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	organization, ok := r.organizations[organizationID]
	if !ok {
		return Organization{}, ErrOrganizationNotFound
	}
	if input.Status != nil {
		organization.Status = *input.Status
	}
	if input.MaxEstablishments != nil {
		limit := *input.MaxEstablishments
		organization.MaxEstablishments = &limit
	}
	organization.UpdatedAt = now
	r.organizations[organizationID] = organization
	return cloneOrganization(organization), nil
}

func (r *MemoryRepository) Register(_ context.Context, command RegisterCommand) (Registration, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key, ok := r.activationKeys[command.KeyHash]
	if !ok {
		return Registration{}, ErrActivationKeyInvalid
	}
	if err := validateActivationKey(key, command.User.Email, command.User.Phone, command.Now); err != nil {
		return Registration{}, err
	}

	lookupEmail, lookupPhone := command.User.Email, command.User.Phone
	if key.AssignedEmail != "" {
		lookupPhone = ""
	} else if key.AssignedPhone != "" {
		lookupEmail = ""
	}
	user, found := r.findUser("", lookupEmail, lookupPhone)
	if !found {
		user = command.User
	} else {
		if key.AssignedEmail == "" && key.AssignedPhone == "" {
			return Registration{}, ErrConflict
		}
		if key.AssignedEmail != "" && !strings.EqualFold(user.Email, key.AssignedEmail) {
			return Registration{}, ErrActivationIdentityMismatch
		}
		if key.AssignedPhone != "" && user.Phone != key.AssignedPhone {
			return Registration{}, ErrActivationIdentityMismatch
		}
		user.FirstName, user.LastName, user.PasswordHash, user.Status, user.UpdatedAt = command.User.FirstName, command.User.LastName, command.User.PasswordHash, StatusActive, command.Now
		if command.User.Email != "" {
			user.Email = command.User.Email
		}
		if command.User.Phone != "" {
			user.Phone = command.User.Phone
		}
		if command.User.Username != "" {
			user.Username = command.User.Username
		}
	}
	r.users[user.ID] = cloneUser(user)

	var organization Organization
	if key.OrganizationID == "" {
		organization = command.Organization
		organization.OwnerUserID = user.ID
		organization.MaxEstablishments = cloneInt(key.MaxEstablishments)
		r.organizations[organization.ID] = cloneOrganization(organization)
		key.OrganizationID = organization.ID
	} else {
		var exists bool
		organization, exists = r.organizations[key.OrganizationID]
		if !exists {
			return Registration{}, ErrOrganizationNotFound
		}
	}
	if organization.Status == StatusSuspended {
		return Registration{}, ErrOrganizationSuspended
	}
	role := key.AssignedRole
	if role == "" {
		role = RoleOwner
	}
	permissions := append([]string(nil), key.Permissions...)
	if len(permissions) == 0 {
		permissions = PermissionsForRole(role)
	}
	membership, exists := r.findOrganizationMembership(user.ID, organization.ID)
	if !exists {
		membership = OrganizationMembership{ID: command.OrganizationMembershipID, UserID: user.ID, OrganizationID: organization.ID, Role: role, Permissions: permissions, Status: StatusActive, CreatedAt: command.Now, UpdatedAt: command.Now}
	} else if membership.Role != RoleOwner {
		membership.Role, membership.Permissions, membership.Status, membership.UpdatedAt = role, permissions, StatusActive, command.Now
	}
	r.organizationMemberships[membership.ID] = cloneOrganizationMembership(membership)
	if key.PlanID != "" {
		subscription, plan, err := r.activatePaidSubscription(organization, key, command.SubscriptionID, command.Now)
		if err != nil {
			return Registration{}, err
		}
		r.subscriptions[subscription.ID] = cloneOrganizationSubscription(subscription)
		organization.MaxEstablishments = cloneInt(plan.MaxEstablishments)
		r.organizations[organization.ID] = cloneOrganization(organization)
	}

	key.UsedCount++
	if key.UsedCount >= key.MaxUses {
		key.Status = StatusUsed
	}
	key.UpdatedAt = command.Now
	r.activationKeys[command.KeyHash] = cloneActivationKey(key)
	return Registration{User: cloneUser(user), Organization: cloneOrganization(organization), OrganizationMembership: cloneOrganizationMembership(membership)}, nil
}

func (r *MemoryRepository) GetLogin(_ context.Context, identifier string) (Registration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	identifier = strings.TrimSpace(identifier)
	var user User
	found := false
	for _, candidate := range r.users {
		if strings.EqualFold(candidate.Email, identifier) || strings.EqualFold(candidate.Phone, identifier) || strings.EqualFold(candidate.Username, identifier) {
			user, found = candidate, true
			break
		}
	}
	if !found {
		return Registration{}, ErrUserNotFound
	}
	for _, membership := range r.organizationMemberships {
		if membership.UserID != user.ID || membership.Status != StatusActive {
			continue
		}
		organization, ok := r.organizations[membership.OrganizationID]
		if !ok {
			continue
		}
		return Registration{User: cloneUser(user), Organization: cloneOrganization(organization), OrganizationMembership: cloneOrganizationMembership(membership)}, nil
	}
	return Registration{}, ErrOrganizationNotFound
}

func (r *MemoryRepository) GetCurrentOrganization(_ context.Context, userID, organizationID string) (Organization, OrganizationMembership, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	membership, ok := r.findOrganizationMembership(userID, organizationID)
	if !ok || membership.Status != StatusActive {
		return Organization{}, OrganizationMembership{}, ErrForbidden
	}
	organization, ok := r.organizations[organizationID]
	if !ok {
		return Organization{}, OrganizationMembership{}, ErrOrganizationNotFound
	}
	return cloneOrganization(organization), cloneOrganizationMembership(membership), nil
}

func (r *MemoryRepository) ListEstablishments(_ context.Context, userID, organizationID string) ([]Establishment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Establishment, 0)
	for _, membership := range r.memberships {
		if membership.UserID != userID || membership.Status != StatusActive {
			continue
		}
		establishment, ok := r.establishments[membership.EstablishmentID]
		if !ok || establishment.OrganizationID != organizationID {
			continue
		}
		establishment.Role = membership.Role
		establishment.Permissions = append([]string(nil), membership.Permissions...)
		items = append(items, cloneEstablishment(establishment))
	}
	return items, nil
}

func (r *MemoryRepository) CreateEstablishment(_ context.Context, command CreateEstablishmentCommand) (Establishment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	organization, ok := r.organizations[command.Organization.ID]
	if !ok {
		return Establishment{}, ErrOrganizationNotFound
	}
	if organization.Status == StatusSuspended {
		return Establishment{}, ErrOrganizationSuspended
	}
	creator, ok := r.findOrganizationMembership(command.Membership.UserID, organization.ID)
	if !ok || creator.Status != StatusActive || !HasPermission(creator.Permissions, PermissionEstablishmentCreate) {
		return Establishment{}, ErrForbidden
	}
	limit, err := r.subscriptionLimit(organization, command.Establishment.CreatedAt)
	if err != nil {
		return Establishment{}, err
	}
	if limit != nil && r.countActiveEstablishments(organization.ID) >= *limit {
		return Establishment{}, ErrEstablishmentLimitReached
	}
	for _, item := range r.establishments {
		if strings.EqualFold(item.Slug, command.Establishment.Slug) {
			return Establishment{}, ErrConflict
		}
	}
	r.establishments[command.Establishment.ID] = cloneEstablishment(command.Establishment)
	r.memberships[command.Membership.ID] = cloneEstablishmentMembership(command.Membership)
	return cloneEstablishment(command.Establishment), nil
}

func (r *MemoryRepository) UpdateEstablishment(_ context.Context, organizationID, establishmentID string, input UpdateEstablishmentInput, now time.Time) (Establishment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.establishments[establishmentID]
	if !ok || item.OrganizationID != organizationID {
		return Establishment{}, ErrEstablishmentNotFound
	}
	if input.Name != nil {
		item.Name = strings.TrimSpace(*input.Name)
	}
	if input.Type != nil {
		item.Type = strings.ToUpper(strings.TrimSpace(*input.Type))
	}
	if input.Slug != nil {
		item.Slug = strings.TrimSpace(*input.Slug)
	}
	if input.Phone != nil {
		item.Phone = strings.TrimSpace(*input.Phone)
	}
	if input.Email != nil {
		item.Email = strings.TrimSpace(*input.Email)
	}
	if input.Address != nil {
		item.Address = strings.TrimSpace(*input.Address)
	}
	if input.Commune != nil {
		item.Commune = strings.TrimSpace(*input.Commune)
	}
	if input.District != nil {
		item.District = strings.TrimSpace(*input.District)
	}
	if input.City != nil {
		item.City = strings.TrimSpace(*input.City)
	}
	if input.Country != nil {
		item.Country = strings.TrimSpace(*input.Country)
	}
	if input.LogoURL != nil {
		item.LogoURL = strings.TrimSpace(*input.LogoURL)
	}
	if input.PrimaryCurrency != nil {
		item.PrimaryCurrency = strings.TrimSpace(*input.PrimaryCurrency)
	}
	if input.AcceptedCurrencies != nil {
		item.AcceptedCurrencies = append([]string(nil), (*input.AcceptedCurrencies)...)
	}
	if input.ExchangeRate != nil {
		item.ExchangeRate = cloneFloat(*input.ExchangeRate)
	}
	if input.Timezone != nil {
		item.Timezone = strings.TrimSpace(*input.Timezone)
	}
	if input.PaymentMethods != nil {
		item.PaymentMethods = append([]string(nil), (*input.PaymentMethods)...)
	}
	if input.OperationalFeatures != nil {
		item.OperationalFeatures = append([]string(nil), (*input.OperationalFeatures)...)
	}
	if input.Status != nil {
		item.Status = strings.ToUpper(strings.TrimSpace(*input.Status))
	}
	item.UpdatedAt = now
	r.establishments[establishmentID] = cloneEstablishment(item)
	return cloneEstablishment(item), nil
}

func (r *MemoryRepository) ArchiveEstablishment(_ context.Context, organizationID, establishmentID string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.establishments[establishmentID]
	if !ok || item.OrganizationID != organizationID {
		return ErrEstablishmentNotFound
	}
	item.Status, item.UpdatedAt = "INACTIVE", now
	r.establishments[establishmentID] = item
	return nil
}

func (r *MemoryRepository) GetEstablishmentAccess(_ context.Context, userID, organizationID, establishmentID string) (EstablishmentAccess, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	establishment, ok := r.establishments[establishmentID]
	if !ok || establishment.OrganizationID != organizationID {
		return EstablishmentAccess{}, ErrEstablishmentNotFound
	}
	membership, ok := r.findEstablishmentMembership(userID, establishmentID)
	if !ok {
		return EstablishmentAccess{}, ErrForbidden
	}
	legacyRole, _ := legacyRoleAndGrade(establishmentID, membership.Role)
	return EstablishmentAccess{Establishment: cloneEstablishment(establishment), Membership: cloneEstablishmentMembership(membership), LegacyRoleID: legacyRole}, nil
}

func (r *MemoryRepository) ListMembers(_ context.Context, establishmentID string) ([]EstablishmentMembership, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]EstablishmentMembership, 0)
	for _, membership := range r.memberships {
		if membership.EstablishmentID != establishmentID {
			continue
		}
		membership.User = cloneUser(r.users[membership.UserID])
		items = append(items, cloneEstablishmentMembership(membership))
	}
	return items, nil
}

func (r *MemoryRepository) AddMember(_ context.Context, command AddMemberCommand) (EstablishmentMembership, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	establishment, ok := r.establishments[command.Membership.EstablishmentID]
	if !ok || establishment.OrganizationID != command.OrganizationID {
		return EstablishmentMembership{}, ErrEstablishmentNotFound
	}
	user, found := r.findUser(command.Membership.UserID, command.User.Email, command.User.Phone)
	if !found {
		user = command.User
		r.users[user.ID] = cloneUser(user)
	}
	if _, exists := r.findEstablishmentMembership(user.ID, command.Membership.EstablishmentID); exists {
		return EstablishmentMembership{}, ErrConflict
	}
	command.Membership.UserID = user.ID
	command.Membership.User = user
	r.memberships[command.Membership.ID] = cloneEstablishmentMembership(command.Membership)
	if membership, exists := r.findOrganizationMembership(user.ID, command.OrganizationID); !exists {
		role := RoleMember
		if command.Membership.Role == RoleManager {
			role = RoleManager
		}
		r.organizationMemberships[command.OrganizationMembershipID] = OrganizationMembership{ID: command.OrganizationMembershipID, UserID: user.ID, OrganizationID: command.OrganizationID, Role: role, Permissions: append([]string(nil), command.Membership.Permissions...), Status: StatusActive, CreatedAt: command.Membership.CreatedAt, UpdatedAt: command.Membership.UpdatedAt}
	} else if membership.Status != StatusActive {
		membership.Status = StatusActive
		r.organizationMemberships[membership.ID] = membership
	}
	return cloneEstablishmentMembership(command.Membership), nil
}

func (r *MemoryRepository) UpdateMember(_ context.Context, establishmentID, membershipID string, input UpdateMemberInput, now time.Time) (EstablishmentMembership, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	membership, ok := r.memberships[membershipID]
	if !ok || membership.EstablishmentID != establishmentID {
		return EstablishmentMembership{}, ErrMembershipNotFound
	}
	if membership.Role == RoleOwner {
		return EstablishmentMembership{}, ErrForbidden
	}
	if input.Role != nil {
		membership.Role = *input.Role
	}
	if input.Permissions != nil {
		membership.Permissions = append([]string(nil), (*input.Permissions)...)
	}
	if input.Status != nil {
		membership.Status = *input.Status
	}
	membership.UpdatedAt = now
	r.memberships[membershipID] = cloneEstablishmentMembership(membership)
	if input.Permissions != nil || input.Role != nil {
		establishment := r.establishments[establishmentID]
		if organizationMembership, exists := r.findOrganizationMembership(membership.UserID, establishment.OrganizationID); exists {
			if input.Permissions != nil {
				organizationMembership.Permissions = append([]string(nil), (*input.Permissions)...)
			}
			if input.Role != nil {
				organizationMembership.Role = RoleMember
				if *input.Role == RoleManager {
					organizationMembership.Role = RoleManager
				}
			}
			organizationMembership.UpdatedAt = now
			r.organizationMemberships[organizationMembership.ID] = organizationMembership
		}
	}
	return cloneEstablishmentMembership(membership), nil
}

func (r *MemoryRepository) RemoveMember(_ context.Context, establishmentID, membershipID string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	membership, ok := r.memberships[membershipID]
	if !ok || membership.EstablishmentID != establishmentID {
		return ErrMembershipNotFound
	}
	if membership.Role == RoleOwner {
		return ErrForbidden
	}
	membership.Status, membership.UpdatedAt = StatusSuspended, now
	r.memberships[membershipID] = membership
	return nil
}

func (r *MemoryRepository) findUser(userID, email, phone string) (User, bool) {
	if userID != "" {
		if user, ok := r.users[userID]; ok {
			return user, true
		}
	}
	for _, user := range r.users {
		if email != "" && strings.EqualFold(user.Email, email) {
			return user, true
		}
		if phone != "" && strings.EqualFold(user.Phone, phone) {
			return user, true
		}
	}
	return User{}, false
}

func (r *MemoryRepository) findOrganizationMembership(userID, organizationID string) (OrganizationMembership, bool) {
	for _, membership := range r.organizationMemberships {
		if membership.UserID == userID && membership.OrganizationID == organizationID {
			return membership, true
		}
	}
	return OrganizationMembership{}, false
}

func (r *MemoryRepository) findEstablishmentMembership(userID, establishmentID string) (EstablishmentMembership, bool) {
	for _, membership := range r.memberships {
		if membership.UserID == userID && membership.EstablishmentID == establishmentID {
			return membership, true
		}
	}
	return EstablishmentMembership{}, false
}

func (r *MemoryRepository) countActiveEstablishments(organizationID string) int {
	count := 0
	for _, establishment := range r.establishments {
		if establishment.OrganizationID == organizationID && establishment.Status != "INACTIVE" {
			count++
		}
	}
	return count
}

func cloneUser(item User) User { return item }
func cloneInt(value *int) *int {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
func cloneFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
func cloneOrganization(item Organization) Organization {
	item.MaxEstablishments = cloneInt(item.MaxEstablishments)
	return item
}
func cloneOrganizationMembership(item OrganizationMembership) OrganizationMembership {
	item.Permissions = append([]string(nil), item.Permissions...)
	return item
}
func cloneActivationKey(item ActivationKey) ActivationKey {
	item.Permissions = append([]string(nil), item.Permissions...)
	item.MaxEstablishments = cloneInt(item.MaxEstablishments)
	if item.ExpiresAt != nil {
		copy := *item.ExpiresAt
		item.ExpiresAt = &copy
	}
	return item
}
func cloneSubscriptionPlan(item SubscriptionPlan) SubscriptionPlan {
	item.MaxEstablishments = cloneInt(item.MaxEstablishments)
	return item
}
func cloneEstablishment(item Establishment) Establishment {
	item.AcceptedCurrencies = append([]string(nil), item.AcceptedCurrencies...)
	item.PaymentMethods = append([]string(nil), item.PaymentMethods...)
	item.OperationalFeatures = append([]string(nil), item.OperationalFeatures...)
	item.Permissions = append([]string(nil), item.Permissions...)
	item.ExchangeRate = cloneFloat(item.ExchangeRate)
	return item
}
func cloneEstablishmentMembership(item EstablishmentMembership) EstablishmentMembership {
	item.Permissions = append([]string(nil), item.Permissions...)
	item.User = cloneUser(item.User)
	return item
}
