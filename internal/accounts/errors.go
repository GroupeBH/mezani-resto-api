package accounts

import "errors"

var (
	ErrActivationKeyInvalid         = errors.New("activation key is invalid")
	ErrActivationKeyExpired         = errors.New("activation key is expired")
	ErrActivationKeyRevoked         = errors.New("activation key is revoked")
	ErrActivationKeyUsed            = errors.New("activation key has reached its usage limit")
	ErrActivationIdentityMismatch   = errors.New("activation key does not match this identity")
	ErrInvalidCredentials           = errors.New("invalid credentials")
	ErrUserNotFound                 = errors.New("user not found")
	ErrOrganizationNotFound         = errors.New("organization not found")
	ErrOrganizationSuspended        = errors.New("organization is suspended")
	ErrEstablishmentNotFound        = errors.New("establishment not found")
	ErrMembershipNotFound           = errors.New("membership not found")
	ErrForbidden                    = errors.New("forbidden")
	ErrEstablishmentLimitReached    = errors.New("establishment limit reached")
	ErrConflict                     = errors.New("resource already exists")
	ErrSubscriptionPlanNotFound     = errors.New("subscription plan not found")
	ErrSubscriptionPlanInactive     = errors.New("subscription plan is inactive")
	ErrSubscriptionCheckoutNotFound = errors.New("subscription checkout not found")
	ErrSubscriptionPaymentRequired  = errors.New("a confirmed subscription payment is required")
	ErrSubscriptionInactive         = errors.New("subscription is inactive or expired")
)
