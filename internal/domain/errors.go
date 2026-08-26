package domain

import "errors"

var (
	ErrNotFound            = errors.New("resource not found")
	ErrConflict            = errors.New("state conflict")
	ErrValidation          = errors.New("validation failed")
	ErrForbiddenTransition = errors.New("transition is not allowed")
	ErrCapacity            = errors.New("gallery capacity exceeded")
	ErrConditionMismatch   = errors.New("gallery conditions do not satisfy exhibit requirements")
)
