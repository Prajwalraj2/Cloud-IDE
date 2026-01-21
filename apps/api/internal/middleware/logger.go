// =============================================================================
// Package: middleware
// File: logger.go
// =============================================================================
//
// PURPOSE:
// This middleware logs HTTP requests with structured logging. It captures:
// 1. Request method, path, and query parameters
// 2. Response status code and body size
// 3. Request duration (latency)
// 4. Client IP and user agent
// 5. Request ID for tracing
//
// WHY IS THIS IMPORTANT?
// - Debugging: see exactly what requests are being made
// - Performance monitoring: track slow endpoints
// - Security: log suspicious activity
// - Observability: integrate with log aggregation (Loki, ELK)
//
// EXPRESS.JS EQUIVALENT:
//   const morgan = require('morgan');
//   app.use(morgan('combined'));
//   // or custom format
//   app.use(morgan(':method :url :status :response-time ms'));
//
// =============================================================================

package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// LOGGER CONFIG
// =============================================================================

type LoggerConfig struct {
	// SkipPaths are paths that won't be logged (e.g., health checks)
	SkipPaths []string
	// LogHeaders includes request headers in logs (be careful with sensitive data)
	LogHeaders bool
	// LogBody includes request body in logs (be careful with sensitive data)
	LogBody bool
}

// DefaultLoggerConfig returns sensible defaults
func DefaultLoggerConfig() LoggerConfig {
	return LoggerConfig{
		SkipPaths: []string{
			"/health",
			"/health/live",
			"/health/ready",
		},
		LogHeaders: false,
		LogBody:    false,
	}
}

// =============================================================================
// LOGGER MIDDLEWARE
// =============================================================================
// Logger returns a middleware that logs HTTP requests using structured logging.
//
// Usage:
//   app.Use(middleware.Logger(middleware.DefaultLoggerConfig()))
// =============================================================================

func Logger(config LoggerConfig) fiber.Handler {
	// Create skip path map for O(1) lookup
	skipPaths := make(map[string]bool)
	for _, path := range config.SkipPaths {
		skipPaths[path] = true
	}

	return func(c *fiber.Ctx) error {
		// Skip logging for certain paths (health checks)
		if skipPaths[c.Path()] {
			return c.Next()
		}

		// Record start time
		start := time.Now()

		// Get request ID (set by requestid middleware)
		requestID := c.Locals("requestid")

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Get response status
		status := c.Response().StatusCode()

		// Build log fields
		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("latency", duration),
			zap.String("ip", c.IP()),
			zap.Int("bytes", len(c.Response().Body())),
		}

		// Add request ID if available
		if requestID != nil {
			fields = append(fields, zap.Any("request_id", requestID))
		}

		// Add user agent
		if ua := c.Get("User-Agent"); ua != "" {
			fields = append(fields, zap.String("user_agent", ua))
		}

		// Add query string if present
		if query := c.Request().URI().QueryString(); len(query) > 0 {
			fields = append(fields, zap.ByteString("query", query))
		}

		// Add authenticated user if available
		if claims := GetUserFromContext(c); claims != nil {
			fields = append(fields, zap.String("user_id", claims.UserID.String()))
		}

		// Add headers if configured (be careful with sensitive data)
		if config.LogHeaders {
			headers := make(map[string]string)
			c.Request().Header.VisitAll(func(key, value []byte) {
				k := string(key)
				// Skip sensitive headers
				if k != "Authorization" && k != "Cookie" {
					headers[k] = string(value)
				}
			})
			fields = append(fields, zap.Any("headers", headers))
		}

		// Add error if present
		if err != nil {
			fields = append(fields, zap.Error(err))
		}

		// Log based on status code
		switch {
		case status >= 500:
			logger.Error("HTTP Request", fields...)
		case status >= 400:
			logger.Warn("HTTP Request", fields...)
		case status >= 300:
			logger.Info("HTTP Request", fields...)
		default:
			// Only log successful requests at Debug level in production
			logger.Debug("HTTP Request", fields...)
		}

		return err
	}
}

// =============================================================================
// REQUEST DURATION TRACKING
// =============================================================================
// Track slow requests for performance monitoring.
// =============================================================================

// SlowRequestThreshold is the duration above which a request is considered slow
const SlowRequestThreshold = 500 * time.Millisecond

// LogSlowRequests logs a warning for requests that take too long
// This is useful for identifying performance bottlenecks
func LogSlowRequests() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)
		if duration > SlowRequestThreshold {
			logger.Warn("Slow request detected",
				zap.String("method", c.Method()),
				zap.String("path", c.Path()),
				zap.Duration("duration", duration),
				zap.Duration("threshold", SlowRequestThreshold),
			)
		}

		return err
	}
}
