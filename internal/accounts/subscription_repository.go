package accounts

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *GORMRepository) ListSubscriptionPlans(ctx context.Context) ([]SubscriptionPlan, error) {
	var records []subscriptionPlanRecord
	if err := r.db.WithContext(ctx).Where("status = ? AND price_amount_minor > 0", StatusActive).Order("sort_order ASC, created_at ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	items := make([]SubscriptionPlan, 0, len(records))
	for _, record := range records {
		items = append(items, record.toModel())
	}
	return items, nil
}

func (r *GORMRepository) GetSubscriptionPlan(ctx context.Context, planID string) (SubscriptionPlan, error) {
	var record subscriptionPlanRecord
	if err := r.db.WithContext(ctx).Where("id = ?", planID).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return SubscriptionPlan{}, ErrSubscriptionPlanNotFound
		}
		return SubscriptionPlan{}, err
	}
	return record.toModel(), nil
}

func (r *GORMRepository) CreateSubscriptionPlan(ctx context.Context, plan SubscriptionPlan) (SubscriptionPlan, error) {
	if err := r.db.WithContext(ctx).Create(newSubscriptionPlanRecord(plan)).Error; err != nil {
		return SubscriptionPlan{}, conflictError(err)
	}
	return plan, nil
}

func (r *GORMRepository) UpdateSubscriptionPlan(ctx context.Context, planID string, input UpdateSubscriptionPlanInput, now time.Time) (SubscriptionPlan, error) {
	updates := map[string]any{"updated_at": now}
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.PriceAmountMinor != nil {
		updates["price_amount_minor"] = *input.PriceAmountMinor
	}
	if input.Currency != nil {
		updates["currency"] = *input.Currency
	}
	if input.BillingPeriodMonths != nil {
		updates["billing_period_months"] = *input.BillingPeriodMonths
	}
	if input.SetMaxEstablishments || input.MaxEstablishments != nil {
		updates["max_establishments"] = input.MaxEstablishments
	}
	if input.Status != nil {
		updates["status"] = *input.Status
	}
	if input.SortOrder != nil {
		updates["sort_order"] = *input.SortOrder
	}
	result := r.db.WithContext(ctx).Model(&subscriptionPlanRecord{}).Where("id = ?", planID).Updates(updates)
	if result.Error != nil {
		return SubscriptionPlan{}, conflictError(result.Error)
	}
	if result.RowsAffected == 0 {
		return SubscriptionPlan{}, ErrSubscriptionPlanNotFound
	}
	return r.GetSubscriptionPlan(ctx, planID)
}

func (r *GORMRepository) CreateSubscriptionCheckout(ctx context.Context, checkout SubscriptionCheckout) (SubscriptionCheckout, error) {
	if err := r.db.WithContext(ctx).Create(newSubscriptionCheckoutRecord(checkout)).Error; err != nil {
		return SubscriptionCheckout{}, conflictError(err)
	}
	return checkout, nil
}

