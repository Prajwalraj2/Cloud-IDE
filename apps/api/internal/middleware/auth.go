// =============================================================================
// Package: middleware
// File: auth.go
// =============================================================================
//
// PURPOSE:
// This middleware validates JWT tokens and protects routes that require
// authentication. It:
// 1. Extracts the JWT from the Authorization header
// 2. Validates the token signature and expiration
// 3. Attaches user information to the request context
// 4. Rejects unauthorized requests
//
// WHY IS THIS IMPORTANT?
// - Protects sensitive API endpoints
// - Centralizes authentication logic
// - Provides user context to handlers
//
// EXPRESS.JS EQUIVALENT:
//   const authMiddleware = async (req, res, next) => {
//     const token = req.headers.authorization?.split(' ')[1];
//     if (!token) return res.status(401).json({ error: 'Unauthorized' });
//
//     try {
//       const decoded = jwt.verify(token, process.env.JWT_SECRET);
//       req.user = decoded;
//       next();
//     } catch (err) {
//       return res.status(401).json({ error: 'Invalid token' });
//     }
//   };
//
// =============================================================================

package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// =============================================================================
// CONSTANTS
// =============================================================================

const (
	// AuthUserKey is the context key for the authenticated user
	AuthUserKey = "user"

	// AuthorizationHeader is the header name for the JWT token
	AuthorizationHeader = "Authorization"

	// BearerPrefix is the prefix for Bearer tokens
	BearerPrefix = "Bearer "
)

// =============================================================================
// CLAIMS STRUCT
// =============================================================================
// Claims represents the JWT payload. This is what we decode from the token.
//
// EXPRESS.JS EQUIVALENT:
//   const decoded = jwt.verify(token, secret);
//   // decoded = { userId: '...', email: '...', exp: ... }
// =============================================================================

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

// =============================================================================
// AUTH MIDDLEWARE CONFIG
// =============================================================================

type AuthConfig struct {
	JWTSecret string
	// Skip authentication for these paths
	SkipPaths []string
}

// =============================================================================
// AUTH MIDDLEWARE
// =============================================================================
// Auth creates a JWT authentication middleware.
//
// Usage in router:
//   app.Use(middleware.Auth(middleware.AuthConfig{
//     JWTSecret: cfg.JWT.Secret,
//     SkipPaths: []string{"/health", "/api/v1/auth/login"},
//   }))
// =============================================================================

func Auth(config AuthConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if this path should skip auth
		path := c.Path()
		for _, skipPath := range config.SkipPaths {
			if strings.HasPrefix(path, skipPath) {
				return c.Next()
			}
		}

		// Get the Authorization header
		// Express.js equivalent: req.headers.authorization
		authHeader := c.Get(AuthorizationHeader)

		// Check if header exists and has Bearer prefix
		if authHeader == "" {
			return unauthorized(c, "Missing authorization header")
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			return unauthorized(c, "Invalid authorization format")
		}

		// Extract the token
		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)

		// Parse and validate the token
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// Verify the signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(config.JWTSecret), nil
		})

		if err != nil {
			return unauthorized(c, "Invalid token")
		}

		if !token.Valid {
			return unauthorized(c, "Token is not valid")
		}

		// Check if token is expired
		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
			return unauthorized(c, "Token has expired")
		}

		// Store user claims in context
		// Express.js equivalent: req.user = decoded
		c.Locals(AuthUserKey, claims)

		return c.Next()
	}
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// GetUserFromContext retrieves the authenticated user from the request context
// Use this in handlers to access user information
//
// Usage:
//
//	claims := middleware.GetUserFromContext(c)
//	userID := claims.UserID
func GetUserFromContext(c *fiber.Ctx) *Claims {
	user, ok := c.Locals(AuthUserKey).(*Claims)
	if !ok {
		return nil
	}
	return user
}

// GetUserID is a convenience function to get just the user ID
func GetUserID(c *fiber.Ctx) uuid.UUID {
	claims := GetUserFromContext(c)
	if claims == nil {
		return uuid.Nil
	}
	return claims.UserID
}

// unauthorized returns a 401 Unauthorized response
func unauthorized(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "UNAUTHORIZED",
			"message": message,
		},
	})
}

// =============================================================================
// OPTIONAL AUTH MIDDLEWARE
// =============================================================================
// OptionalAuth is like Auth but doesn't reject unauthenticated requests.
// Useful for endpoints that work differently for authenticated users.
//
// Example: A public workspace can be viewed by anyone, but shows extra
// info to the owner.
// =============================================================================

func OptionalAuth(config AuthConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get(AuthorizationHeader)

		// If no header, continue without user context
		if authHeader == "" || !strings.HasPrefix(authHeader, BearerPrefix) {
			return c.Next()
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(config.JWTSecret), nil
		})

		// If token is valid, store user in context
		if err == nil && token.Valid {
			c.Locals(AuthUserKey, claims)
		}

		return c.Next()
	}
}

// =============================================================================
// TOKEN VALIDATION HELPER
// =============================================================================
// ValidateTokenAndGetUserID validates a JWT token string and returns the user ID.
// Useful for WebSocket authentication where token is passed as query parameter.
//
// Usage:
//
//	userID, err := middleware.ValidateTokenAndGetUserID(token, jwtSecret)
//	if err != nil {
//	    // Invalid token
//	}
// =============================================================================

func ValidateTokenAndGetUserID(tokenString, jwtSecret string) (uuid.UUID, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	if !token.Valid {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Token is not valid")
	}

	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Token has expired")
	}

	return claims.UserID, nil
}

// =============================================================================
// ROLE-BASED AUTHORIZATION
// =============================================================================
// RequireRole checks if the authenticated user has the required role.
// Use after Auth middleware.
//
// Usage:
//   // Only admins can access this route
//   adminRoutes.Use(middleware.RequireRole("admin"))
// =============================================================================

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetUserFromContext(c)
		if claims == nil {
			return unauthorized(c, "Authentication required")
		}

		// Check if user's role is in the allowed roles
		for _, role := range roles {
			if claims.Role == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "FORBIDDEN",
				"message": "You don't have permission to access this resource",
			},
		})
	}
}
