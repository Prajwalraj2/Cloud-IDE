// =============================================================================
// Package: postgres
// File: user_repository.go
// =============================================================================
//
// PURPOSE:
// This file implements the User Repository - the database layer for user
// operations. It provides CRUD operations for users with proper error handling.
//
// WHY IS THIS IMPORTANT?
// - Separates database logic from business logic (Clean Architecture)
// - Makes it easy to test services with mock repositories
// - Centralizes all user database queries
// - Provides consistent error handling
//
// EXPRESS.JS EQUIVALENT:
//   // repositories/userRepository.js
//   class UserRepository {
//     async findByEmail(email) {
//       return await User.findOne({ where: { email } });
//     }
//     async create(userData) {
//       return await User.create(userData);
//     }
//   }
//
// =============================================================================

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/models"
	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// USER REPOSITORY INTERFACE
// =============================================================================
// Defining an interface allows us to:
// 1. Mock the repository in tests
// 2. Swap implementations (e.g., different databases)
// 3. Follow Dependency Inversion Principle
// =============================================================================

type UserRepository interface {
	// Create adds a new user to the database
	Create(ctx context.Context, user *models.User) error

	// FindByID retrieves a user by their UUID
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)

	// FindByEmail retrieves a user by their email address
	FindByEmail(ctx context.Context, email string) (*models.User, error)

	// FindByGitHubID retrieves a user by their GitHub OAuth ID
	FindByGitHubID(ctx context.Context, githubID string) (*models.User, error)

	// FindByGoogleID retrieves a user by their Google OAuth ID
	FindByGoogleID(ctx context.Context, googleID string) (*models.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *models.User) error

	// UpdateLastLogin updates the user's last login timestamp
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error

	// Delete soft-deletes a user
	Delete(ctx context.Context, id uuid.UUID) error

	// ExistsByEmail checks if a user with the given email exists
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// =============================================================================
// USER REPOSITORY IMPLEMENTATION
// =============================================================================

type userRepository struct {
	db *DB
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(db *DB) UserRepository {
	return &userRepository{db: db}
}

// =============================================================================
// CREATE
// =============================================================================

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	// Generate UUID if not set
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	query := `
		INSERT INTO users (
			id, email, password_hash, name, avatar_url,
			github_id, google_id, role, status, plan,
			email_verified, is_active, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14
		)
	`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Set defaults
	if user.Role == "" {
		user.Role = "user"
	}
	if user.Status == "" {
		user.Status = "active"
	}
	if user.Plan == "" {
		user.Plan = "free"
	}

	_, err := r.db.Pool.Exec(ctx, query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Name,
		nullString(user.AvatarURL),
		nullString(user.GitHubID),
		nullString(user.GoogleID),
		user.Role,
		user.Status,
		user.Plan,
		user.EmailVerified,
		true, // is_active default
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		// Check for unique constraint violation (duplicate email)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			logger.Warn("Duplicate email registration attempt",
				zap.String("email", user.Email),
			)
			return apperrors.Conflict("Email already registered")
		}
		logger.Error("Failed to create user",
			zap.Error(err),
			zap.String("email", user.Email),
		)
		return apperrors.Internal("Failed to create user").WithError(err)
	}

	logger.Info("User created successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return nil
}

// =============================================================================
// FIND BY ID
// =============================================================================

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	// Use COALESCE to handle NULL values for nullable string fields
	query := `
		SELECT id, email, password_hash, name, 
			   COALESCE(avatar_url, ''), COALESCE(github_id, ''), COALESCE(google_id, ''),
			   COALESCE(role, 'user'), COALESCE(status, 'active'), COALESCE(plan, 'free'),
			   plan_expires_at, COALESCE(email_verified, false), COALESCE(is_active, true),
			   created_at, updated_at, last_login_at
		FROM users
		WHERE id = $1 AND is_active = true
	`

	user := &models.User{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.AvatarURL,
		&user.GitHubID,
		&user.GoogleID,
		&user.Role,
		&user.Status,
		&user.Plan,
		&user.PlanExpiresAt,
		&user.EmailVerified,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		logger.Error("Failed to find user by ID",
			zap.Error(err),
			zap.String("user_id", id.String()),
		)
		return nil, apperrors.Internal("Failed to find user").WithError(err)
	}

	return user, nil
}

// =============================================================================
// FIND BY EMAIL
// =============================================================================

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	// Use COALESCE to handle NULL values for nullable string fields
	query := `
		SELECT id, email, password_hash, name, 
			   COALESCE(avatar_url, ''), COALESCE(github_id, ''), COALESCE(google_id, ''),
			   COALESCE(role, 'user'), COALESCE(status, 'active'), COALESCE(plan, 'free'),
			   plan_expires_at, COALESCE(email_verified, false), COALESCE(is_active, true),
			   created_at, updated_at, last_login_at
		FROM users
		WHERE email = $1 AND is_active = true
	`

	user := &models.User{}
	err := r.db.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.AvatarURL,
		&user.GitHubID,
		&user.GoogleID,
		&user.Role,
		&user.Status,
		&user.Plan,
		&user.PlanExpiresAt,
		&user.EmailVerified,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		logger.Error("Failed to find user by email",
			zap.Error(err),
			zap.String("email", email),
		)
		return nil, apperrors.Internal("Failed to find user").WithError(err)
	}

	return user, nil
}