func (r *GORMRepository) ConfirmSubscriptionCheckout(ctx context.Context, command ConfirmSubscriptionCheckoutCommand) (SubscriptionCheckout, SubscriptionPlan, ActivationKey, error) {
	var checkout SubscriptionCheckout
	var plan SubscriptionPlan
	var key ActivationKey
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var checkoutRecord subscriptionCheckoutRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", command.CheckoutID).First(&checkoutRecord).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrSubscriptionCheckoutNotFound
			}
			return err
		}
		if checkoutRecord.Status != StatusPending || checkoutRecord.ActivationKeyID != nil {
			return ErrConflict
		}
		var planRecord subscriptionPlanRecord
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", checkoutRecord.PlanID).First(&planRecord).Error; err != nil {
			return ErrSubscriptionPlanNotFound
		}
		plan = planRecord.toModel()
		if plan.Status != StatusActive || checkoutRecord.AmountMinor <= 0 {
			return ErrSubscriptionPlanInactive
		}
		key = command.ActivationKey
		key.AssignedEmail = checkoutRecord.AssignedEmail
		key.AssignedPhone = checkoutRecord.AssignedPhone
		key.PlanID = plan.ID
		key.CheckoutID = checkoutRecord.ID
		key.MaxEstablishments = cloneInt(plan.MaxEstablishments)
		if err := tx.Create(newActivationKeyRecord(key)).Error; err != nil {
			return conflictError(err)
		}
		if err := tx.Model(&checkoutRecord).Updates(map[string]any{
			"status": StatusPaid, "provider_reference": command.ProviderReference,
			"activation_key_id": key.ID, "paid_at": command.Now, "updated_at": command.Now,
		}).Error; err != nil {
			return conflictError(err)
		}
		checkoutRecord.Status = StatusPaid
		checkoutRecord.ProviderReference = command.ProviderReference
		checkoutRecord.ActivationKeyID = &key.ID
		checkoutRecord.PaidAt = &command.Now
		checkoutRecord.UpdatedAt = command.Now
		checkout = checkoutRecord.toModel()
		checkout.Plan = plan
		return nil
	})
	return checkout, plan, key, err
}

func (r *GORMRepository) GetSubscriptionEntitlement(ctx context.Context, organizationID string, now time.Time) (SubscriptionEntitlement, error) {
	var organization organizationRecord
	if err := r.db.WithContext(ctx).Where("id = ?", organizationID).First(&organization).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return SubscriptionEntitlement{}, ErrOrganizationNotFound
		}
		return SubscriptionEntitlement{}, err
	}
	return subscriptionEntitlement(r.db.WithContext(ctx), organization.toModel(), now)
}

func (r *GORMRepository) ActivateSubscription(ctx context.Context, command ActivateSubscriptionCommand) (SubscriptionEntitlement, error) {
	var entitlement SubscriptionEntitlement
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var organization organizationRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", command.OrganizationID).First(&organization).Error; err != nil {
			return ErrOrganizationNotFound
		}
		if organization.Status == StatusSuspended {
			return ErrOrganizationSuspended
		}
		var membership organizationMembershipRecord
		if err := tx.Where("user_id = ? AND organization_id = ? AND status = ?", command.UserID, command.OrganizationID, StatusActive).First(&membership).Error; err != nil {
			return ErrForbidden
		}
		if (membership.Role != RoleOwner && membership.Role != RoleManager) || !HasPermission([]string(membership.Permissions), PermissionEstablishmentCreate) {
			return ErrForbidden
		}
		var keyRecord activationKeyRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("key_hash = ?", command.KeyHash).First(&keyRecord).Error; err != nil {
			return ErrActivationKeyInvalid
		}
		key := keyRecord.toModel()
		if err := validateActivationKey(key, command.Email, command.Phone, command.Now); err != nil {
			return err
		}
		if key.OrganizationID != "" && key.OrganizationID != command.OrganizationID {
			return ErrActivationIdentityMismatch
		}
		subscription, plan, err := activatePaidSubscription(tx, organization.toModel(), key, command.SubscriptionID, command.Now)
		if err != nil {
			return err
		}
		if err := consumeActivationKey(tx, &keyRecord, command.OrganizationID, command.Now); err != nil {
			return err
		}
		expiresAt := subscription.CurrentPeriodEnd
		entitlement = SubscriptionEntitlement{Subscription: &subscription, Plan: &plan, Status: subscription.Status, MaxEstablishments: cloneInt(plan.MaxEstablishments), ExpiresAt: &expiresAt}
		return nil
	})
	return entitlement, err
}

