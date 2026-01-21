// =============================================================================
// Package: services
// File: auth.go
// =============================================================================
//
// PURPOSE:
// This service handles all authentication-related business logic:
// 1. User registration (create account, hash password)
// 2. User login (verify credentials, generate tokens)
// 3. Token management (generate, validate, refresh)
// 4. Password management (hash, verify)
//
// WHY IS THIS IMPORTANT?
// - Centralizes auth logic (not scattered across handlers)
// - Makes testing easier (can mock the service)
// - Separates business logic from HTTP handling
//
// EXPRESS.JS EQUIVALENT:
//   // services/authService.js
//   const bcrypt = require('bcrypt');
//   const jwt = require('jsonwebtoken');
//
//   exports.register = async (email, password) => { ... };
//   exports.login = async (email, password) => { ... };
//   exports.generateToken = (user) => { ... };
//
// =============================================================================

package services

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/middleware"
	"github.com/devopsee/api/internal/models"
	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/internal/repository/redis"
	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// AUTH SERVICE INTERFACE
// =============================================================================
// Interface defines what the auth service can do. This makes it easy to:
// 1. Mock for testing
// 2. Swap implementations
// 3. Document the API
// =============================================================================

type AuthService interface {
	// User registration
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	// User login
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	// Token refresh
	RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error)
	// Logout (invalidate tokens)
	Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error
	// Get current user by ID
	GetCurrentUser(ctx context.Context, userID uuid.UUID) (*models.User, error)
	// Validate token
	ValidateToken(token string) (*middleware.Claims, error)
}

// =============================================================================
// REQUEST/RESPONSE TYPES
// =============================================================================
// These types define the input and output of service methods.
// They're separate from HTTP request/response types for flexibility.
// =============================================================================

type RegisterRequest struct {
	Email    string
	Password string
	Name     string
}

type LoginRequest struct {
	Email    string
	Password string
}

type AuthResponse struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

// =============================================================================
// AUTH SERVICE IMPLEMENTATION
// =============================================================================

type authService struct {
	cfg      *config.Config
	userRepo postgres.UserRepository
	redis    *redis.Client
}

// NewAuthService creates a new auth service with dependencies
func NewAuthService(cfg *config.Config, userRepo postgres.UserRepository, rdb *redis.Client) AuthService {
	return &authService{
		cfg:      cfg,
		userRepo: userRepo,
		redis:    rdb,
	}
}

// =============================================================================
// REGISTRATION
// =============================================================================

func (s *authService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	// Check if email already exists in database
	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		logger.Error("Failed to check email existence", zap.Error(err))
		return nil, apperrors.Internal("Failed to check email")
	}
	if exists {
		return nil, apperrors.Conflict("Email already registered")
	}

	// Hash the password
	hashedPassword, err := s.hashPassword(req.Password)
	if err != nil {
		logger.Error("Failed to hash password", zap.Error(err))
		return nil, apperrors.Internal("Failed to hash password")
	}

	// Create user model
	user := &models.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Name:         req.Name,
		Role:         "user",
		Status:       "active",
		Plan:         "free",
		IsActive:     true,
	}

	// Save user to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		// The repository already handles duplicate email errors
		return nil, err
	}

	logger.Info("User registered successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	// Generate tokens
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWT.AccessTokenExpiry),
	}, nil
}

// =============================================================================
// LOGIN
// =============================================================================

func (s *authService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		// Don't reveal whether email exists or not (security)
		logger.Warn("Login attempt for non-existent email",
			zap.String("email", req.Email),
		)
		return nil, apperrors.Unauthorized("Invalid email or password")
	}

	// Verify password
	if err := s.verifyPassword(user.PasswordHash, req.Password); err != nil {
		logger.Warn("Invalid password attempt",
			zap.String("email", req.Email),
		)
		return nil, apperrors.Unauthorized("Invalid email or password")
	}

	// Check if user is active
	if user.Status != "active" || !user.IsActive {
		logger.Warn("Login attempt for inactive account",
			zap.String("email", req.Email),
			zap.String("status", user.Status),
		)
		return nil, apperrors.Forbidden("Account is not active")
	}

	// Update last login timestamp
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		// Log but don't fail the login
		logger.Error("Failed to update last login",
			zap.Error(err),
			zap.String("user_id", user.ID.String()),
		)
	}

	// Generate tokens
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	logger.Info("User logged in successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	// Store refresh token in Redis for validation and revocation
	refreshTokenKey := fmt.Sprintf("refresh:%s:%s", user.ID.String(), refreshToken)
	if err := s.redis.Set(ctx, refreshTokenKey, user.ID.String(), s.cfg.JWT.RefreshTokenExpiry); err != nil {
		logger.Error("Failed to store refresh token in Redis", zap.Error(err))
		// Don't fail login, just log the error
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWT.AccessTokenExpiry),
	}, nil
}

