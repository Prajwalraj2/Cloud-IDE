// =============================================================================
// Package: main
// File: main.go
// =============================================================================
//
// PURPOSE:
// This is the ENTRY POINT of the application. When you run `go run cmd/server/main.go`,
// this is where execution begins. It's responsible for:
// 1. Loading configuration
// 2. Initializing all services (logger, database, cache, etc.)
// 3. Setting up the HTTP server with middleware
// 4. Registering routes
// 5. Starting the server
// 6. Handling graceful shutdown
//
// WHY IS THIS IMPORTANT?
// - Single entry point makes the app easy to understand
// - Proper initialization order prevents startup issues
// - Graceful shutdown ensures no requests are dropped during deploys
//
// EXPRESS.JS EQUIVALENT:
//   // app.js or server.js
//   require('dotenv').config();
//   const express = require('express');
//   const app = express();
//
//   // Middleware
//   app.use(cors());
//   app.use(express.json());
//
//   // Routes
//   app.use('/api', routes);
//
//   // Start server
//   app.listen(PORT, () => console.log(`Server running on port ${PORT}`));
//
// =============================================================================

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/kubernetes"
	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/internal/repository/redis"
	"github.com/devopsee/api/internal/router"
	"github.com/devopsee/api/pkg/logger"
	"github.com/devopsee/api/pkg/validator"
)

// =============================================================================
// MAIN FUNCTION
// =============================================================================
// The main function is the entry point. It orchestrates the entire startup
// and shutdown sequence of the application.
// =============================================================================

