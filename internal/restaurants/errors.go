package restaurants

import "errors"

var (
	ErrRestaurantNotFound              = errors.New("restaurant not found")
	ErrRestaurantRoleNotFound          = errors.New("restaurant role not found")
	ErrRestaurantGradeNotFound         = errors.New("restaurant grade not found")
	ErrRestaurantStaffNotFound         = errors.New("restaurant staff not found")
	ErrRegistrationCodeInvalid         = errors.New("registration code is invalid or expired")
	ErrRestaurantUserAlreadyExists     = errors.New("restaurant user already exists")
	ErrRestaurantUserAlreadyRegistered = errors.New("restaurant user already registered")
	ErrInvalidCredentials              = errors.New("invalid credentials")
	ErrForbidden                       = errors.New("forbidden")
)
