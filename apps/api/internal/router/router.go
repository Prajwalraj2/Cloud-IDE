// =============================================================================
// Package: router
// File: router.go
// =============================================================================
//
// PURPOSE:
// This package provides CENTRALIZED route registration. Having all routes
// in one place makes it easy to:
// 1. See the entire API surface at a glance
// 2. Apply consistent middleware to route groups
// 3. Version the API (/api/v1, /api/v2)
// 4. Document the API structure
//
// WHY IS THIS IMPORTANT?
// - Single source of truth for all routes
// - Easier to maintain as the API grows
// - Clear separation between routing and handling
// - Makes API documentation easier
//
// EXPRESS.JS EQUIVALENT:
//   // routes/index.js
//   const express = require('express');
//   const router = express.Router();
//
//   router.use('/auth', authRoutes);
//   router.use('/users', userRoutes);
//   router.use('/workspaces', workspaceRoutes);
//
//   module.exports = router;
//
// =============================================================================

package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/handlers"
	"github.com/devopsee/api/internal/kubernetes"
	"github.com/devopsee/api/internal/middleware"
	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/internal/repository/redis"
	"github.com/devopsee/api/internal/services"
	ws "github.com/devopsee/api/internal/websocket"
)

// =============================================================================
// ROUTER STRUCT
// =============================================================================
// Router holds all handlers and provides route registration.
// This is where DEPENDENCY INJECTION happens - handlers receive their
// dependencies (services, repositories) when created.
// =============================================================================

type Router struct {
	app        *fiber.App
	cfg        *config.Config
	db         *postgres.DB
	rdb        *redis.Client
	k8sManager *kubernetes.WorkspaceManager

	// Handlers
	healthHandler    *handlers.HealthHandler
	authHandler      *handlers.AuthHandler
	workspaceHandler *handlers.WorkspaceHandler
	fileHandler      *handlers.FileHandler
	portHandler      *handlers.PortHandler
	terminalHandler  *ws.TerminalHandler
}

// =============================================================================
// CONSTRUCTOR
// =============================================================================
// New creates a new Router with all handlers initialized.
// This receives database/redis/kubernetes connections to pass to handlers.
// =============================================================================

func New(app *fiber.App, cfg *config.Config, db *postgres.DB, rdb *redis.Client, k8sManager *kubernetes.WorkspaceManager) *Router {
	// -------------------------------------------------------------------------
	// Initialize Repositories
	// -------------------------------------------------------------------------
	// Repositories handle database operations
	userRepo := postgres.NewUserRepository(db)
	workspaceRepo := postgres.NewWorkspaceRepository(db)

	// -------------------------------------------------------------------------
	// Initialize Services
	// -------------------------------------------------------------------------
	// Services contain business logic and use repositories
	authService := services.NewAuthService(cfg, userRepo, rdb)
	workspaceService := services.NewWorkspaceService(cfg, workspaceRepo, userRepo, k8sManager)
	fileService := services.NewFileService(workspaceRepo)
	portService := services.NewPortService(workspaceRepo)

	// -------------------------------------------------------------------------
	// Initialize Handlers
	// -------------------------------------------------------------------------
	// Handlers handle HTTP requests and use services
	return &Router{
		app:              app,
		cfg:              cfg,
		db:               db,
		rdb:              rdb,
		k8sManager:       k8sManager,
		healthHandler:    handlers.NewHealthHandler(db, rdb),
		authHandler:      handlers.NewAuthHandler(authService, cfg),
		workspaceHandler: handlers.NewWorkspaceHandler(workspaceService, cfg),
		fileHandler:      handlers.NewFileHandler(fileService, cfg),
		portHandler:      handlers.NewPortHandler(portService, cfg),
		terminalHandler:  ws.NewTerminalHandler(workspaceRepo, k8sManager.Client()),
	}
}

// =============================================================================
// ROUTE REGISTRATION
// =============================================================================
// RegisterRoutes sets up all API routes.
// This is the SINGLE PLACE where all routes are defined.
//
// EXPRESS.JS EQUIVALENT:
//   app.use('/api/v1', apiRouter);
// =============================================================================

func (r *Router) RegisterRoutes() {
	// -------------------------------------------------------------------------
	// HEALTH CHECK ROUTES (No prefix)
	// -------------------------------------------------------------------------
	// These are at root level for Kubernetes probes
	r.healthHandler.RegisterRoutes(r.app)

	// -------------------------------------------------------------------------
	// API VERSION 1 ROUTES
	// -------------------------------------------------------------------------
	v1 := r.app.Group("/api/v1")

	// Root endpoint
	v1.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Welcome to DevOpsee API | This is just a static message",
			"version": "1.0.0",
		})
	})

	// AUTH ROUTES: /api/v1/auth/*
	r.authHandler.RegisterRoutes(v1)

	// WORKSPACE ROUTES: /api/v1/workspaces/*
	r.workspaceHandler.RegisterRoutes(v1)

	// FILE ROUTES: /api/v1/workspaces/:id/files/*
	r.fileHandler.RegisterRoutes(v1)

	// PORT ROUTES: /api/v1/workspaces/:id/ports
	r.portHandler.RegisterRoutes(v1)

	// -------------------------------------------------------------------------
	// WEBSOCKET ROUTES
	// -------------------------------------------------------------------------
	r.registerWebSocketRoutes()
}

