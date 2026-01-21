// =============================================================================
// Package: logger
// File: logger.go
// =============================================================================
//
// PURPOSE:
// This package provides structured logging for the application using Uber's Zap
// library. Structured logging outputs logs in a consistent format (JSON in
// production, human-readable in development) with contextual information.
//
// WHY IS THIS IMPORTANT?
// - Structured logs are easier to search and analyze (especially in production)
// - Consistent log format across the entire application
// - Log levels help filter noise (debug vs error)
// - Context fields help trace requests through the system
//
// EXPRESS.JS EQUIVALENT:
// In Express, you might use winston or pino:
//
//   const winston = require('winston');
//   const logger = winston.createLogger({
//     level: 'info',
//     format: winston.format.json(),
//     transports: [new winston.transports.Console()]
//   });
//   logger.info('User logged in', { userId: '123' });
//
// In Go with Zap, it looks like:
//   logger.Info("User logged in", zap.String("userId", "123"))
//
// =============================================================================

package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// =============================================================================
// GLOBAL LOGGER
// =============================================================================
// We use a global logger for convenience, similar to how console.log works.
// In production code, you might want to inject the logger as a dependency.
// =============================================================================

var (
	// Log is the global logger instance
	// Express.js equivalent: A configured winston/pino logger
	Log *zap.Logger

	// Sugar is a "sugared" logger with a more convenient API
	// Express.js equivalent: Similar to console.log but structured
	Sugar *zap.SugaredLogger
)

// =============================================================================
// INITIALIZATION
// =============================================================================
// Init creates and configures the logger based on environment settings.
//
// Parameters:
//   - level: Minimum log level (debug, info, warn, error)
//   - format: Output format (json for production, console for development)
//
// EXPRESS.JS EQUIVALENT:
//   winston.createLogger({
//     level: process.env.LOG_LEVEL || 'info',
//     format: process.env.NODE_ENV === 'production'
//       ? winston.format.json()
//       : winston.format.simple()
//   });
// =============================================================================

func Init(level string, format string) error {
	// -------------------------------------------------------------------------
	// STEP 1: Parse the log level
	// -------------------------------------------------------------------------
	// Convert string level to zap.AtomicLevel
	// Express.js equivalent: winston level strings work the same way

	var zapLevel zapcore.Level
	if err := zapLevel.UnmarshalText([]byte(level)); err != nil {
		zapLevel = zapcore.InfoLevel // Default to info if invalid
	}

	// -------------------------------------------------------------------------
	// STEP 2: Configure the encoder (output format)
	// -------------------------------------------------------------------------
	// - JSON format: For production (easy to parse by log aggregators)
	// - Console format: For development (human-readable with colors)

	var encoder zapcore.Encoder
	encoderConfig := zap.NewProductionEncoderConfig()

	// Add human-readable timestamps
	// Express.js equivalent: winston.format.timestamp()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// Add colored log levels in console mode
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	if format == "json" {
		// Production: JSON format for log aggregation (ELK, Loki, CloudWatch)
		// Output example: {"level":"INFO","timestamp":"2024-01-12T10:00:00Z","msg":"Server started"}
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder // No colors in JSON
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		// Development: Console format for readability
		// Output example: 2024-01-12T10:00:00Z  INFO  Server started
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// -------------------------------------------------------------------------
	// STEP 3: Create the logger core
	// -------------------------------------------------------------------------
	// The core combines: encoder + output destination + log level

	core := zapcore.NewCore(
		encoder,                    // How to format logs
		zapcore.AddSync(os.Stdout), // Where to write logs (stdout for containers)
		zapLevel,                   // Minimum level to log
	)

	// -------------------------------------------------------------------------
	// STEP 4: Build the logger with additional options
	// -------------------------------------------------------------------------
	// AddCaller: Adds file:line information to logs (useful for debugging)
	// AddStacktrace: Adds stack trace for error-level logs

	Log = zap.New(core,
		zap.AddCaller(),                       // Add file:line to logs
		zap.AddStacktrace(zapcore.ErrorLevel), // Stack trace for errors
	)

	// Create the sugared logger for convenience
	Sugar = Log.Sugar()

	return nil
}

// =============================================================================
// CONVENIENCE FUNCTIONS
// =============================================================================
// These functions provide a simple API similar to console.log in JavaScript.
// They use the global logger so you don't need to pass it around.
//
// EXPRESS.JS EQUIVALENT:
//   console.log('message');      → logger.Info("message")
//   console.error('message');    → logger.Error("message")
//   console.debug('message');    → logger.Debug("message")
// =============================================================================

// Info logs an info-level message
// Use for: Normal operational messages, successful operations
// Example: logger.Info("User logged in", zap.String("userId", "123"))
func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

// Debug logs a debug-level message
// Use for: Detailed information useful for debugging
// Note: Not shown in production (level is usually INFO or higher)
func Debug(msg string, fields ...zap.Field) {
	Log.Debug(msg, fields...)
}

// Warn logs a warning-level message
// Use for: Unexpected but handled situations, deprecation warnings
func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}

// Error logs an error-level message
// Use for: Errors that need attention but don't crash the app
// Includes stack trace automatically
func Error(msg string, fields ...zap.Field) {
	Log.Error(msg, fields...)
}

// Fatal logs a fatal-level message and exits the application
// Use for: Unrecoverable errors during startup
// WARNING: This will terminate the program!
func Fatal(msg string, fields ...zap.Field) {
	Log.Fatal(msg, fields...)
}

// =============================================================================
// WITH CONTEXT
// =============================================================================
// These functions create a new logger with additional context fields.
// Useful for adding request-specific information to all logs.
//
// EXPRESS.JS EQUIVALENT (using winston):
//   const childLogger = logger.child({ requestId: 'abc123' });
//   childLogger.info('Processing request'); // Includes requestId in all logs
// =============================================================================

// With creates a child logger with additional fields
// All logs from this logger will include the specified fields
func With(fields ...zap.Field) *zap.Logger {
	return Log.With(fields...)
}

// WithRequestID creates a logger with request ID context
// Use this at the start of each request handler
func WithRequestID(requestID string) *zap.Logger {
	return Log.With(zap.String("request_id", requestID))
}

// WithUserID creates a logger with user ID context
// Use after authentication to track user actions
func WithUserID(userID string) *zap.Logger {
	return Log.With(zap.String("user_id", userID))
}

// =============================================================================
// CLEANUP
// =============================================================================

// Sync flushes any buffered log entries
// Call this before application shutdown
// Express.js equivalent: No direct equivalent, but similar to closing streams
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
