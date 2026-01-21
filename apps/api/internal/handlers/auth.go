// =============================================================================
// Package: handlers
// File: auth.go
// =============================================================================
//
// PURPOSE:
// This handler manages all authentication-related HTTP endpoints:
// - POST /api/v1/auth/register - Create a new user account
// - POST /api/v1/auth/login    - Authenticate and get tokens
// - POST /api/v1/auth/logout   - Invalidate tokens
// - POST /api/v1/auth/refresh  - Refresh access token
//
// WHY IS THIS IMPORTANT?
// - HTTP layer (request/response handling)
// - Validates incoming requests
// - Calls the auth service for business logic
// - Returns consistent responses
//
// EXPRESS.JS EQUIVALENT:
//   // routes/auth.js
//   router.post('/register', authController.register);
//   router.post('/login', authController.login);
//   router.post('/logout', authController.logout);
//   router.post('/refresh', authController.refreshToken);
//
// =============================================================================

package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/middleware"
	"github.com/devopsee/api/internal/services"
	"github.com/devopsee/api/pkg/response"
	"github.com/devopsee/api/pkg/validator"
)

// =============================================================================
// REQUEST TYPES
// =============================================================================
// These structs define what the client sends.
// Validation tags ensure data is valid before processing.
// =============================================================================

// RegisterRequest represents the registration request body
// EXPRESS.JS EQUIVALENT:
//
//	const { email, password, name } = req.body;
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
	Name     string `json:"name" validate:"required,min=2,max=100"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshRequest represents the token refresh request body
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// LogoutRequest represents the logout request body
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// =============================================================================
// AUTH HANDLER STRUCT
// =============================================================================

type AuthHandler struct {
	authService services.AuthService
	cfg         *config.Config
}

// NewAuthHandler creates a new auth handler with dependencies
func NewAuthHandler(authService services.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
	}
}

// =============================================================================
// ROUTE REGISTRATION
// =============================================================================

func (h *AuthHandler) RegisterRoutes(r fiber.Router) {
	auth := r.Group("/auth")

	// Public routes (no auth required)
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)

	// Protected routes (auth required)
	protected := auth.Group("/", middleware.Auth(middleware.AuthConfig{
		JWTSecret: h.cfg.JWT.Secret,
	}))
	protected.Get("/me", h.GetMe)
	protected.Post("/logout", h.Logout)
}

// =============================================================================
// HANDLERS
// =============================================================================

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "Registration details"
// @Success      201 {object} response.Response "User created successfully"
// @Failure      400 {object} response.Response "Validation error"
// @Failure      409 {object} response.Response "Email already exists"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	// Parse request body
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Call service
	result, err := h.authService.Register(c.Context(), &services.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
	})
	if err != nil {
		return response.HandleError(c, err)
	}

	// Return success response
	return response.CreatedWithMessage(c, "User registered successfully", fiber.Map{
		"user": fiber.Map{
			"id":    result.User.ID,
			"email": result.User.Email,
			"name":  result.User.Name,
		},
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_at":    result.ExpiresAt,
	})
}

// Login godoc
// @Summary      Login user
// @Description  Authenticate user and return JWT tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "Login credentials"
// @Success      200 {object} response.Response "Login successful"
// @Failure      400 {object} response.Response "Validation error"
// @Failure      401 {object} response.Response "Invalid credentials"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	// Parse request body
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Call service
	result, err := h.authService.Login(c.Context(), &services.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return response.HandleError(c, err)
	}

	// Return success response
	return response.Success(c, "Login successful", fiber.Map{
		"user": fiber.Map{
			"id":    result.User.ID,
			"email": result.User.Email,
			"name":  result.User.Name,
			"role":  result.User.Role,
		},
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_at":    result.ExpiresAt,
	})
}

// Logout godoc
// @Summary      Logout user
// @Description  Invalidate user's tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body LogoutRequest true "Refresh token to invalidate"
// @Success      200 {object} response.Response "Logout successful"
// @Failure      401 {object} response.Response "Unauthorized"
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Get user from context (set by auth middleware)
	userID := middleware.GetUserID(c)
	if userID.String() == "00000000-0000-0000-0000-000000000000" {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse request body to get refresh token
	var req LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Call service
	if err := h.authService.Logout(c.Context(), userID, req.RefreshToken); err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Logged out successfully", nil)
}

// GetMe godoc
// @Summary      Get current user
// @Description  Get the authenticated user's profile
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "User profile"
// @Failure      401 {object} response.Response "Unauthorized"
// @Router       /auth/me [get]
func (h *AuthHandler) GetMe(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID := middleware.GetUserID(c)
	if userID.String() == "00000000-0000-0000-0000-000000000000" {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get user from database
	user, err := h.authService.GetCurrentUser(c.Context(), userID)
	if err != nil {
		return response.HandleError(c, err)
	}

	// Return user profile (using ToResponse to exclude sensitive fields)
	return response.Success(c, "User profile retrieved", user.ToResponse())
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Get a new access token using refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RefreshRequest true "Refresh token"
// @Success      200 {object} response.Response "Token refreshed"
// @Failure      400 {object} response.Response "Validation error"
// @Failure      401 {object} response.Response "Invalid refresh token"
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	// Parse request body
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Call service
	result, err := h.authService.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return response.HandleError(c, err)
	}

	// Return success response
	return response.Success(c, "Token refreshed successfully", fiber.Map{
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_at":    result.ExpiresAt,
	})
}
