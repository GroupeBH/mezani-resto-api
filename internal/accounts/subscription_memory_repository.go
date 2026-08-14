package accounts

import (
	"context"
	"strings"
	"time"
)

func (r *MemoryRepository) ListSubscriptionPlans(_ context.Context) ([]SubscriptionPlan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]SubscriptionPlan, 0)
	for _, plan := range r.subscriptionPlans {
		if plan.Status == StatusActive && plan.PriceAmountMinor > 0 {
			items = append(items, cloneSubscriptionPlan(plan))
		}
	}
	return items, nil
}

func (r *MemoryRepository) GetSubscriptionPlan(_ context.Context, planID string) (SubscriptionPlan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plan, ok := r.subscriptionPlans[planID]
	if !ok {
		return SubscriptionPlan{}, ErrSubscriptionPlanNotFound
	}
	return cloneSubscriptionPlan(plan), nil
}

func (r *MemoryRepository) CreateSubscriptionPlan(_ context.Context, plan SubscriptionPlan) (SubscriptionPlan, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, current := range r.subscriptionPlans {
		if strings.EqualFold(current.Code, plan.Code) {
			return SubscriptionPlan{}, ErrConflict
		}
	}
	r.subscriptionPlans[plan.ID] = cloneSubscriptionPlan(plan)
	return cloneSubscriptionPlan(plan), nil
}

func (r *MemoryRepository) UpdateSubscriptionPlan(_ context.Context, planID string, input UpdateSubscriptionPlanInput, now time.Time) (SubscriptionPlan, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, ok := r.subscriptionPlans[planID]
	if !ok {
		return SubscriptionPlan{}, ErrSubscriptionPlanNotFound
	}
	if input.Name != nil {
		plan.Name = *input.Name
	}
	if input.Description != nil {
		plan.Description = *input.Description
	}
	if input.PriceAmountMinor != nil {
		plan.PriceAmountMinor = *input.PriceAmountMinor
	}
	if input.Currency != nil {
		plan.Currency = *input.Currency
	}
	if input.BillingPeriodMonths != nil {
		plan.BillingPeriodMonths = *input.BillingPeriodMonths
	}
	if input.SetMaxEstablishments || input.MaxEstablishments != nil {
		plan.MaxEstablishments = cloneInt(input.MaxEstablishments)
	}
	if input.Status != nil {
		plan.Status = *input.Status
	}
	if input.SortOrder != nil {
		plan.SortOrder = *input.SortOrder
	}
	plan.UpdatedAt = now
	r.subscriptionPlans[planID] = cloneSubscriptionPlan(plan)
	return cloneSubscriptionPlan(plan), nil
}

func (r *MemoryRepository) CreateSubscriptionCheckout(_ context.Context, checkout SubscriptionCheckout) (SubscriptionCheckout, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.subscriptionPlans[checkout.PlanID]; !exists {
		return SubscriptionCheckout{}, ErrSubscriptionPlanNotFound
	}
	r.subscriptionCheckouts[checkout.ID] = cloneSubscriptionCheckout(checkout)
	return cloneSubscriptionCheckout(checkout), nil
}

func (r *MemoryRepository) ConfirmSubscriptionCheckout(_ context.Context, command ConfirmSubscriptionCheckoutCommand) (SubscriptionCheckout, SubscriptionPlan, ActivationKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	checkout, ok := r.subscriptionCheckouts[command.CheckoutID]
	if !ok {
		return SubscriptionCheckout{}, SubscriptionPlan{}, ActivationKey{}, ErrSubscriptionCheckoutNotFound
	}
	if checkout.Status != StatusPending || checkout.ActivationKeyID != "" {
		return SubscriptionCheckout{}, SubscriptionPlan{}, ActivationKey{}, ErrConflict
	}
	for _, current := range r.subscriptionCheckouts {
		if command.ProviderReference != "" && current.ProviderReference == command.ProviderReference {
			return SubscriptionCheckout{}, SubscriptionPlan{}, ActivationKey{}, ErrConflict
		}
	}
	plan, ok := r.subscriptionPlans[checkout.PlanID]
	if !ok {
		return SubscriptionCheckout{}, SubscriptionPlan{}, ActivationKey{}, ErrSubscriptionPlanNotFound
	}
	if plan.Status != StatusActive || checkout.AmountMinor <= 0 {
		return SubscriptionCheckout{}, SubscriptionPlan{}, ActivationKey{}, ErrSubscriptionPlanInactive
	}
	key := command.ActivationKey
	key.AssignedEmail, key.AssignedPhone = checkout.AssignedEmail, checkout.AssignedPhone
	key.PlanID, key.CheckoutID = plan.ID, checkout.ID
	key.MaxEstablishments = cloneInt(plan.MaxEstablishments)
	r.activationKeys[key.KeyHash] = cloneActivationKey(key)
	checkout.Status, checkout.ProviderReference, checkout.ActivationKeyID = StatusPaid, command.ProviderReference, key.ID
	checkout.PaidAt, checkout.UpdatedAt, checkout.Plan = &command.Now, command.Now, plan
	r.subscriptionCheckouts[checkout.ID] = cloneSubscriptionCheckout(checkout)
	return cloneSubscriptionCheckout(checkout), plan, cloneActivationKey(key), nil
}

func (r *MemoryRepository) GetSubscriptionEntitlement(_ context.Context, organizationID string, now time.Time) (SubscriptionEntitlement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	organization, ok := r.organizations[organizationID]
	if !ok {
		return SubscriptionEntitlement{}, ErrOrganizationNotFound
	}
	return r.subscriptionEntitlement(organization, now), nil
}

