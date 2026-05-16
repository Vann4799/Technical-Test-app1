package services

import "errors"

var (
	ErrValidation = errors.New("validation failed")
	ErrNotFound   = errors.New("data not found")
)

type ValidationError struct {
	Fields map[string]string
}

func (e ValidationError) Error() string {
	return ErrValidation.Error()
}

func (e ValidationError) Unwrap() error {
	return ErrValidation
}

func NewValidationError(fields map[string]string) ValidationError {
	return ValidationError{Fields: fields}
}
