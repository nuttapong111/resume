package domain

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrTooManyAttempts = errors.New("too many attempts")
)

// ValidationError lists invalid fields with a message for the person.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "validation failed" }

func Invalid(field, message string) error {
	return &ValidationError{Fields: map[string]string{field: message}}
}