func activatePaidSubscription(tx *gorm.DB, organization Organization, key ActivationKey, subscriptionID string, now time.Time) (OrganizationSubscription, SubscriptionPlan, error) {
	if key.PlanID == "" || key.CheckoutID == "" {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPaymentRequired
	}
	var checkout subscriptionCheckoutRecord
	if err := tx.Where("id = ? AND plan_id = ? AND status = ? AND activation_key_id = ?", key.CheckoutID, key.PlanID, StatusPaid, key.ID).First(&checkout).Error; err != nil {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPaymentRequired
	}
	var planRecord subscriptionPlanRecord
	if err := tx.Where("id = ?", key.PlanID).First(&planRecord).Error; err != nil {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPlanNotFound
	}
	plan := planRecord.toModel()
	periodBase := now
	var current organizationSubscriptionRecord
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("organization_id = ? AND status = ?", organization.ID, StatusActive).Order("starts_at DESC").First(&current).Error; err == nil {
		if current.PlanID == plan.ID && current.CurrentPeriodEnd.After(now) {
			periodBase = current.CurrentPeriodEnd
		}
		if err := tx.Model(&current).Updates(map[string]any{"status": StatusSuperseded, "updated_at": now}).Error; err != nil {
			return OrganizationSubscription{}, SubscriptionPlan{}, err
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return OrganizationSubscription{}, SubscriptionPlan{}, err
	}
	subscription := OrganizationSubscription{
		ID: subscriptionID, OrganizationID: organization.ID, PlanID: plan.ID, CheckoutID: key.CheckoutID,
		Status: StatusActive, StartsAt: now, CurrentPeriodEnd: periodBase.AddDate(0, plan.BillingPeriodMonths, 0),
		CreatedAt: now, UpdatedAt: now, Plan: plan,
	}
	if err := tx.Create(newOrganizationSubscriptionRecord(subscription)).Error; err != nil {
		return OrganizationSubscription{}, SubscriptionPlan{}, conflictError(err)
	}
	if err := tx.Model(&organizationRecord{}).Where("id = ?", organization.ID).Updates(map[string]any{
		"max_establishments": plan.MaxEstablishments, "updated_at": now,
	}).Error; err != nil {
		return OrganizationSubscription{}, SubscriptionPlan{}, err
	}
	return subscription, plan, nil
}

func consumeActivationKey(tx *gorm.DB, record *activationKeyRecord, organizationID string, now time.Time) error {
	usedCount := record.UsedCount + 1
	status := StatusActive
	if usedCount >= record.MaxUses {
		status = StatusUsed
	}
	return tx.Model(record).Updates(map[string]any{
		"organization_id": organizationID, "used_count": usedCount, "status": status, "updated_at": now,
	}).Error
}

func subscriptionEntitlement(db *gorm.DB, organization Organization, now time.Time) (SubscriptionEntitlement, error) {
	var record organizationSubscriptionRecord
	err := db.Where("organization_id = ?", organization.ID).Order("starts_at DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return SubscriptionEntitlement{Status: "LEGACY", MaxEstablishments: organization.MaxEstablishments}, nil
	}
	if err != nil {
		return SubscriptionEntitlement{}, err
	}
	var planRecord subscriptionPlanRecord
	if err := db.Where("id = ?", record.PlanID).First(&planRecord).Error; err != nil {
		return SubscriptionEntitlement{}, err
	}
	subscription := record.toModel()
	plan := planRecord.toModel()
	subscription.Plan = plan
	status := subscription.Status
	if status == StatusActive && !now.Before(subscription.CurrentPeriodEnd) {
		status = StatusExpiredSubscription
	}
	expiresAt := subscription.CurrentPeriodEnd
	return SubscriptionEntitlement{Subscription: &subscription, Plan: &plan, Status: status, MaxEstablishments: cloneInt(plan.MaxEstablishments), ExpiresAt: &expiresAt}, nil
}

func subscriptionLimit(tx *gorm.DB, organization Organization, now time.Time) (*int, error) {
	entitlement, err := subscriptionEntitlement(tx, organization, now)
	if err != nil {
		return nil, err
	}
	if !entitlement.IsActive(now) {
		return nil, ErrSubscriptionInactive
	}
	return entitlement.MaxEstablishments, nil
}

type subscriptionPlanRecord struct {
	ID                  string `gorm:"primaryKey"`
	Code                string
	Name                string
	Description         string
	PriceAmountMinor    int64
	Currency            string
	BillingPeriodMonths int
	MaxEstablishments   *int
	Status              string
	SortOrder           int
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (subscriptionPlanRecord) TableName() string { return "subscription_plans" }
func newSubscriptionPlanRecord(item SubscriptionPlan) *subscriptionPlanRecord {
	return &subscriptionPlanRecord{ID: item.ID, Code: item.Code, Name: item.Name, Description: item.Description, PriceAmountMinor: item.PriceAmountMinor, Currency: item.Currency, BillingPeriodMonths: item.BillingPeriodMonths, MaxEstablishments: item.MaxEstablishments, Status: item.Status, SortOrder: item.SortOrder, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r subscriptionPlanRecord) toModel() SubscriptionPlan {
	return SubscriptionPlan{ID: r.ID, Code: r.Code, Name: r.Name, Description: r.Description, PriceAmountMinor: r.PriceAmountMinor, Currency: r.Currency, BillingPeriodMonths: r.BillingPeriodMonths, MaxEstablishments: r.MaxEstablishments, Status: r.Status, SortOrder: r.SortOrder, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type subscriptionCheckoutRecord struct {
	ID                string `gorm:"primaryKey"`
	PlanID            string
	AssignedEmail     string
	AssignedPhone     string
	PaymentMethod     string
	AmountMinor       int64
	Currency          string
	Status            string
	ProviderReference string
	ActivationKeyID   *string
	PaidAt            *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (subscriptionCheckoutRecord) TableName() string { return "subscription_checkouts" }
func newSubscriptionCheckoutRecord(item SubscriptionCheckout) *subscriptionCheckoutRecord {
	return &subscriptionCheckoutRecord{ID: item.ID, PlanID: item.PlanID, AssignedEmail: item.AssignedEmail, AssignedPhone: item.AssignedPhone, PaymentMethod: item.PaymentMethod, AmountMinor: item.AmountMinor, Currency: item.Currency, Status: item.Status, ProviderReference: item.ProviderReference, PaidAt: item.PaidAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r subscriptionCheckoutRecord) toModel() SubscriptionCheckout {
	activationKeyID := ""
	if r.ActivationKeyID != nil {
		activationKeyID = *r.ActivationKeyID
	}
	return SubscriptionCheckout{ID: r.ID, PlanID: r.PlanID, AssignedEmail: r.AssignedEmail, AssignedPhone: r.AssignedPhone, PaymentMethod: r.PaymentMethod, AmountMinor: r.AmountMinor, Currency: r.Currency, Status: r.Status, ProviderReference: r.ProviderReference, ActivationKeyID: activationKeyID, PaidAt: r.PaidAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

type organizationSubscriptionRecord struct {
	ID               string `gorm:"primaryKey"`
	OrganizationID   string
	PlanID           string
	CheckoutID       string
	Status           string
	StartsAt         time.Time
	CurrentPeriodEnd time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (organizationSubscriptionRecord) TableName() string { return "organization_subscriptions" }
func newOrganizationSubscriptionRecord(item OrganizationSubscription) *organizationSubscriptionRecord {
	return &organizationSubscriptionRecord{ID: item.ID, OrganizationID: item.OrganizationID, PlanID: item.PlanID, CheckoutID: item.CheckoutID, Status: item.Status, StartsAt: item.StartsAt, CurrentPeriodEnd: item.CurrentPeriodEnd, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func (r organizationSubscriptionRecord) toModel() OrganizationSubscription {
	return OrganizationSubscription{ID: r.ID, OrganizationID: r.OrganizationID, PlanID: r.PlanID, CheckoutID: r.CheckoutID, Status: r.Status, StartsAt: r.StartsAt, CurrentPeriodEnd: r.CurrentPeriodEnd, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

func normalizeCheckoutIdentity(email, phone string) (string, string) {
	return strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(phone)
}
