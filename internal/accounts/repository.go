package accounts

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mezani-resto-api/internal/restaurants"
)

type RegisterCommand struct {
	KeyHash                  string
	Now                      time.Time
	User                     User
	Organization             Organization
	OrganizationMembershipID string
	SubscriptionID           string
}

type CreateEstablishmentCommand struct {
	Establishment Establishment
	Membership    EstablishmentMembership
	Organization  Organization
	Creator       OrganizationMembership
}

type AddMemberCommand struct {
	OrganizationID           string
	Membership               EstablishmentMembership
	User                     User
	OrganizationMembershipID string
}

type ConfirmSubscriptionCheckoutCommand struct {
	CheckoutID        string
	ProviderReference string
	ActivationKey     ActivationKey
	Now               time.Time
}

type ActivateSubscriptionCommand struct {
	KeyHash        string
	OrganizationID string
	UserID         string
	Email          string
	Phone          string
	SubscriptionID string
	Now            time.Time
}

type Repository interface {
	ListSubscriptionPlans(ctx context.Context) ([]SubscriptionPlan, error)
	GetSubscriptionPlan(ctx context.Context, planID string) (SubscriptionPlan, error)
	CreateSubscriptionPlan(ctx context.Context, plan SubscriptionPlan) (SubscriptionPlan, error)
	UpdateSubscriptionPlan(ctx context.Context, planID string, input UpdateSubscriptionPlanInput, now time.Time) (SubscriptionPlan, error)
	CreateSubscriptionCheckout(ctx context.Context, checkout SubscriptionCheckout) (SubscriptionCheckout, error)
	ConfirmSubscriptionCheckout(ctx context.Context, command ConfirmSubscriptionCheckoutCommand) (SubscriptionCheckout, SubscriptionPlan, ActivationKey, error)
	GetSubscriptionEntitlement(ctx context.Context, organizationID string, now time.Time) (SubscriptionEntitlement, error)
	ActivateSubscription(ctx context.Context, command ActivateSubscriptionCommand) (SubscriptionEntitlement, error)
	GetActivationKey(ctx context.Context, keyHash string) (ActivationKey, error)
	CreateActivationKey(ctx context.Context, key ActivationKey) (ActivationKey, error)
	RevokeActivationKey(ctx context.Context, keyID string, now time.Time) error
	UpdateOrganization(ctx context.Context, organizationID string, input UpdateOrganizationInput, now time.Time) (Organization, error)
	Register(ctx context.Context, command RegisterCommand) (Registration, error)
	GetLogin(ctx context.Context, identifier string) (Registration, error)
	GetCurrentOrganization(ctx context.Context, userID, organizationID string) (Organization, OrganizationMembership, error)
	ListEstablishments(ctx context.Context, userID, organizationID string) ([]Establishment, error)
	CreateEstablishment(ctx context.Context, command CreateEstablishmentCommand) (Establishment, error)
	UpdateEstablishment(ctx context.Context, organizationID, establishmentID string, input UpdateEstablishmentInput, now time.Time) (Establishment, error)
	ArchiveEstablishment(ctx context.Context, organizationID, establishmentID string, now time.Time) error
	GetEstablishmentAccess(ctx context.Context, userID, organizationID, establishmentID string) (EstablishmentAccess, error)
	ListMembers(ctx context.Context, establishmentID string) ([]EstablishmentMembership, error)
	AddMember(ctx context.Context, command AddMemberCommand) (EstablishmentMembership, error)
	UpdateMember(ctx context.Context, establishmentID, membershipID string, input UpdateMemberInput, now time.Time) (EstablishmentMembership, error)
	RemoveMember(ctx context.Context, establishmentID, membershipID string, now time.Time) error
}

type GORMRepository struct {
	db *gorm.DB
}

func NewGORMRepository(db *gorm.DB) *GORMRepository {
	return &GORMRepository{db: db}
}

func (r *GORMRepository) GetActivationKey(ctx context.Context, keyHash string) (ActivationKey, error) {
	var record activationKeyRecord
	if err := r.db.WithContext(ctx).Where("key_hash = ?", keyHash).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ActivationKey{}, ErrActivationKeyInvalid
		}
		return ActivationKey{}, err
	}
	return record.toModel(), nil
}

