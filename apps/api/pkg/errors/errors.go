// =============================================================================
// Package: errors
// File: errors.go
// =============================================================================
//
// PURPOSE:
// This package defines custom error types for the application. Having a
// standardized error system allows consistent error handling and responses
// across the entire API.
//
// WHY IS THIS IMPORTANT?
// - Consistent error format for all API responses
// - Error codes allow clients to handle errors programmatically
// - HTTP status codes are automatically determined
// - Easy to add context to errors as they bubble up
//
// EXPRESS.JS EQUIVALENT:
// In Express, you might create custom error classes:
//
//   class AppError extends Error {
//     constructor(message, statusCode, code) {
//       super(message);
//       this.statusCode = statusCode;
//       this.code = code;
//     }
//   }
//
//   throw new AppError('User not found', 404, 'USER_NOT_FOUND');
//
// In Go, we use a struct with methods instead of classes.
//
// =============================================================================

package errors

import (
	"fmt"
	"net/http"
)

// =============================================================================
// APP ERROR STRUCT
// =============================================================================
// AppError is the base error type for all application errors.
// It implements the error interface so it can be used with Go's standard
// error handling patterns.
//
// EXPRESS.JS EQUIVALENT:
//   class AppError extends Error {
//     statusCode: number;
//     code: string;
//     details: any;
//   }
// =============================================================================

type AppError struct {
	// Message is a human-readable error description
	// Sent to the client in the response body
	Message string `json:"message"`

	// Code is a machine-readable error code
	// Clients can use this to handle specific errors
	// Example: "USER_NOT_FOUND", "INVALID_TOKEN", "RATE_LIMITED"
	Code string `json:"code"`

	// HTTPStatus is the HTTP status code to return
	// Examples: 400 (Bad Request), 401 (Unauthorized), 404 (Not Found)
	HTTPStatus int `json:"-"` // "-" means don't include in JSON

	// Details contains additional error information (optional)
	// Useful for validation errors or debugging
	Details map[string]interface{} `json:"details,omitempty"`

	// Err is the underlying error (for internal logging, not sent to client)
	Err error `json:"-"`
}

// =============================================================================
// ERROR INTERFACE IMPLEMENTATION
// =============================================================================
// Go's error interface requires an Error() method that returns a string.
// This allows AppError to be used wherever the error type is expected.
//
// Express.js equivalent: Error.prototype.toString()
// =============================================================================

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the underlying error for errors.Is/errors.As compatibility
// Go 1.13+ error wrapping pattern
func (e *AppError) Unwrap() error {
	return e.Err
}

// =============================================================================
// ERROR CONSTRUCTORS
// =============================================================================
// These functions create specific types of errors with appropriate
// HTTP status codes. Use these instead of creating AppError directly.
//
// EXPRESS.JS EQUIVALENT:
//   class NotFoundError extends AppError {
//     constructor(message) {
//       super(message, 404, 'NOT_FOUND');
//     }
//   }
// =============================================================================

// New creates a generic error with a custom status code
func New(message string, code string, httpStatus int) *AppError {
	return &AppError{
		Message:    message,
		Code:       code,
		HTTPStatus: httpStatus,
	}
}

// WithError wraps an underlying error
// Use this to preserve error chain for debugging
func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}

// WithDetails adds additional context to the error
// Use for validation errors, field-specific messages, etc.
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

// =============================================================================
// COMMON ERROR TYPES
// =============================================================================
// Pre-defined error constructors for common scenarios.
// Using these ensures consistent error codes and status codes.
// =============================================================================

// -----------------------------------------------------------------------------
// 400 BAD REQUEST
// Use when: Client sent invalid data
// -----------------------------------------------------------------------------

// BadRequest creates a 400 Bad Request error
// Express.js equivalent: res.status(400).json({ error: message })
func BadRequest(message string) *AppError {
	return &AppError{
		Message:    message,
		Code:       "BAD_REQUEST",
		HTTPStatus: http.StatusBadRequest,
	}
}

// ValidationError creates a 400 error for validation failures
// Use when request body fails validation rules
func ValidationError(message string, details map[string]interface{}) *AppError {
	return &AppError{
		Message:    message,
		Code:       "VALIDATION_ERROR",
		HTTPStatus: http.StatusBadRequest,
		Details:    details,
	}
}

// -----------------------------------------------------------------------------
// 401 UNAUTHORIZED
// Use when: Authentication is required but missing or invalid
// -----------------------------------------------------------------------------