// =============================================================================
// WEBSOCKET ROUTES
// =============================================================================
// registerWebSocketRoutes sets up WebSocket routes for terminal and other
// real-time features.
//
// ENDPOINT: /ws/terminal/:workspaceId
// - Establishes WebSocket connection for terminal PTY session
// - Requires JWT authentication via query parameter
// =============================================================================

func (r *Router) registerWebSocketRoutes() {
	// WebSocket group
	wsGroup := r.app.Group("/ws")

	// Terminal WebSocket endpoint
	// Usage: ws://localhost:8081/ws/terminal/{workspaceId}?token={jwt}
	wsGroup.Use("/terminal/:workspaceId", func(c *fiber.Ctx) error {
		// Check if this is a WebSocket upgrade request
		if websocket.IsWebSocketUpgrade(c) {
			// Authenticate via query parameter token
			token := c.Query("token")
			if token == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "UNAUTHORIZED",
						"message": "Token is required",
					},
				})
			}

			// Validate token and get user ID
			userID, err := middleware.ValidateTokenAndGetUserID(token, r.cfg.JWT.Secret)
			if err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "UNAUTHORIZED",
						"message": "Invalid token",
					},
				})
			}

			// Parse workspace ID
			workspaceID, err := uuid.Parse(c.Params("workspaceId"))
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "BAD_REQUEST",
						"message": "Invalid workspace ID",
					},
				})
			}

			// Store in locals for handler
			c.Locals("userID", userID)
			c.Locals("workspaceID", workspaceID)

			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	// WebSocket handler
	wsGroup.Get("/terminal/:workspaceId", websocket.New(r.terminalHandler.HandleTerminal))
}

// =============================================================================
// ROUTE GROUP HELPERS
// =============================================================================
// These methods organize routes by domain/feature.
// =============================================================================

// registerAuthRoutes sets up authentication routes
// POST /api/v1/auth/register - Register new user
// POST /api/v1/auth/login    - Login user
// POST /api/v1/auth/logout   - Logout user
// POST /api/v1/auth/refresh  - Refresh tokens
// func (r *Router) registerAuthRoutes(v1 fiber.Router) {
// 	auth := v1.Group("/auth")
// 	auth.Post("/register", r.authHandler.Register)
// 	auth.Post("/login", r.authHandler.Login)
// 	auth.Post("/logout", r.authHandler.Logout)
// 	auth.Post("/refresh", r.authHandler.RefreshToken)
// }

// registerUserRoutes sets up user management routes
// GET    /api/v1/users/me      - Get current user
// PATCH  /api/v1/users/me      - Update current user
// DELETE /api/v1/users/me      - Delete current user
// func (r *Router) registerUserRoutes(v1 fiber.Router) {
// 	users := v1.Group("/users")
// 	users.Use(r.authMiddleware) // All user routes require auth
// 	users.Get("/me", r.userHandler.GetMe)
// 	users.Patch("/me", r.userHandler.UpdateMe)
// 	users.Delete("/me", r.userHandler.DeleteMe)
// }

// registerWorkspaceRoutes sets up workspace routes
// GET    /api/v1/workspaces          - List user's workspaces
// POST   /api/v1/workspaces          - Create workspace
// GET    /api/v1/workspaces/:id      - Get workspace
// PATCH  /api/v1/workspaces/:id      - Update workspace
// DELETE /api/v1/workspaces/:id      - Delete workspace
// POST   /api/v1/workspaces/:id/start - Start workspace
// POST   /api/v1/workspaces/:id/stop  - Stop workspace
// func (r *Router) registerWorkspaceRoutes(v1 fiber.Router) {
// 	workspaces := v1.Group("/workspaces")
// 	workspaces.Use(r.authMiddleware) // All workspace routes require auth
// 	workspaces.Get("/", r.workspaceHandler.List)
// 	workspaces.Post("/", r.workspaceHandler.Create)
// 	workspaces.Get("/:id", r.workspaceHandler.Get)
// 	workspaces.Patch("/:id", r.workspaceHandler.Update)
// 	workspaces.Delete("/:id", r.workspaceHandler.Delete)
// 	workspaces.Post("/:id/start", r.workspaceHandler.Start)
// 	workspaces.Post("/:id/stop", r.workspaceHandler.Stop)
// }