func (r *GORMRepository) CreateActivationKey(ctx context.Context, key ActivationKey) (ActivationKey, error) {
	if key.OrganizationID != "" {
		var count int64
		if err := r.db.WithContext(ctx).Model(&organizationRecord{}).Where("id = ?", key.OrganizationID).Count(&count).Error; err != nil {
			return ActivationKey{}, err
		}
		if count == 0 {
			return ActivationKey{}, ErrOrganizationNotFound
		}
	}
	if err := r.db.WithContext(ctx).Create(newActivationKeyRecord(key)).Error; err != nil {
		return ActivationKey{}, conflictError(err)
	}
	return key, nil
}

func (r *GORMRepository) RevokeActivationKey(ctx context.Context, keyID string, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&activationKeyRecord{}).Where("id = ?", keyID).Updates(map[string]any{"status": StatusRevoked, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrActivationKeyInvalid
	}
	return nil
}

func (r *GORMRepository) UpdateOrganization(ctx context.Context, organizationID string, input UpdateOrganizationInput, now time.Time) (Organization, error) {
	updates := map[string]any{"updated_at": now}
	if input.Status != nil {
		updates["status"] = *input.Status
	}
	if input.MaxEstablishments != nil {
		updates["max_establishments"] = *input.MaxEstablishments
	}
	result := r.db.WithContext(ctx).Model(&organizationRecord{}).Where("id = ?", organizationID).Updates(updates)
	if result.Error != nil {
		return Organization{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Organization{}, ErrOrganizationNotFound
	}
	var record organizationRecord
	if err := r.db.WithContext(ctx).Where("id = ?", organizationID).First(&record).Error; err != nil {
		return Organization{}, err
	}
	return record.toModel(), nil
}

func (r *GORMRepository) Register(ctx context.Context, command RegisterCommand) (Registration, error) {
	var result Registration
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var keyRecord activationKeyRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("key_hash = ?", command.KeyHash).First(&keyRecord).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrActivationKeyInvalid
			}
			return err
		}
		key := keyRecord.toModel()
		if err := validateActivationKey(key, command.User.Email, command.User.Phone, command.Now); err != nil {
			return err
		}

		lookupEmail, lookupPhone := command.User.Email, command.User.Phone
		if key.AssignedEmail != "" {
			lookupPhone = ""
		} else if key.AssignedPhone != "" {
			lookupEmail = ""
		}
		user, err := findUser(tx, "", lookupEmail, lookupPhone)
		if errors.Is(err, ErrUserNotFound) {
			user = command.User
			if err := tx.Create(newUserRecord(user)).Error; err != nil {
				return conflictError(err)
			}
		} else if err != nil {
			return err
		} else {
			if key.AssignedEmail == "" && key.AssignedPhone == "" {
				return ErrConflict
			}
			if key.AssignedEmail != "" && !strings.EqualFold(user.Email, key.AssignedEmail) {
				return ErrActivationIdentityMismatch
			}
			if key.AssignedPhone != "" && user.Phone != key.AssignedPhone {
				return ErrActivationIdentityMismatch
			}
			updates := map[string]any{
				"first_name": command.User.FirstName, "last_name": command.User.LastName,
				"password_hash": command.User.PasswordHash, "status": StatusActive, "updated_at": command.Now,
			}
			if command.User.Email != "" {
				updates["email"] = command.User.Email
			}
			if command.User.Phone != "" {
				updates["phone"] = command.User.Phone
			}
			if command.User.Username != "" {
				updates["username"] = command.User.Username
			}
			if err := tx.Model(&userRecord{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
				return conflictError(err)
			}
			user.FirstName, user.LastName, user.PasswordHash, user.Status, user.UpdatedAt = command.User.FirstName, command.User.LastName, command.User.PasswordHash, StatusActive, command.Now
			if command.User.Email != "" {
				user.Email = command.User.Email
			}
			if command.User.Phone != "" {
				user.Phone = command.User.Phone
			}
		}

		var organization Organization
		if key.OrganizationID == "" {
			organization = command.Organization
			organization.OwnerUserID = user.ID
			organization.MaxEstablishments = key.MaxEstablishments
			if err := tx.Create(newOrganizationRecord(organization)).Error; err != nil {
				return conflictError(err)
			}
			key.OrganizationID = organization.ID
		} else {
			var organizationRecord organizationRecord
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", key.OrganizationID).First(&organizationRecord).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrOrganizationNotFound
				}
				return err
			}
			organization = organizationRecord.toModel()
		}
		if organization.Status == StatusSuspended {
			return ErrOrganizationSuspended
		}

		role := key.AssignedRole
		if role == "" {
			role = RoleOwner
		}
		permissions := append([]string(nil), key.Permissions...)
		if len(permissions) == 0 {
			permissions = PermissionsForRole(role)
		}
		membership := OrganizationMembership{
			ID: command.OrganizationMembershipID, UserID: user.ID, OrganizationID: organization.ID,
			Role: role, Permissions: permissions, Status: StatusActive, CreatedAt: command.Now, UpdatedAt: command.Now,
		}
		var existing organizationMembershipRecord
		err = tx.Where("user_id = ? AND organization_id = ?", user.ID, organization.ID).First(&existing).Error
		switch {
		case err == nil:
			membership = existing.toModel()
			if membership.Role != RoleOwner {
				membership.Role, membership.Permissions, membership.Status, membership.UpdatedAt = role, permissions, StatusActive, command.Now
				if err := tx.Model(&existing).Updates(map[string]any{"role": role, "permissions": stringArray(permissions), "status": StatusActive, "updated_at": command.Now}).Error; err != nil {
					return err
				}
			}
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := tx.Create(newOrganizationMembershipRecord(membership)).Error; err != nil {
				return err
			}
		default:
			return err
		}
		if key.PlanID != "" {
			_, plan, err := activatePaidSubscription(tx, organization, key, command.SubscriptionID, command.Now)
			if err != nil {
				return err
			}
			limit := plan.MaxEstablishments
			organization.MaxEstablishments = &limit
		}

		if err := consumeActivationKey(tx, &keyRecord, organization.ID, command.Now); err != nil {
			return err
		}
		result = Registration{User: user, Organization: organization, OrganizationMembership: membership}
		return nil
	})
	return result, err
}