// Unauthorized creates a 401 Unauthorized error
// Express.js equivalent: res.status(401).json({ error: 'Unauthorized' })
func Unauthorized(message string) *AppError {
	if message == "" {
		message = "Authentication required"
	}
	return &AppError{
		Message:    message,
		Code:       "UNAUTHORIZED",
		HTTPStatus: http.StatusUnauthorized,
	}
}

// InvalidToken creates a 401 error for invalid JWT tokens
func InvalidToken(message string) *AppError {
	if message == "" {
		message = "Invalid or expired token"
	}
	return &AppError{
		Message:    message,
		Code:       "INVALID_TOKEN",
		HTTPStatus: http.StatusUnauthorized,
	}
}

// -----------------------------------------------------------------------------
// 403 FORBIDDEN
// Use when: User is authenticated but not authorized for this action
// -----------------------------------------------------------------------------

// Forbidden creates a 403 Forbidden error
func Forbidden(message string) *AppError {
	if message == "" {
		message = "Access denied"
	}
	return &AppError{
		Message:    message,
		Code:       "FORBIDDEN",
		HTTPStatus: http.StatusForbidden,
	}
}

// -----------------------------------------------------------------------------
// 404 NOT FOUND
// Use when: Requested resource doesn't exist
// -----------------------------------------------------------------------------

// NotFound creates a 404 Not Found error
// Express.js equivalent: res.status(404).json({ error: 'Not found' })
func NotFound(resource string) *AppError {
	message := "Resource not found"
	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}
	return &AppError{
		Message:    message,
		Code:       "NOT_FOUND",
		HTTPStatus: http.StatusNotFound,
	}
}

// -----------------------------------------------------------------------------
// 409 CONFLICT
// Use when: Request conflicts with current state (e.g., duplicate email)
// -----------------------------------------------------------------------------

// Conflict creates a 409 Conflict error
func Conflict(message string) *AppError {
	return &AppError{
		Message:    message,
		Code:       "CONFLICT",
		HTTPStatus: http.StatusConflict,
	}
}

// DuplicateEmail creates a conflict error for duplicate email registration
func DuplicateEmail() *AppError {
	return Conflict("Email already registered")
}

// -----------------------------------------------------------------------------
// 429 TOO MANY REQUESTS
// Use when: Rate limit exceeded
// -----------------------------------------------------------------------------

// TooManyRequests creates a 429 error
// Express.js equivalent: express-rate-limit sends this automatically
func TooManyRequests(message string) *AppError {
	if message == "" {
		message = "Rate limit exceeded. Please try again later"
	}
	return &AppError{
		Message:    message,
		Code:       "RATE_LIMITED",
		HTTPStatus: http.StatusTooManyRequests,
	}
}

// -----------------------------------------------------------------------------
// 500 INTERNAL SERVER ERROR
// Use when: Unexpected server error occurred
// -----------------------------------------------------------------------------

// Internal creates a 500 Internal Server Error
// Express.js equivalent: res.status(500).json({ error: 'Internal error' })
// IMPORTANT: Don't expose internal error details to clients in production!
func Internal(message string) *AppError {
	if message == "" {
		message = "An internal error occurred"
	}
	return &AppError{
		Message:    message,
		Code:       "INTERNAL_ERROR",
		HTTPStatus: http.StatusInternalServerError,
	}
}

// DatabaseError wraps a database error
// Logs the real error internally but returns a generic message to client
func DatabaseError(err error) *AppError {
	return &AppError{
		Message:    "Database operation failed",
		Code:       "DATABASE_ERROR",
		HTTPStatus: http.StatusInternalServerError,
		Err:        err, // Logged internally, not sent to client
	}
}

// -----------------------------------------------------------------------------
// 503 SERVICE UNAVAILABLE
// Use when: Service is temporarily unavailable (maintenance, overload)
// -----------------------------------------------------------------------------

// ServiceUnavailable creates a 503 error
func ServiceUnavailable(message string) *AppError {
	if message == "" {
		message = "Service temporarily unavailable"
	}
	return &AppError{
		Message:    message,
		Code:       "SERVICE_UNAVAILABLE",
		HTTPStatus: http.StatusServiceUnavailable,
	}
}

// =============================================================================
// ERROR CHECKING HELPERS
// =============================================================================

// IsAppError checks if an error is an AppError
// Use with errors.As() for proper error type checking
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if err == nil {
		return nil, false
	}
	// Type assertion to check if err is *AppError
	appErr, ok := err.(*AppError)
	return appErr, ok
}