func (r *MemoryRepository) ActivateSubscription(_ context.Context, command ActivateSubscriptionCommand) (SubscriptionEntitlement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	organization, ok := r.organizations[command.OrganizationID]
	if !ok {
		return SubscriptionEntitlement{}, ErrOrganizationNotFound
	}
	if organization.Status == StatusSuspended {
		return SubscriptionEntitlement{}, ErrOrganizationSuspended
	}
	membership, ok := r.findOrganizationMembership(command.UserID, command.OrganizationID)
	if !ok || membership.Status != StatusActive || (membership.Role != RoleOwner && membership.Role != RoleManager) || !HasPermission(membership.Permissions, PermissionEstablishmentCreate) {
		return SubscriptionEntitlement{}, ErrForbidden
	}
	key, ok := r.activationKeys[command.KeyHash]
	if !ok {
		return SubscriptionEntitlement{}, ErrActivationKeyInvalid
	}
	if err := validateActivationKey(key, command.Email, command.Phone, command.Now); err != nil {
		return SubscriptionEntitlement{}, err
	}
	if key.OrganizationID != "" && key.OrganizationID != command.OrganizationID {
		return SubscriptionEntitlement{}, ErrActivationIdentityMismatch
	}
	subscription, plan, err := r.activatePaidSubscription(organization, key, command.SubscriptionID, command.Now)
	if err != nil {
		return SubscriptionEntitlement{}, err
	}
	r.subscriptions[subscription.ID] = cloneOrganizationSubscription(subscription)
	organization.MaxEstablishments = cloneInt(plan.MaxEstablishments)
	organization.UpdatedAt = command.Now
	r.organizations[organization.ID] = cloneOrganization(organization)
	key.OrganizationID = organization.ID
	key.UsedCount++
	if key.UsedCount >= key.MaxUses {
		key.Status = StatusUsed
	}
	key.UpdatedAt = command.Now
	r.activationKeys[command.KeyHash] = cloneActivationKey(key)
	expiresAt := subscription.CurrentPeriodEnd
	return SubscriptionEntitlement{Subscription: &subscription, Plan: &plan, Status: StatusActive, MaxEstablishments: cloneInt(plan.MaxEstablishments), ExpiresAt: &expiresAt}, nil
}

func (r *MemoryRepository) activatePaidSubscription(organization Organization, key ActivationKey, subscriptionID string, now time.Time) (OrganizationSubscription, SubscriptionPlan, error) {
	if key.PlanID == "" || key.CheckoutID == "" {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPaymentRequired
	}
	checkout, ok := r.subscriptionCheckouts[key.CheckoutID]
	if !ok || checkout.Status != StatusPaid || checkout.PlanID != key.PlanID || checkout.ActivationKeyID != key.ID {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPaymentRequired
	}
	plan, ok := r.subscriptionPlans[key.PlanID]
	if !ok {
		return OrganizationSubscription{}, SubscriptionPlan{}, ErrSubscriptionPlanNotFound
	}
	periodBase := now
	for id, current := range r.subscriptions {
		if current.OrganizationID != organization.ID || current.Status != StatusActive {
			continue
		}
		if current.PlanID == plan.ID && current.CurrentPeriodEnd.After(now) {
			periodBase = current.CurrentPeriodEnd
		}
		current.Status, current.UpdatedAt = StatusSuperseded, now
		r.subscriptions[id] = current
	}
	subscription := OrganizationSubscription{
		ID: subscriptionID, OrganizationID: organization.ID, PlanID: plan.ID, CheckoutID: key.CheckoutID,
		Status: StatusActive, StartsAt: now, CurrentPeriodEnd: periodBase.AddDate(0, plan.BillingPeriodMonths, 0),
		CreatedAt: now, UpdatedAt: now, Plan: plan,
	}
	return subscription, plan, nil
}

func (r *MemoryRepository) subscriptionEntitlement(organization Organization, now time.Time) SubscriptionEntitlement {
	var latest *OrganizationSubscription
	for _, candidate := range r.subscriptions {
		if candidate.OrganizationID != organization.ID || (latest != nil && !candidate.StartsAt.After(latest.StartsAt)) {
			continue
		}
		copy := cloneOrganizationSubscription(candidate)
		latest = &copy
	}
	if latest == nil {
		return SubscriptionEntitlement{Status: "LEGACY", MaxEstablishments: cloneInt(organization.MaxEstablishments)}
	}
	plan := r.subscriptionPlans[latest.PlanID]
	latest.Plan = plan
	status := latest.Status
	if status == StatusActive && !now.Before(latest.CurrentPeriodEnd) {
		status = StatusExpiredSubscription
	}
	expiresAt := latest.CurrentPeriodEnd
	return SubscriptionEntitlement{Subscription: latest, Plan: &plan, Status: status, MaxEstablishments: cloneInt(plan.MaxEstablishments), ExpiresAt: &expiresAt}
}

func (r *MemoryRepository) subscriptionLimit(organization Organization, now time.Time) (*int, error) {
	entitlement := r.subscriptionEntitlement(organization, now)
	if !entitlement.IsActive(now) {
		return nil, ErrSubscriptionInactive
	}
	return cloneInt(entitlement.MaxEstablishments), nil
}

func cloneSubscriptionCheckout(item SubscriptionCheckout) SubscriptionCheckout {
	if item.PaidAt != nil {
		paidAt := *item.PaidAt
		item.PaidAt = &paidAt
	}
	return item
}

func cloneOrganizationSubscription(item OrganizationSubscription) OrganizationSubscription {
	return item
}