func (r *GORMRepository) GetLogin(ctx context.Context, identifier string) (Registration, error) {
	var userRecord userRecord
	identifier = strings.TrimSpace(identifier)
	err := r.db.WithContext(ctx).
		Where("lower(email) = lower(?) OR lower(phone) = lower(?) OR lower(username) = lower(?)", identifier, identifier, identifier).
		First(&userRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Registration{}, ErrUserNotFound
	}
	if err != nil {
		return Registration{}, err
	}
	var membershipRecord organizationMembershipRecord
	err = r.db.WithContext(ctx).Where("user_id = ? AND status = ?", userRecord.ID, StatusActive).Order("created_at ASC").First(&membershipRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Registration{}, ErrOrganizationNotFound
	}
	if err != nil {
		return Registration{}, err
	}
	var organizationRecord organizationRecord
	if err := r.db.WithContext(ctx).Where("id = ?", membershipRecord.OrganizationID).First(&organizationRecord).Error; err != nil {
		return Registration{}, err
	}
	return Registration{User: userRecord.toModel(), Organization: organizationRecord.toModel(), OrganizationMembership: membershipRecord.toModel()}, nil
}

func (r *GORMRepository) GetCurrentOrganization(ctx context.Context, userID, organizationID string) (Organization, OrganizationMembership, error) {
	var membershipRecord organizationMembershipRecord
	err := r.db.WithContext(ctx).Where("user_id = ? AND organization_id = ? AND status = ?", userID, organizationID, StatusActive).First(&membershipRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Organization{}, OrganizationMembership{}, ErrForbidden
	}
	if err != nil {
		return Organization{}, OrganizationMembership{}, err
	}
	var organizationRecord organizationRecord
	err = r.db.WithContext(ctx).Where("id = ?", organizationID).First(&organizationRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Organization{}, OrganizationMembership{}, ErrOrganizationNotFound
	}
	if err != nil {
		return Organization{}, OrganizationMembership{}, err
	}
	return organizationRecord.toModel(), membershipRecord.toModel(), nil
}

func (r *GORMRepository) ListEstablishments(ctx context.Context, userID, organizationID string) ([]Establishment, error) {
	var memberships []establishmentMembershipRecord
	err := r.db.WithContext(ctx).Table("establishment_memberships AS membership").
		Select("membership.*").
		Joins("JOIN restaurants AS establishment ON establishment.id = membership.establishment_id").
		Where("membership.user_id = ? AND membership.status = ? AND establishment.organization_id = ?", userID, StatusActive, organizationID).
		Order("membership.created_at ASC").Scan(&memberships).Error
	if err != nil {
		return nil, err
	}
	items := make([]Establishment, 0, len(memberships))
	for _, membership := range memberships {
		var record establishmentRecord
		if err := r.db.WithContext(ctx).Where("id = ?", membership.EstablishmentID).First(&record).Error; err != nil {
			return nil, err
		}
		establishment := record.toModel()
		establishment.Role = membership.Role
		establishment.Permissions = []string(membership.Permissions)
		items = append(items, establishment)
	}
	return items, nil
}