// =============================================================================
// FIND BY OAUTH IDs
// =============================================================================

func (r *userRepository) FindByGitHubID(ctx context.Context, githubID string) (*models.User, error) {
	// Use COALESCE to handle NULL values for nullable string fields
	query := `
		SELECT id, email, password_hash, name, 
			   COALESCE(avatar_url, ''), COALESCE(github_id, ''), COALESCE(google_id, ''),
			   COALESCE(role, 'user'), COALESCE(status, 'active'), COALESCE(plan, 'free'),
			   plan_expires_at, COALESCE(email_verified, false), COALESCE(is_active, true),
			   created_at, updated_at, last_login_at
		FROM users
		WHERE github_id = $1 AND is_active = true
	`

	user := &models.User{}
	err := r.db.Pool.QueryRow(ctx, query, githubID).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.AvatarURL,
		&user.GitHubID,
		&user.GoogleID,
		&user.Role,
		&user.Status,
		&user.Plan,
		&user.PlanExpiresAt,
		&user.EmailVerified,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.Internal("Failed to find user").WithError(err)
	}

	return user, nil
}

func (r *userRepository) FindByGoogleID(ctx context.Context, googleID string) (*models.User, error) {
	// Use COALESCE to handle NULL values for nullable string fields
	query := `
		SELECT id, email, password_hash, name, 
			   COALESCE(avatar_url, ''), COALESCE(github_id, ''), COALESCE(google_id, ''),
			   COALESCE(role, 'user'), COALESCE(status, 'active'), COALESCE(plan, 'free'),
			   plan_expires_at, COALESCE(email_verified, false), COALESCE(is_active, true),
			   created_at, updated_at, last_login_at
		FROM users
		WHERE google_id = $1 AND is_active = true
	`

	user := &models.User{}
	err := r.db.Pool.QueryRow(ctx, query, googleID).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.AvatarURL,
		&user.GitHubID,
		&user.GoogleID,
		&user.Role,
		&user.Status,
		&user.Plan,
		&user.PlanExpiresAt,
		&user.EmailVerified,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("User not found")
		}
		return nil, apperrors.Internal("Failed to find user").WithError(err)
	}

	return user, nil
}

// =============================================================================
// UPDATE
// =============================================================================

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users SET
			name = $2,
			avatar_url = $3,
			role = $4,
			status = $5,
			plan = $6,
			plan_expires_at = $7,
			email_verified = $8,
			updated_at = $9
		WHERE id = $1 AND is_active = true
	`

	user.UpdatedAt = time.Now()

	result, err := r.db.Pool.Exec(ctx, query,
		user.ID,
		user.Name,
		nullString(user.AvatarURL),
		user.Role,
		user.Status,
		user.Plan,
		user.PlanExpiresAt,
		user.EmailVerified,
		user.UpdatedAt,
	)

	if err != nil {
		logger.Error("Failed to update user",
			zap.Error(err),
			zap.String("user_id", user.ID.String()),
		)
		return apperrors.Internal("Failed to update user").WithError(err)
	}

	if result.RowsAffected() == 0 {
		return apperrors.NotFound("User not found")
	}

	return nil
}

// =============================================================================
// UPDATE LAST LOGIN
// =============================================================================

func (r *userRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE users SET
			last_login_at = $2,
			updated_at = $2
		WHERE id = $1 AND is_active = true
	`

	now := time.Now()
	result, err := r.db.Pool.Exec(ctx, query, id, now)

	if err != nil {
		logger.Error("Failed to update last login",
			zap.Error(err),
			zap.String("user_id", id.String()),
		)
		return apperrors.Internal("Failed to update last login").WithError(err)
	}

	if result.RowsAffected() == 0 {
		return apperrors.NotFound("User not found")
	}

	return nil
}

// =============================================================================
// DELETE (Soft Delete)
// =============================================================================

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE users SET
			is_active = false,
			status = 'deleted',
			updated_at = $2
		WHERE id = $1 AND is_active = true
	`

	result, err := r.db.Pool.Exec(ctx, query, id, time.Now())

	if err != nil {
		logger.Error("Failed to delete user",
			zap.Error(err),
			zap.String("user_id", id.String()),
		)
		return apperrors.Internal("Failed to delete user").WithError(err)
	}

	if result.RowsAffected() == 0 {
		return apperrors.NotFound("User not found")
	}

	logger.Info("User deleted (soft)",
		zap.String("user_id", id.String()),
	)

	return nil
}

// =============================================================================
// EXISTS BY EMAIL
// =============================================================================

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.Pool.QueryRow(ctx, query, email).Scan(&exists)

	if err != nil {
		logger.Error("Failed to check email existence",
			zap.Error(err),
			zap.String("email", email),
		)
		return false, apperrors.Internal("Failed to check email").WithError(err)
	}

	return exists, nil
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// nullString converts empty string to nil for nullable database columns
func nullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
