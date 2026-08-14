package accounts

import (
	"context"
	"strings"
	"time"

	"mezani-resto-api/internal/shared/validation"
)

type CreateSubscriptionPlanInput struct {
	Code                string
	Name                string
	Description         string
	PriceAmountMinor    int64
	Currency            string
	BillingPeriodMonths int
	MaxEstablishments   *int
	Status              string
	SortOrder           int
}

type UpdateSubscriptionPlanInput struct {
	Name                 *string
	Description          *string
	PriceAmountMinor     *int64
	Currency             *string
	BillingPeriodMonths  *int
	MaxEstablishments    *int
	SetMaxEstablishments bool
	Status               *string
	SortOrder            *int
}

type CreateSubscriptionCheckoutInput struct {
	PlanID        string
	Email         string
	Phone         string
	PaymentMethod string
}

type ConfirmSubscriptionCheckoutInput struct {
	ProviderReference string
}

type ConfirmedSubscriptionCheckout struct {
	Checkout SubscriptionCheckout
	Plan     SubscriptionPlan
	Key      IssuedActivationKey
}

func (s *Service) ListSubscriptionPlans(ctx context.Context) ([]SubscriptionPlan, error) {
	return s.repository.ListSubscriptionPlans(ctx)
}

func (s *Service) CreateSubscriptionPlan(ctx context.Context, input CreateSubscriptionPlanInput) (SubscriptionPlan, error) {
	normalizeSubscriptionPlanInput(&input)
	if details := validateSubscriptionPlan(input); details.HasAny() {
		return SubscriptionPlan{}, details
	}
	now := s.now()
	return s.repository.CreateSubscriptionPlan(ctx, SubscriptionPlan{
		ID: s.ids.New("plan"), Code: input.Code, Name: input.Name, Description: input.Description,
		PriceAmountMinor: input.PriceAmountMinor, Currency: input.Currency, BillingPeriodMonths: input.BillingPeriodMonths,
		MaxEstablishments: input.MaxEstablishments, Status: input.Status, SortOrder: input.SortOrder,
		CreatedAt: now, UpdatedAt: now,
	})
}

func (s *Service) UpdateSubscriptionPlan(ctx context.Context, planID string, input UpdateSubscriptionPlanInput) (SubscriptionPlan, error) {
	current, err := s.repository.GetSubscriptionPlan(ctx, strings.TrimSpace(planID))
	if err != nil {
		return SubscriptionPlan{}, err
	}
	if input.Name != nil {
		value := strings.TrimSpace(*input.Name)
		input.Name = &value
	}
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		input.Description = &value
	}
	if input.Currency != nil {
		value := strings.ToUpper(strings.TrimSpace(*input.Currency))
		if value != "CDF" && value != "USD" {
			return SubscriptionPlan{}, validation.Errors{"currency": "currency must be CDF or USD"}
		}
		input.Currency = &value
	}
	if input.Status != nil {
		value := strings.ToUpper(strings.TrimSpace(*input.Status))
		if value != StatusActive && value != StatusInactive {
			return SubscriptionPlan{}, validation.Errors{"status": "status must be ACTIVE or INACTIVE"}
		}
		input.Status = &value
	}
	if input.PriceAmountMinor != nil && *input.PriceAmountMinor < 0 {
		return SubscriptionPlan{}, validation.Errors{"price_amount_minor": "price cannot be negative"}
	}
	if input.BillingPeriodMonths != nil && *input.BillingPeriodMonths <= 0 {
		return SubscriptionPlan{}, validation.Errors{"billing_period_months": "billing period must be positive"}
	}
	if input.MaxEstablishments != nil && *input.MaxEstablishments <= 0 {
		return SubscriptionPlan{}, validation.Errors{"max_establishments": "max establishments must be positive"}
	}
	effective := CreateSubscriptionPlanInput{
		Code: current.Code, Name: current.Name, Description: current.Description, PriceAmountMinor: current.PriceAmountMinor,
		Currency: current.Currency, BillingPeriodMonths: current.BillingPeriodMonths, MaxEstablishments: current.MaxEstablishments,
		Status: current.Status, SortOrder: current.SortOrder,
	}
	if input.Name != nil {
		effective.Name = *input.Name
	}
	if input.Description != nil {
		effective.Description = *input.Description
	}
	if input.PriceAmountMinor != nil {
		effective.PriceAmountMinor = *input.PriceAmountMinor
	}
	if input.Currency != nil {
		effective.Currency = *input.Currency
	}
	if input.BillingPeriodMonths != nil {
		effective.BillingPeriodMonths = *input.BillingPeriodMonths
	}
	if input.SetMaxEstablishments || input.MaxEstablishments != nil {
		effective.MaxEstablishments = input.MaxEstablishments
		input.SetMaxEstablishments = true
	}
	if input.Status != nil {
		effective.Status = *input.Status
	}
	if details := validateSubscriptionPlan(effective); details.HasAny() {
		return SubscriptionPlan{}, details
	}
	return s.repository.UpdateSubscriptionPlan(ctx, strings.TrimSpace(planID), input, s.now())
}