func (r *GORMRepository) CreateEstablishment(ctx context.Context, command CreateEstablishmentCommand) (Establishment, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var organizationRecord organizationRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", command.Organization.ID).First(&organizationRecord).Error; err != nil {
			return ErrOrganizationNotFound
		}
		organization := organizationRecord.toModel()
		if organization.Status == StatusSuspended {
			return ErrOrganizationSuspended
		}
		var creator organizationMembershipRecord
		if err := tx.Where("user_id = ? AND organization_id = ? AND status = ?", command.Membership.UserID, organization.ID, StatusActive).First(&creator).Error; err != nil {
			return ErrForbidden
		}
		if !HasPermission([]string(creator.Permissions), PermissionEstablishmentCreate) {
			return ErrForbidden
		}
		limit, err := subscriptionLimit(tx, organization, command.Establishment.CreatedAt)
		if err != nil {
			return err
		}
		if limit != nil {
			var count int64
			if err := tx.Model(&establishmentRecord{}).Where("organization_id = ? AND status <> ?", organization.ID, "inactive").Count(&count).Error; err != nil {
				return err
			}
			if count >= int64(*limit) {
				return ErrEstablishmentLimitReached
			}
		}

		var userRecord userRecord
		if err := tx.Where("id = ?", command.Membership.UserID).First(&userRecord).Error; err != nil {
			return ErrUserNotFound
		}
		establishment := command.Establishment
		legacyRole, legacyGrade := legacyRoleAndGrade(establishment.ID, command.Membership.Role)
		legacy := restaurants.Restaurant{
			ID: establishment.ID, OrganizationID: organization.ID, OwnerID: organization.OwnerUserID,
			Name: establishment.Name, Slug: establishment.Slug, Type: strings.ToLower(establishment.Type),
			Address: restaurants.Address{Line1: establishment.Address, Commune: establishment.Commune, District: establishment.District, City: establishment.City, Country: establishment.Country},
			Contact: restaurants.Contact{Email: establishment.Email, Phone: establishment.Phone}, LogoURL: establishment.LogoURL,
			PrimaryCurrency: establishment.PrimaryCurrency, AcceptedCurrencies: establishment.AcceptedCurrencies, ExchangeRate: establishment.ExchangeRate,
			Timezone: establishment.Timezone, PaymentMethods: establishment.PaymentMethods, OperationalFeatures: establishment.OperationalFeatures,
			Status: strings.ToLower(establishment.Status), CreatedAt: establishment.CreatedAt, UpdatedAt: establishment.UpdatedAt,
		}
		legacyStaff := restaurants.StaffMember{
			ID: "staff_" + command.Membership.ID, RestaurantID: establishment.ID, UserID: userRecord.ID,
			RoleID: legacyRole, GradeID: legacyGrade, FirstName: userRecord.FirstName, LastName: userRecord.LastName,
			Email: userRecord.Email, Username: userRecord.Username, Phone: userRecord.Phone, PasswordHash: userRecord.PasswordHash,
			Status: restaurants.StaffStatusActive, CreatedAt: establishment.CreatedAt, UpdatedAt: establishment.UpdatedAt,
		}
		if err := tx.Save(&userRecord).Error; err != nil {
			return err
		}
		if _, err := restaurants.NewGORMRepository(tx).Create(ctx, legacy, legacyStaff); err != nil {
			return conflictError(err)
		}
		if err := tx.Create(newEstablishmentMembershipRecord(command.Membership)).Error; err != nil {
			return conflictError(err)
		}
		return nil
	})
	return command.Establishment, err
}

func (r *GORMRepository) UpdateEstablishment(ctx context.Context, organizationID, establishmentID string, input UpdateEstablishmentInput, now time.Time) (Establishment, error) {
	updates := establishmentUpdates(input)
	updates["updated_at"] = now
	result := r.db.WithContext(ctx).Model(&establishmentRecord{}).Where("id = ? AND organization_id = ?", establishmentID, organizationID).Updates(updates)
	if result.Error != nil {
		return Establishment{}, conflictError(result.Error)
	}
	if result.RowsAffected == 0 {
		return Establishment{}, ErrEstablishmentNotFound
	}
	return r.getEstablishment(ctx, organizationID, establishmentID)
}

