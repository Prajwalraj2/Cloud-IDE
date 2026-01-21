// =============================================================================
// Package: validator
// File: validator.go
// =============================================================================
//
// PURPOSE:
// This package provides request validation using go-playground/validator.
// It validates struct fields using tags and returns detailed error messages.
//
// WHY IS THIS IMPORTANT?
// - Validates all incoming data before processing
// - Returns clear, actionable error messages to clients
// - Prevents invalid data from reaching the database
// - Centralizes validation logic
//
// EXPRESS.JS EQUIVALENT:
// In Express, you might use express-validator or Joi:
//
//   const { body, validationResult } = require('express-validator');
//
//   app.post('/users',
//     body('email').isEmail().withMessage('Invalid email'),
//     body('password').isLength({ min: 8 }).withMessage('Password too short'),
//     (req, res) => {
//       const errors = validationResult(req);
//       if (!errors.isEmpty()) {
//         return res.status(400).json({ errors: errors.array() });
//       }
//       // ... handle valid request
//     }
//   );
//
// In Go, we use struct tags for validation:
//   type CreateUserRequest struct {
//     Email    string `validate:"required,email"`
//     Password string `validate:"required,min=8"`
//   }
//
// =============================================================================

package validator

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// =============================================================================
// GLOBAL VALIDATOR
// =============================================================================
// We use a global validator instance because it caches struct information,
// making subsequent validations faster.
// =============================================================================

// Validate is the global validator instance
// Express.js equivalent: A configured Joi schema or express-validator
var Validate *validator.Validate

// =============================================================================
// INITIALIZATION
// =============================================================================
// Init creates and configures the validator with custom rules and error messages.
// =============================================================================

func Init() {
	Validate = validator.New()

	// -------------------------------------------------------------------------
	// Register custom tag name function
	// -------------------------------------------------------------------------
	// By default, validation errors use the Go struct field name (e.g., "Email")
	// We want to use the JSON field name (e.g., "email") for API consistency
	//
	// Express.js equivalent: Using field names from req.body

	Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		// Get the json tag
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// -------------------------------------------------------------------------
	// Register custom validators (optional)
	// -------------------------------------------------------------------------
	// You can add custom validation rules here. Examples:
	// - Strong password validation
	// - Username format validation
	// - Slug format validation

	// Example: Register a "username" validator
	// _ = Validate.RegisterValidation("username", validateUsername)
}

// =============================================================================
// VALIDATION FUNCTIONS
// =============================================================================
// These functions validate structs and return formatted error messages.
// =============================================================================

// ValidateStruct validates a struct and returns a map of field errors
// Returns nil if validation passes
//
// EXPRESS.JS EQUIVALENT:
//
//	const errors = validationResult(req);
//	if (!errors.isEmpty()) {
//	  return res.status(400).json({ errors: errors.mapped() });
//	}
//
// Go equivalent:
//
//	if errors := validator.ValidateStruct(createUserRequest); errors != nil {
//	  return response.ValidationError(c, "Validation failed", errors)
//	}
func ValidateStruct(s interface{}) map[string]string {
	err := Validate.Struct(s)
	if err == nil {
		return nil
	}

	// Convert validation errors to a map
	errors := make(map[string]string)

	for _, err := range err.(validator.ValidationErrors) {
		// Get the field name and error message
		field := err.Field()
		errors[field] = getErrorMessage(err)
	}

	return errors
}

// getErrorMessage returns a human-readable error message for a validation error
// Converts cryptic validator tags into user-friendly messages
func getErrorMessage(err validator.FieldError) string {
	field := err.Field()

	// Map validation tags to human-readable messages
	// Express.js equivalent: .withMessage('Custom message') in express-validator
	switch err.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return field + " must be at least " + err.Param() + " characters"
	case "max":
		return field + " must be at most " + err.Param() + " characters"
	case "gte":
		return field + " must be greater than or equal to " + err.Param()
	case "lte":
		return field + " must be less than or equal to " + err.Param()
	case "len":
		return field + " must be exactly " + err.Param() + " characters"
	case "alphanum":
		return field + " must contain only alphanumeric characters"
	case "url":
		return field + " must be a valid URL"
	case "uuid":
		return field + " must be a valid UUID"
	case "oneof":
		return field + " must be one of: " + err.Param()
	case "eqfield":
		return field + " must match " + err.Param()
	default:
		return field + " is invalid"
	}
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// ValidateVar validates a single variable
// Useful for validating individual values like query parameters
//
// Example:
//
//	if err := validator.ValidateVar(email, "required,email"); err != nil {
//	  return response.BadRequest(c, "Invalid email")
//	}
func ValidateVar(value interface{}, tag string) error {
	return Validate.Var(value, tag)
}

// IsValidEmail checks if a string is a valid email address
func IsValidEmail(email string) bool {
	return Validate.Var(email, "required,email") == nil
}

// IsValidUUID checks if a string is a valid UUID
func IsValidUUID(id string) bool {
	return Validate.Var(id, "required,uuid") == nil
}

// =============================================================================
// COMMON VALIDATION TAGS REFERENCE
// =============================================================================
// Use these tags in your struct definitions:
//
// Required fields:
//   `validate:"required"`           - Field must be present and not empty
//
// String length:
//   `validate:"min=8"`              - Minimum 8 characters
//   `validate:"max=100"`            - Maximum 100 characters
//   `validate:"len=36"`             - Exactly 36 characters
//
// Format validation:
//   `validate:"email"`              - Valid email format
//   `validate:"url"`                - Valid URL format
//   `validate:"uuid"`               - Valid UUID format
//   `validate:"alphanum"`           - Only letters and numbers
//
// Numeric validation:
//   `validate:"gte=0"`              - Greater than or equal to 0
//   `validate:"lte=100"`            - Less than or equal to 100
//   `validate:"gt=0"`               - Greater than 0
//
// Choice validation:
//   `validate:"oneof=active inactive pending"` - Must be one of these values
//
// Field comparison:
//   `validate:"eqfield=Password"`   - Must equal the Password field
//
// Combining rules:
//   `validate:"required,min=8,max=100"` - Multiple rules, comma-separated
//
// Optional fields (omitempty):
//   `validate:"omitempty,email"`    - Only validate if present
//
// EXAMPLE STRUCT:
//   type CreateUserRequest struct {
//     Email           string `json:"email" validate:"required,email"`
//     Password        string `json:"password" validate:"required,min=8,max=100"`
//     ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
//     Name            string `json:"name" validate:"required,min=2,max=50"`
//     Role            string `json:"role" validate:"omitempty,oneof=user admin"`
//   }
// =============================================================================