// =============================================================================
// TOKEN REFRESH
// =============================================================================

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	// Validate the refresh token
	claims, err := s.ValidateToken(refreshToken)
	if err != nil {
		return nil, apperrors.Unauthorized("Invalid refresh token")
	}

	// Check if refresh token is in Redis (not revoked)
	refreshTokenKey := fmt.Sprintf("refresh:%s:%s", claims.UserID.String(), refreshToken)
	exists, err := s.redis.Exists(ctx, refreshTokenKey)
	if err != nil {
		logger.Error("Failed to check refresh token in Redis", zap.Error(err))
	}
	if !exists {
		return nil, apperrors.Unauthorized("Refresh token has been revoked")
	}

	// Fetch user from database to ensure they still exist and are active
	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		logger.Warn("Token refresh for non-existent user",
			zap.String("user_id", claims.UserID.String()),
		)
		return nil, apperrors.Unauthorized("User not found")
	}

	// Check if user is still active
	if user.Status != "active" || !user.IsActive {
		return nil, apperrors.Forbidden("Account is not active")
	}

	// Generate new tokens
	newAccessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	// Invalidate old refresh token and store new one (token rotation)
	if err := s.redis.Delete(ctx, refreshTokenKey); err != nil {
		logger.Error("Failed to delete old refresh token", zap.Error(err))
	}
	newRefreshTokenKey := fmt.Sprintf("refresh:%s:%s", user.ID.String(), newRefreshToken)
	if err := s.redis.Set(ctx, newRefreshTokenKey, user.ID.String(), s.cfg.JWT.RefreshTokenExpiry); err != nil {
		logger.Error("Failed to store new refresh token", zap.Error(err))
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWT.AccessTokenExpiry),
	}, nil
}

// =============================================================================
// LOGOUT
// =============================================================================

func (s *authService) Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	// Invalidate the specific refresh token
	if refreshToken != "" {
		refreshTokenKey := fmt.Sprintf("refresh:%s:%s", userID.String(), refreshToken)
		if err := s.redis.Delete(ctx, refreshTokenKey); err != nil {
			logger.Error("Failed to delete refresh token", zap.Error(err))
			// Don't fail logout, just log the error
		}
	}

	logger.Info("User logged out",
		zap.String("user_id", userID.String()),
	)

	return nil
}

// =============================================================================
// GET CURRENT USER
// =============================================================================

func (s *authService) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		logger.Warn("Failed to get current user",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, apperrors.NotFound("User not found")
	}

	return user, nil
}

// =============================================================================
// TOKEN VALIDATION
// =============================================================================

func (s *authService) ValidateToken(tokenString string) (*middleware.Claims, error) {
	claims := &middleware.Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperrors.Unauthorized("Invalid token signing method")
		}
		return []byte(s.cfg.JWT.Secret), nil
	})

	if err != nil {
		return nil, apperrors.Unauthorized("Invalid token")
	}

	if !token.Valid {
		return nil, apperrors.Unauthorized("Token is not valid")
	}

	return claims, nil
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// hashPassword creates a bcrypt hash of the password
// EXPRESS.JS EQUIVALENT:
//
//	const hash = await bcrypt.hash(password, 10);
func (s *authService) hashPassword(password string) (string, error) {
	// Cost of 12 is a good balance between security and performance
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

// verifyPassword compares a password with a hash
// EXPRESS.JS EQUIVALENT:
//
//	const match = await bcrypt.compare(password, hash);
func (s *authService) verifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// generateAccessToken creates a short-lived JWT for API authentication
func (s *authService) generateAccessToken(user *models.User) (string, error) {
	claims := middleware.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.JWT.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "devopsee-api",
			Subject:   user.ID.String(),
			ID:        uuid.New().String(), // Unique token ID (JTI)
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWT.Secret))
}

// generateRefreshToken creates a long-lived JWT for token refresh
func (s *authService) generateRefreshToken(user *models.User) (string, error) {
	claims := middleware.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.JWT.RefreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "devopsee-api",
			Subject:   user.ID.String(),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWT.Secret))
}