func (r *GORMRepository) ArchiveEstablishment(ctx context.Context, organizationID, establishmentID string, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&establishmentRecord{}).Where("id = ? AND organization_id = ?", establishmentID, organizationID).
		Updates(map[string]any{"status": "inactive", "archived_at": now, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrEstablishmentNotFound
	}
	return nil
}

func (r *GORMRepository) GetEstablishmentAccess(ctx context.Context, userID, organizationID, establishmentID string) (EstablishmentAccess, error) {
	var establishmentRecord establishmentRecord
	err := r.db.WithContext(ctx).Where("id = ? AND organization_id = ?", establishmentID, organizationID).First(&establishmentRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return EstablishmentAccess{}, ErrEstablishmentNotFound
	}
	if err != nil {
		return EstablishmentAccess{}, err
	}
	var membershipRecord establishmentMembershipRecord
	err = r.db.WithContext(ctx).Where("user_id = ? AND establishment_id = ?", userID, establishmentID).First(&membershipRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return EstablishmentAccess{}, ErrForbidden
	}
	if err != nil {
		return EstablishmentAccess{}, err
	}
	membership := membershipRecord.toModel()
	legacyRole, _ := legacyRoleAndGrade(establishmentID, membership.Role)
	return EstablishmentAccess{Establishment: establishmentRecord.toModel(), Membership: membership, LegacyRoleID: legacyRole}, nil
}

func (r *GORMRepository) ListMembers(ctx context.Context, establishmentID string) ([]EstablishmentMembership, error) {
	var records []establishmentMembershipRecord
	err := r.db.WithContext(ctx).Where("establishment_id = ?", establishmentID).Order("created_at ASC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	items := make([]EstablishmentMembership, 0, len(records))
	for _, record := range records {
		membership := record.toModel()
		var user userRecord
		if err := r.db.WithContext(ctx).Where("id = ?", membership.UserID).First(&user).Error; err != nil {
			return nil, err
		}
		membership.User = user.toModel()
		items = append(items, membership)
	}
	return items, nil
}

func (r *GORMRepository) AddMember(ctx context.Context, command AddMemberCommand) (EstablishmentMembership, error) {
	var result EstablishmentMembership
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var establishment establishmentRecord
		if err := tx.Where("id = ? AND organization_id = ?", command.Membership.EstablishmentID, command.OrganizationID).First(&establishment).Error; err != nil {
			return ErrEstablishmentNotFound
		}
		user, err := findUser(tx, command.Membership.UserID, command.User.Email, command.User.Phone)
		if errors.Is(err, ErrUserNotFound) {
			user = command.User
			if err := tx.Create(newUserRecord(user)).Error; err != nil {
				return conflictError(err)
			}
		} else if err != nil {
			return err
		}
		command.Membership.UserID = user.ID
		if err := tx.Create(newEstablishmentMembershipRecord(command.Membership)).Error; err != nil {
			return conflictError(err)
		}
		organizationRole := RoleMember
		if command.Membership.Role == RoleManager {
			organizationRole = RoleManager
		}
		organizationMembership := OrganizationMembership{
			ID: command.OrganizationMembershipID, UserID: user.ID, OrganizationID: command.OrganizationID,
			Role: organizationRole, Permissions: command.Membership.Permissions, Status: StatusActive,
			CreatedAt: command.Membership.CreatedAt, UpdatedAt: command.Membership.UpdatedAt,
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "organization_id"}},
			DoUpdates: clause.Assignments(map[string]any{"status": StatusActive, "updated_at": command.Membership.UpdatedAt}),
		}).Create(newOrganizationMembershipRecord(organizationMembership)).Error; err != nil {
			return err
		}
		legacyRole, legacyGrade := legacyRoleAndGrade(command.Membership.EstablishmentID, command.Membership.Role)
		legacy := restaurants.StaffMember{
			ID: "staff_" + command.Membership.ID, RestaurantID: command.Membership.EstablishmentID, UserID: user.ID,
			RoleID: legacyRole, GradeID: legacyGrade, FirstName: user.FirstName, LastName: user.LastName,
			Email: user.Email, Phone: user.Phone, Username: user.Username, Status: restaurants.StaffStatusInvited,
			CreatedAt: command.Membership.CreatedAt, UpdatedAt: command.Membership.UpdatedAt,
		}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "restaurant_id"}, {Name: "user_id"}}, DoNothing: true}).Table("restaurant_staff").Create(map[string]any{
			"id": legacy.ID, "restaurant_id": legacy.RestaurantID, "user_id": legacy.UserID, "role_id": legacy.RoleID,
			"grade_id": legacy.GradeID, "first_name": legacy.FirstName, "last_name": legacy.LastName, "email": legacy.Email,
			"phone": legacy.Phone, "username": legacy.Username, "status": legacy.Status, "created_at": legacy.CreatedAt, "updated_at": legacy.UpdatedAt,
		}).Error; err != nil {
			return err
		}
		result = command.Membership
		result.User = user
		return nil
	})
	return result, err
}

