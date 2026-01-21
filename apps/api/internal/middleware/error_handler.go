// =============================================================================
// Package: middleware
// File: error_handler.go
// =============================================================================
//
// PURPOSE:
// This file provides centralized error handling for the API. It:
// 1. Catches all errors from handlers
// 2. Converts them to consistent API responses
// 3. Logs errors for debugging
// 4. Hides internal error details in production
//
// WHY IS THIS IMPORTANT?
// - Consistent error format across all endpoints
// - Security: internal errors aren't exposed to clients
// - Centralized logging for all errors
// - Makes debugging easier
//
// EXPRESS.JS EQUIVALENT:
//   app.use((err, req, res, next) => {
//     console.error(err.stack);
//     res.status(err.status || 500).json({
//       error: {
//         message: err.message || 'Internal Server Error'
//       }
//     });
//   });
//
// =============================================================================

package middleware

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// ERROR HANDLER CONFIG
// =============================================================================

type ErrorHandlerConfig struct {
	// ShowStackTrace shows stack trace in development
	ShowStackTrace bool
	// HideInternalErrors hides internal error details in production
	HideInternalErrors bool
}

// =============================================================================
// ERROR HANDLER
// =============================================================================
// ErrorHandler returns a custom error handler for Fiber.
// Set this in fiber.Config.ErrorHandler.
//
// Usage:
//   app := fiber.New(fiber.Config{
//     ErrorHandler: middleware.ErrorHandler(middleware.ErrorHandlerConfig{
//       ShowStackTrace:     cfg.App.Debug,
//       HideInternalErrors: cfg.IsProduction(),
//     }),
//   })
// =============================================================================

func ErrorHandler(config ErrorHandlerConfig) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		// Default values
		statusCode := fiber.StatusInternalServerError
		errorCode := "INTERNAL_ERROR"
		message := "An unexpected error occurred"

		// =====================================================================
		// Handle different error types
		// =====================================================================

		switch e := err.(type) {
		// ---------------------------------------------------------------------
		// Our custom AppError type
		// ---------------------------------------------------------------------
		case *apperrors.AppError:
			statusCode = e.HTTPStatus
			errorCode = e.Code
			message = e.Message

			// Log based on severity
			logError(c, e.HTTPStatus, err)

		// ---------------------------------------------------------------------
		// Fiber's built-in error type
		// ---------------------------------------------------------------------
		case *fiber.Error:
			statusCode = e.Code
			message = e.Message
			errorCode = getErrorCode(e.Code)

			logError(c, e.Code, err)

		// ---------------------------------------------------------------------
		// Standard Go error
		// ---------------------------------------------------------------------
		default:
			// Log the actual error (hidden from client)
			logger.Error("Unhandled error",
				zap.Error(err),
				zap.String("path", c.Path()),
				zap.String("method", c.Method()),
				zap.String("ip", c.IP()),
			)

			// Hide internal error details in production
			if config.HideInternalErrors {
				message = "An unexpected error occurred"
			} else {
				message = err.Error()
			}
		}

		// =====================================================================
		// Build error response
		// =====================================================================

		response := fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    errorCode,
				"message": message,
			},
		}

		// Add stack trace in development (if available)
		// Note: Stack traces are logged server-side, not exposed to clients
		_ = config.ShowStackTrace // Placeholder for future stack trace feature

		// Add request ID if available
		if requestID := c.Locals("requestid"); requestID != nil {
			response["request_id"] = requestID
		}

		return c.Status(statusCode).JSON(response)
	}
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// logError logs errors with appropriate level based on status code
func logError(c *fiber.Ctx, statusCode int, err error) {
	fields := []zap.Field{
		zap.Int("status", statusCode),
		zap.String("path", c.Path()),
		zap.String("method", c.Method()),
		zap.String("ip", c.IP()),
		zap.Error(err),
	}

	// Add request ID if available
	if requestID := c.Locals("requestid"); requestID != nil {
		fields = append(fields, zap.Any("request_id", requestID))
	}

	// Log level based on status code
	switch {
	case statusCode >= 500:
		logger.Error("Server error", fields...)
	case statusCode >= 400:
		logger.Warn("Client error", fields...)
	default:
		logger.Debug("Request error", fields...)
	}
}

// getErrorCode maps HTTP status codes to error codes
func getErrorCode(statusCode int) string {
	codes := map[int]string{
		400: "BAD_REQUEST",
		401: "UNAUTHORIZED",
		403: "FORBIDDEN",
		404: "NOT_FOUND",
		405: "METHOD_NOT_ALLOWED",
		409: "CONFLICT",
		422: "UNPROCESSABLE_ENTITY",
		429: "RATE_LIMITED",
		500: "INTERNAL_ERROR",
		502: "BAD_GATEWAY",
		503: "SERVICE_UNAVAILABLE",
		504: "GATEWAY_TIMEOUT",
	}

	if code, ok := codes[statusCode]; ok {
		return code
	}
	return "ERROR"
}

// =============================================================================
// RECOVERY MIDDLEWARE
// =============================================================================
// RecoverConfig extends Fiber's recover middleware with better logging.
// =============================================================================

// RecoverMiddleware catches panics and converts them to errors
// This prevents the server from crashing on unexpected panics
func RecoverMiddleware(debug bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered",
					zap.Any("panic", r),
					zap.String("path", c.Path()),
					zap.String("method", c.Method()),
				)

				err := c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "INTERNAL_ERROR",
						"message": "An unexpected error occurred",
					},
				})
				if err != nil {
					logger.Error("Failed to send panic response", zap.Error(err))
				}
			}
		}()

		return c.Next()
	}
}