func main() {
	// =========================================================================
	// STEP 1: LOAD CONFIGURATION
	// =========================================================================
	// Load settings from environment variables and .env file
	//
	// Express.js equivalent:
	//   require('dotenv').config();
	//   const config = {
	//     port: process.env.PORT || 3000,
	//     // ... more settings
	//   };

	cfg, err := config.Load()
	if err != nil {
		// Can't use logger yet, so use fmt
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// =========================================================================
	// STEP 2: INITIALIZE LOGGER
	// =========================================================================
	// Set up structured logging before anything else
	// This way, all subsequent operations can be logged
	//
	// Express.js equivalent:
	//   const winston = require('winston');
	//   const logger = winston.createLogger({ ... });

	if err := logger.Init(cfg.Log.Level, cfg.Log.Format); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync() // Flush logs on shutdown

	logger.Info("Starting DevOpsee API",
		zap.String("env", cfg.App.Env),
		zap.Int("port", cfg.App.Port),
	)

	// =========================================================================
	// STEP 3: INITIALIZE VALIDATOR
	// =========================================================================
	// Set up request validation

	validator.Init()
	logger.Debug("Validator initialized")

	// =========================================================================
	// STEP 4: INITIALIZE DATABASE CONNECTIONS
	// =========================================================================
	// Connect to PostgreSQL and Redis

	// PostgreSQL
	db, err := postgres.New(cfg)
	if err != nil {
		logger.Error("Failed to connect to PostgreSQL", zap.Error(err))
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("Connected to PostgreSQL")

	// Redis
	rdb, err := redis.New(cfg)
	if err != nil {
		logger.Error("Failed to connect to Redis", zap.Error(err))
		os.Exit(1)
	}
	defer rdb.Close()
	logger.Info("Connected to Redis")

	// =========================================================================
	// STEP 4.5: INITIALIZE KUBERNETES CLIENT (Optional)
	// =========================================================================
	// Connect to Kubernetes cluster for workspace management
	// If connection fails, the API will run in "mock" mode (no actual workspaces)

	var k8sManager *kubernetes.WorkspaceManager
	k8sClient, err := kubernetes.NewClient(kubernetes.DefaultOptions())
	if err != nil {
		logger.Warn("Failed to connect to Kubernetes - running in mock mode",
			zap.Error(err))
		// Create a mock manager so API still works
		k8sManager = kubernetes.NewWorkspaceManager(kubernetes.NewMockClient())
	} else {
		k8sManager = kubernetes.NewWorkspaceManager(k8sClient)
		logger.Info("Connected to Kubernetes cluster")
	}

	// =========================================================================
	// STEP 5: CREATE FIBER APP
	// =========================================================================
	// Fiber is our HTTP framework (like Express for Go)
	//
	// Express.js equivalent:
	//   const app = express();

	app := fiber.New(fiber.Config{
		// App name (shown in logs)
		AppName: cfg.App.Name,

		// Disable startup banner in production
		DisableStartupMessage: cfg.IsProduction(),

		// Error handler - centralized error handling
		// Express.js equivalent: app.use((err, req, res, next) => { ... })
		ErrorHandler: customErrorHandler,

		// Body size limit (10MB)
		// Express.js equivalent: express.json({ limit: '10mb' })
		BodyLimit: 10 * 1024 * 1024,

		// Read timeout
		ReadTimeout: 10 * time.Second,

		// Write timeout
		WriteTimeout: 10 * time.Second,

		// Idle timeout (keep-alive)
		IdleTimeout: 120 * time.Second,
	})

	// =========================================================================
	// STEP 6: REGISTER MIDDLEWARE
	// =========================================================================
	// Middleware runs on every request, in order
	//
	// Express.js equivalent:
	//   app.use(cors());
	//   app.use(express.json());
	//   app.use(morgan('dev'));

	// Recovery middleware - catches panics and returns 500
	// Express.js equivalent: No direct equivalent, but similar to try-catch
	app.Use(recover.New(recover.Config{
		EnableStackTrace: cfg.App.Debug,
	}))

	// Request ID middleware - adds unique ID to each request
	// Useful for tracing requests through logs
	app.Use(requestid.New())

	// Logger middleware - logs each request
	// Express.js equivalent: app.use(morgan('combined'))
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))

	// CORS middleware - handle Cross-Origin requests
	// Express.js equivalent: app.use(cors({ origin: [...] }))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     joinOrigins(cfg.CORS.AllowedOrigins),
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
		MaxAge:           86400, // 24 hours
	}))

	// Rate limiting middleware - prevent abuse
	// Express.js equivalent: app.use(rateLimit({ windowMs: 60000, max: 100 }))
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.Requests,
		Expiration: cfg.RateLimit.Window,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Rate limit by IP address
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMITED",
					"message": "Too many requests. Please try again later.",
				},
			})
		},
	}))

	// =========================================================================
	// STEP 7: REGISTER ROUTES
	// =========================================================================
	// All routes are registered through the centralized router package.
	// This keeps all route definitions in one place for easy maintenance.
	//
	// Express.js equivalent:
	//   const router = require('./routes');
	//   app.use(router);

	r := router.New(app, cfg, db, rdb, k8sManager)
	r.RegisterRoutes()

	// =========================================================================
	// STEP 8: 404 HANDLER
	// =========================================================================
	// Handle requests to unknown routes
	//
	// Express.js equivalent:
	//   app.use((req, res) => {
	//     res.status(404).json({ error: 'Not found' });
	//   });

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "NOT_FOUND",
				"message": "The requested resource was not found",
			},
		})
	})

	// =========================================================================
	// STEP 9: START SERVER WITH GRACEFUL SHUTDOWN
	// =========================================================================
	// Start the server in a goroutine, then listen for shutdown signals.
	// Graceful shutdown ensures in-flight requests complete before stopping.
	//
	// Express.js equivalent:
	//   const server = app.listen(PORT);
	//   process.on('SIGTERM', () => {
	//     server.close(() => {
	//       console.log('Server closed');
	//     });
	//   });

	// Channel to receive shutdown signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%d", cfg.App.Port)
		logger.Info("Server listening", zap.String("address", addr))

		if err := app.Listen(addr); err != nil {
			logger.Error("Server error", zap.Error(err))
		}
	}()

	// Wait for shutdown signal
	<-shutdown
	logger.Info("Shutting down server...")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown the server
	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Error("Error during shutdown", zap.Error(err))
	}

	logger.Info("Server stopped gracefully")
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// customErrorHandler handles all errors in a consistent way
// Express.js equivalent: app.use((err, req, res, next) => { ... })
func customErrorHandler(c *fiber.Ctx, err error) error {
	// Default to 500 Internal Server Error
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error (has status code)
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Log the error
	logger.Error("Request error",
		zap.Int("status", code),
		zap.String("error", err.Error()),
		zap.String("path", c.Path()),
		zap.String("method", c.Method()),
	)

	// Return JSON error response
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "ERROR",
			"message": message,
		},
	})
}

// joinOrigins converts a slice of origins to a comma-separated string
func joinOrigins(origins []string) string {
	if len(origins) == 0 {
		return "*"
	}
	result := ""
	for i, origin := range origins {
		if i > 0 {
			result += ","
		}
		result += origin
	}
	return result
}