func (r *GORMRepository) UpdateMember(ctx context.Context, establishmentID, membershipID string, input UpdateMemberInput, now time.Time) (EstablishmentMembership, error) {
	var membership EstablishmentMembership
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var record establishmentMembershipRecord
		if err := tx.Where("id = ? AND establishment_id = ?", membershipID, establishmentID).First(&record).Error; err != nil {
			return ErrMembershipNotFound
		}
		if record.Role == RoleOwner {
			return ErrForbidden
		}
		updates := map[string]any{"updated_at": now}
		if input.Role != nil {
			updates["role"] = *input.Role
		}
		if input.Permissions != nil {
			updates["permissions"] = stringArray(*input.Permissions)
		}
		if input.Status != nil {
			updates["status"] = *input.Status
		}
		if err := tx.Model(&record).Updates(updates).Error; err != nil {
			return err
		}
		if input.Permissions != nil || input.Role != nil {
			var establishment establishmentRecord
			if err := tx.Where("id = ?", establishmentID).First(&establishment).Error; err != nil {
				return err
			}
			organizationUpdates := map[string]any{"updated_at": now}
			if input.Permissions != nil {
				organizationUpdates["permissions"] = stringArray(*input.Permissions)
			}
			if input.Role != nil {
				organizationRole := RoleMember
				if *input.Role == RoleManager {
					organizationRole = RoleManager
				}
				organizationUpdates["role"] = organizationRole
			}
			if err := tx.Model(&organizationMembershipRecord{}).Where("user_id = ? AND organization_id = ?", record.UserID, establishment.OrganizationID).
				Updates(organizationUpdates).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("id = ?", membershipID).First(&record).Error; err != nil {
			return err
		}
		membership = record.toModel()
		return nil
	})
	return membership, err
}

func (r *GORMRepository) RemoveMember(ctx context.Context, establishmentID, membershipID string, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&establishmentMembershipRecord{}).
		Where("id = ? AND establishment_id = ? AND role <> ?", membershipID, establishmentID, RoleOwner).
		Updates(map[string]any{"status": StatusSuspended, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrMembershipNotFound
	}
	return nil
}

func (r *GORMRepository) getEstablishment(ctx context.Context, organizationID, establishmentID string) (Establishment, error) {
	var record establishmentRecord
	err := r.db.WithContext(ctx).Where("id = ? AND organization_id = ?", establishmentID, organizationID).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Establishment{}, ErrEstablishmentNotFound
	}
	return record.toModel(), err
}

func findUser(db *gorm.DB, userID, email, phone string) (User, error) {
	var record userRecord
	query := db.Model(&userRecord{})
	var conditions []string
	var args []any
	if strings.TrimSpace(userID) != "" {
		conditions = append(conditions, "id = ?")
		args = append(args, strings.TrimSpace(userID))
	}
	if strings.TrimSpace(email) != "" {
		conditions = append(conditions, "lower(email) = lower(?)")
		args = append(args, strings.TrimSpace(email))
	}
	if strings.TrimSpace(phone) != "" {
		conditions = append(conditions, "lower(phone) = lower(?)")
		args = append(args, strings.TrimSpace(phone))
	}
	if len(conditions) == 0 {
		return User{}, ErrUserNotFound
	}
	err := query.Where(strings.Join(conditions, " OR "), args...).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrUserNotFound
	}
	return record.toModel(), err
}