func (s *Service) CreateSubscriptionCheckout(ctx context.Context, input CreateSubscriptionCheckoutInput) (SubscriptionCheckout, error) {
	plan, err := s.repository.GetSubscriptionPlan(ctx, strings.TrimSpace(input.PlanID))
	if err != nil {
		return SubscriptionCheckout{}, err
	}
	if plan.Status != StatusActive || plan.PriceAmountMinor <= 0 {
		return SubscriptionCheckout{}, ErrSubscriptionPlanInactive
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	phone := strings.TrimSpace(input.Phone)
	method := strings.TrimSpace(input.PaymentMethod)
	details := validation.NewErrors()
	if email == "" && phone == "" {
		details.Add("identity", "email or phone is required")
	}
	if method == "" {
		details.Add("payment_method", "payment method is required")
	}
	if details.HasAny() {
		return SubscriptionCheckout{}, details
	}
	now := s.now()
	return s.repository.CreateSubscriptionCheckout(ctx, SubscriptionCheckout{
		ID: s.ids.New("subscription_checkout"), PlanID: plan.ID, AssignedEmail: email, AssignedPhone: phone,
		PaymentMethod: method, AmountMinor: plan.PriceAmountMinor, Currency: plan.Currency, Status: StatusPending,
		CreatedAt: now, UpdatedAt: now, Plan: plan,
	})
}

func (s *Service) ConfirmSubscriptionCheckout(ctx context.Context, checkoutID string, input ConfirmSubscriptionCheckoutInput) (ConfirmedSubscriptionCheckout, error) {
	providerReference := strings.TrimSpace(input.ProviderReference)
	if providerReference == "" {
		return ConfirmedSubscriptionCheckout{}, validation.Errors{"provider_reference": "provider reference is required"}
	}
	raw, err := newActivationKey()
	if err != nil {
		return ConfirmedSubscriptionCheckout{}, err
	}
	now := s.now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	checkout, plan, key, err := s.repository.ConfirmSubscriptionCheckout(ctx, ConfirmSubscriptionCheckoutCommand{
		CheckoutID: strings.TrimSpace(checkoutID), ProviderReference: providerReference, Now: now,
		ActivationKey: ActivationKey{
			ID: s.ids.New("activation_key"), KeyHash: hashActivationKey(raw), AssignedRole: RoleOwner,
			Permissions: PermissionsForRole(RoleOwner), MaxUses: 1, ExpiresAt: &expiresAt,
			Status: StatusActive, CreatedAt: now, UpdatedAt: now,
		},
	})
	if err != nil {
		return ConfirmedSubscriptionCheckout{}, err
	}
	return ConfirmedSubscriptionCheckout{Checkout: checkout, Plan: plan, Key: IssuedActivationKey{Key: raw, ActivationKey: key}}, nil
}

func (s *Service) CurrentSubscription(ctx context.Context, userID, organizationID string) (SubscriptionEntitlement, error) {
	if _, _, err := s.repository.GetCurrentOrganization(ctx, userID, organizationID); err != nil {
		return SubscriptionEntitlement{}, err
	}
	return s.repository.GetSubscriptionEntitlement(ctx, organizationID, s.now())
}

func (s *Service) ActivateSubscription(ctx context.Context, userID, organizationID, email, phone, rawKey string) (SubscriptionEntitlement, error) {
	_, membership, err := s.repository.GetCurrentOrganization(ctx, userID, organizationID)
	if err != nil {
		return SubscriptionEntitlement{}, err
	}
	if (membership.Role != RoleOwner && membership.Role != RoleManager) || !HasPermission(membership.Permissions, PermissionEstablishmentCreate) {
		return SubscriptionEntitlement{}, ErrForbidden
	}
	if strings.TrimSpace(rawKey) == "" {
		return SubscriptionEntitlement{}, validation.Errors{"key": "activation key is required"}
	}
	return s.repository.ActivateSubscription(ctx, ActivateSubscriptionCommand{
		KeyHash: hashActivationKey(rawKey), OrganizationID: organizationID, UserID: userID,
		Email: strings.ToLower(strings.TrimSpace(email)), Phone: strings.TrimSpace(phone),
		SubscriptionID: s.ids.New("organization_subscription"), Now: s.now(),
	})
}

func normalizeSubscriptionPlanInput(input *CreateSubscriptionPlanInput) {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	input.Status = strings.ToUpper(strings.TrimSpace(input.Status))
	if input.Currency == "" {
		input.Currency = "USD"
	}
	if input.BillingPeriodMonths == 0 {
		input.BillingPeriodMonths = 1
	}
	if input.Status == "" {
		input.Status = StatusInactive
	}
}

func validateSubscriptionPlan(input CreateSubscriptionPlanInput) validation.Errors {
	details := validation.NewErrors()
	if input.Code == "" {
		details.Add("code", "code is required")
	}
	if input.Name == "" {
		details.Add("name", "name is required")
	}
	if input.PriceAmountMinor < 0 {
		details.Add("price_amount_minor", "price cannot be negative")
	}
	if input.Currency != "CDF" && input.Currency != "USD" {
		details.Add("currency", "currency must be CDF or USD")
	}
	if input.BillingPeriodMonths <= 0 {
		details.Add("billing_period_months", "billing period must be positive")
	}
	if input.MaxEstablishments != nil && *input.MaxEstablishments <= 0 {
		details.Add("max_establishments", "max establishments must be positive")
	}
	if input.Status != StatusActive && input.Status != StatusInactive {
		details.Add("status", "status must be ACTIVE or INACTIVE")
	}
	if input.Status == StatusActive && input.PriceAmountMinor <= 0 {
		details.Add("price_amount_minor", "an active paid plan must have a positive price")
	}
	return details
}
