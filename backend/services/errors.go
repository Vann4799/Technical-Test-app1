package services

import "errors"

var (
	ErrValidation = errors.New("validation failed")
	ErrNotFound   = errors.New("data not found")
	ErrAIProvider = errors.New("ai provider failed")
)

type AIProviderError struct {
	Message string
}

func (e AIProviderError) Error() string {
	if e.Message == "" {
		return ErrAIProvider.Error()
	}
	return e.Message
}

func (e AIProviderError) Unwrap() error {
	return ErrAIProvider
}

func NewAIProviderError(message string) AIProviderError {
	return AIProviderError{Message: message}
}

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