func establishmentUpdates(input UpdateEstablishmentInput) map[string]any {
	updates := make(map[string]any)
	put := func(key string, value *string) {
		if value != nil {
			updates[key] = strings.TrimSpace(*value)
		}
	}
	put("name", input.Name)
	put("slug", input.Slug)
	put("contact_phone", input.Phone)
	put("contact_email", input.Email)
	put("address_line1", input.Address)
	put("address_commune", input.Commune)
	put("address_district", input.District)
	put("address_city", input.City)
	put("address_country", input.Country)
	put("logo_url", input.LogoURL)
	put("primary_currency", input.PrimaryCurrency)
	put("timezone", input.Timezone)
	if input.Type != nil {
		updates["type"] = strings.ToLower(*input.Type)
	}
	if input.AcceptedCurrencies != nil {
		updates["accepted_currencies"] = stringArray(*input.AcceptedCurrencies)
	}
	if input.ExchangeRate != nil {
		updates["exchange_rate"] = *input.ExchangeRate
	}
	if input.PaymentMethods != nil {
		updates["payment_methods"] = stringArray(*input.PaymentMethods)
	}
	if input.OperationalFeatures != nil {
		updates["operational_features"] = stringArray(*input.OperationalFeatures)
	}
	if input.Status != nil {
		updates["status"] = strings.ToLower(*input.Status)
	}
	return updates
}

func legacyRoleAndGrade(establishmentID, role string) (string, string) {
	suffix := "waiter"
	switch role {
	case RoleOwner:
		return establishmentID + "_role_admin", establishmentID + "_grade_owner"
	case RoleManager:
		suffix = "manager"
	case RoleCashier, RoleAccountant:
		suffix = "cashier"
	case RoleBartender:
		suffix = "bartender"
	case RoleKitchen:
		suffix = "kitchen"
	case RoleStorekeeper:
		suffix = "stockkeeper"
	}
	return establishmentID + "_role_" + suffix, establishmentID + "_grade_" + suffix
}

func conflictError(err error) error {
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique")) {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return err
}

