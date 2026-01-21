// =============================================================================
// Package: response
// File: response.go
// =============================================================================
//
// PURPOSE:
// This package provides standardized API response helpers. All API endpoints
// should use these functions to ensure consistent response format across
// the entire application.
//
// WHY IS THIS IMPORTANT?
// - Consistent response format makes the API predictable for clients
// - Clients can rely on the same structure for success and error responses
// - Reduces boilerplate code in handlers
// - Easier to add global response modifications (logging, headers, etc.)
//
// EXPRESS.JS EQUIVALENT:
// In Express, you might create response helpers:
//
//   const sendSuccess = (res, data, status = 200) => {
//     res.status(status).json({
//       success: true,
//       data: data
//     });
//   };
//
//   const sendError = (res, error) => {
//     res.status(error.statusCode || 500).json({
//       success: false,
//       error: { message: error.message, code: error.code }
//     });
//   };
//
// =============================================================================

package response

import (
	"github.com/devopsee/api/pkg/errors"
	"github.com/gofiber/fiber/v2"
)

// =============================================================================
// RESPONSE STRUCTURES
// =============================================================================
// These structs define the shape of API responses.
// Using structs ensures type safety and consistent JSON output.
// =============================================================================

// SuccessResponse is the standard format for successful responses
// All successful API responses should use this structure
type SuccessResponse struct {
	// Success is always true for successful responses
	Success bool `json:"success"`

	// Message is an optional human-readable message
	Message string `json:"message,omitempty"`

	// Data contains the response payload
	Data interface{} `json:"data,omitempty"`

	// Meta contains pagination or other metadata
	Meta *Meta `json:"meta,omitempty"`
}

// ErrorResponse is the standard format for error responses
// All error API responses should use this structure
type ErrorResponse struct {
	// Success is always false for error responses
	Success bool `json:"success"`

	// Error contains error details
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains the error information
type ErrorDetail struct {
	// Code is a machine-readable error code
	Code string `json:"code"`

	// Message is a human-readable error description
	Message string `json:"message"`

	// Details contains additional error context (validation errors, etc.)
	Details map[string]interface{} `json:"details,omitempty"`
}

// Meta contains response metadata (pagination, etc.)
type Meta struct {
	// Page is the current page number (1-indexed)
	Page int `json:"page,omitempty"`

	// PerPage is the number of items per page
	PerPage int `json:"per_page,omitempty"`

	// Total is the total number of items
	Total int64 `json:"total,omitempty"`

	// TotalPages is the total number of pages
	TotalPages int `json:"total_pages,omitempty"`
}

// =============================================================================
// SUCCESS RESPONSE HELPERS
// =============================================================================
// These functions create and send successful responses.
//
// EXPRESS.JS EQUIVALENT:
//   res.status(200).json({ success: true, data: users });
//
// Go/Fiber equivalent:
//   return response.OK(c, users)
// =============================================================================

// OK sends a 200 OK response with data
// Use for: Successful GET requests, successful operations
func OK(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// OKWithMessage sends a 200 OK response with a message
// Use for: Operations that don't return data but need confirmation
func OKWithMessage(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusOK).JSON(SuccessResponse{
		Success: true,
		Message: message,
	})
}

// OKWithPagination sends a 200 OK response with paginated data
// Use for: List endpoints that return paginated results
func OKWithPagination(c *fiber.Ctx, data interface{}, page, perPage int, total int64) error {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return c.Status(fiber.StatusOK).JSON(SuccessResponse{
		Success: true,
		Data:    data,
		Meta: &Meta{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// Created sends a 201 Created response with data
// Use for: Successful POST requests that create a resource
// Express.js equivalent: res.status(201).json({ success: true, data: newUser })
func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// NoContent sends a 204 No Content response
// Use for: Successful DELETE requests or updates with no return data
// Express.js equivalent: res.status(204).send()
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// =============================================================================
// ERROR RESPONSE HELPERS
// =============================================================================
// These functions create and send error responses.
//
// EXPRESS.JS EQUIVALENT:
//   res.status(404).json({
//     success: false,
//     error: { code: 'NOT_FOUND', message: 'User not found' }
//   });
//
// Go/Fiber equivalent:
//   return response.Error(c, errors.NotFound("User"))
// =============================================================================

// Error sends an error response based on AppError
// This is the main error response function - use this in handlers
func Error(c *fiber.Ctx, err error) error {
	// Check if it's our custom AppError type
	if appErr, ok := errors.IsAppError(err); ok {
		return c.Status(appErr.HTTPStatus).JSON(ErrorResponse{
			Success: false,
			Error: ErrorDetail{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
	}

	// For unexpected errors, return a generic 500 error
	// IMPORTANT: Don't expose internal error details to clients!
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    "INTERNAL_ERROR",
			Message: "An internal error occurred",
		},
	})
}

// =============================================================================
// CONVENIENCE ERROR HELPERS
// =============================================================================
// Shortcuts for common error responses
// =============================================================================

// BadRequest sends a 400 Bad Request response
func BadRequest(c *fiber.Ctx, message string) error {
	return Error(c, errors.BadRequest(message))
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *fiber.Ctx, message string) error {
	return Error(c, errors.Unauthorized(message))
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *fiber.Ctx, message string) error {
	return Error(c, errors.Forbidden(message))
}

// NotFound sends a 404 Not Found response
func NotFound(c *fiber.Ctx, resource string) error {
	return Error(c, errors.NotFound(resource))
}

// Conflict sends a 409 Conflict response
func Conflict(c *fiber.Ctx, message string) error {
	return Error(c, errors.Conflict(message))
}

// InternalError sends a 500 Internal Server Error response
func InternalError(c *fiber.Ctx) error {
	return Error(c, errors.Internal(""))
}

// ValidationError sends a 400 response with validation details
func ValidationError(c *fiber.Ctx, message string, details map[string]string) error {
	// Convert map[string]string to map[string]interface{}
	detailsInterface := make(map[string]interface{})
	for k, v := range details {
		detailsInterface[k] = v
	}
	return Error(c, errors.ValidationError(message, detailsInterface))
}

// =============================================================================
// ADDITIONAL HELPERS
// =============================================================================

// Success sends a 200 OK response with a message and optional data
// Use for: Operations that return data with a confirmation message
func Success(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// CreatedWithMessage sends a 201 Created response with a message and data
// Use for: Successful POST requests with a confirmation message
func CreatedWithMessage(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// HandleError is an alias for Error - handles any error type
// Use this when you want to handle errors from services
func HandleError(c *fiber.Ctx, err error) error {
	return Error(c, err)
}
