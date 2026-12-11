package config

import validator "github.com/go-playground/validator/v10"

// NewValidator creates the validator used by all use cases.
func NewValidator() *validator.Validate {
	return validator.New()
}