type userRecord struct {
	ID           string `gorm:"primaryKey"`
	FirstName    string
	LastName     string
	Email        string
	Phone        string
	Username     string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (userRecord) TableName() string { return "users" }
func newUserRecord(item User) *userRecord {
	return &userRecord{ID: item.ID, FirstName: item.FirstName, LastName: item.LastName, Email: item.Email, Phone: item.Phone, Username: item.Username, PasswordHash: item.PasswordHash, Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r userRecord) toModel() User {
	return User{ID: r.ID, FirstName: r.FirstName, LastName: r.LastName, Email: r.Email, Phone: r.Phone, Username: r.Username, PasswordHash: r.PasswordHash, Status: r.Status, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type organizationRecord struct {
	ID                string `gorm:"primaryKey"`
	Name              string
	Slug              string
	OwnerUserID       string
	Status            string
	MaxEstablishments *int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (organizationRecord) TableName() string { return "organizations" }
func newOrganizationRecord(item Organization) *organizationRecord {
	return &organizationRecord{ID: item.ID, Name: item.Name, Slug: item.Slug, OwnerUserID: item.OwnerUserID, Status: item.Status, MaxEstablishments: item.MaxEstablishments, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r organizationRecord) toModel() Organization {
	return Organization{ID: r.ID, Name: r.Name, Slug: r.Slug, OwnerUserID: r.OwnerUserID, Status: r.Status, MaxEstablishments: r.MaxEstablishments, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type organizationMembershipRecord struct {
	ID             string `gorm:"primaryKey"`
	UserID         string
	OrganizationID string
	Role           string
	Permissions    stringArray `gorm:"type:text[]"`
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (organizationMembershipRecord) TableName() string { return "organization_memberships" }
func newOrganizationMembershipRecord(item OrganizationMembership) *organizationMembershipRecord {
	return &organizationMembershipRecord{ID: item.ID, UserID: item.UserID, OrganizationID: item.OrganizationID, Role: item.Role, Permissions: stringArray(item.Permissions), Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r organizationMembershipRecord) toModel() OrganizationMembership {
	return OrganizationMembership{ID: r.ID, UserID: r.UserID, OrganizationID: r.OrganizationID, Role: r.Role, Permissions: []string(r.Permissions), Status: r.Status, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type establishmentRecord struct {
	ID                  string `gorm:"primaryKey"`
	OrganizationID      string
	Name                string
	Type                string
	Slug                string
	ContactPhone        string
	ContactEmail        string
	AddressLine1        string
	AddressCommune      string
	AddressDistrict     string
	AddressCity         string
	AddressCountry      string
	LogoURL             string
	PrimaryCurrency     string
	AcceptedCurrencies  stringArray `gorm:"type:text[]"`
	ExchangeRate        *float64
	Timezone            string
	PaymentMethods      stringArray `gorm:"type:text[]"`
	OperationalFeatures stringArray `gorm:"type:text[]"`
	Status              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (establishmentRecord) TableName() string { return "restaurants" }
func (r establishmentRecord) toModel() Establishment {
	return Establishment{ID: r.ID, OrganizationID: r.OrganizationID, Name: r.Name, Type: strings.ToUpper(r.Type), Slug: r.Slug, Phone: r.ContactPhone, Email: r.ContactEmail, Address: r.AddressLine1, Commune: r.AddressCommune, District: r.AddressDistrict, City: r.AddressCity, Country: r.AddressCountry, LogoURL: r.LogoURL, PrimaryCurrency: r.PrimaryCurrency, AcceptedCurrencies: []string(r.AcceptedCurrencies), ExchangeRate: r.ExchangeRate, Timezone: r.Timezone, PaymentMethods: []string(r.PaymentMethods), OperationalFeatures: []string(r.OperationalFeatures), Status: strings.ToUpper(r.Status), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type establishmentMembershipRecord struct {
	ID              string `gorm:"primaryKey"`
	UserID          string
	EstablishmentID string
	Role            string
	Permissions     stringArray `gorm:"type:text[]"`
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (establishmentMembershipRecord) TableName() string { return "establishment_memberships" }
func newEstablishmentMembershipRecord(item EstablishmentMembership) *establishmentMembershipRecord {
	return &establishmentMembershipRecord{ID: item.ID, UserID: item.UserID, EstablishmentID: item.EstablishmentID, Role: item.Role, Permissions: stringArray(item.Permissions), Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r establishmentMembershipRecord) toModel() EstablishmentMembership {
	return EstablishmentMembership{ID: r.ID, UserID: r.UserID, EstablishmentID: r.EstablishmentID, Role: r.Role, Permissions: []string(r.Permissions), Status: r.Status, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type activationKeyRecord struct {
	ID                string `gorm:"primaryKey"`
	KeyHash           string
	OrganizationID    *string
	AssignedEmail     string
	AssignedPhone     string
	AssignedRole      string
	Permissions       stringArray `gorm:"type:text[]"`
	MaxUses           int
	UsedCount         int
	MaxEstablishments *int
	PlanID            *string
	CheckoutID        *string
	ExpiresAt         *time.Time
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (activationKeyRecord) TableName() string { return "activation_keys" }
func newActivationKeyRecord(item ActivationKey) *activationKeyRecord {
	var organizationID *string
	if item.OrganizationID != "" {
		organizationID = &item.OrganizationID
	}
	var planID, checkoutID *string
	if item.PlanID != "" {
		planID = &item.PlanID
	}
	if item.CheckoutID != "" {
		checkoutID = &item.CheckoutID
	}
	return &activationKeyRecord{ID: item.ID, KeyHash: item.KeyHash, OrganizationID: organizationID, AssignedEmail: item.AssignedEmail, AssignedPhone: item.AssignedPhone, AssignedRole: item.AssignedRole, Permissions: stringArray(item.Permissions), MaxUses: item.MaxUses, UsedCount: item.UsedCount, MaxEstablishments: item.MaxEstablishments, PlanID: planID, CheckoutID: checkoutID, ExpiresAt: item.ExpiresAt, Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r activationKeyRecord) toModel() ActivationKey {
	organizationID := ""
	if r.OrganizationID != nil {
		organizationID = *r.OrganizationID
	}
	planID, checkoutID := "", ""
	if r.PlanID != nil {
		planID = *r.PlanID
	}
	if r.CheckoutID != nil {
		checkoutID = *r.CheckoutID
	}
	return ActivationKey{ID: r.ID, KeyHash: r.KeyHash, OrganizationID: organizationID, AssignedEmail: r.AssignedEmail, AssignedPhone: r.AssignedPhone, AssignedRole: r.AssignedRole, Permissions: []string(r.Permissions), MaxUses: r.MaxUses, UsedCount: r.UsedCount, MaxEstablishments: r.MaxEstablishments, PlanID: planID, CheckoutID: checkoutID, ExpiresAt: r.ExpiresAt, Status: r.Status, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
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
	if src == nil {
		*a = stringArray{}
		return nil
	}
	raw, ok := src.(string)
	if !ok {
		if bytes, bytesOK := src.([]byte); bytesOK {
			raw = string(bytes)
		} else {
			return fmt.Errorf("scan text array from %T", src)
		}
	}
	if raw == "{}" || raw == "" {
		*a = stringArray{}
		return nil
	}
	raw = strings.TrimPrefix(strings.TrimSuffix(raw, "}"), "{")
	values := make([]string, 0)
	var current strings.Builder
	quoted, escaped := false, false
	for _, char := range raw {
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
	values = append(values, current.String())
	*a = stringArray(values)
	return nil
}
