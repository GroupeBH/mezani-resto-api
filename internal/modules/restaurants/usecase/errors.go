package usecase

import "errors"

var ErrRestaurantNotFound = errors.New("restaurant not found")
var ErrRestaurantRoleNotFound = errors.New("restaurant role not found")
var ErrRestaurantGradeNotFound = errors.New("restaurant grade not found")
var ErrRestaurantStaffNotFound = errors.New("restaurant staff not found")
var ErrRegistrationCodeInvalid = errors.New("registration code is invalid or expired")
var ErrRestaurantUserAlreadyExists = errors.New("restaurant user already exists")
var ErrRestaurantUserAlreadyRegistered = errors.New("restaurant user already registered")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrForbidden = errors.New("forbidden")
