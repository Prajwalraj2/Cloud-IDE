// =============================================================================
// Package: models
// File: user.go
// =============================================================================
//
// PURPOSE:
// This file defines the User model - the data structure representing a user
// in our system. It includes the database schema, validation rules, and
// related types for API requests/responses.
//
// WHY IS THIS IMPORTANT?
// - Defines the shape of user data in the database
// - Provides type safety for user operations
// - Contains validation rules for user input
// - Separates internal data from API exposure (security)
//
// EXPRESS.JS EQUIVALENT:
// In Express with Sequelize or Mongoose:
//
//   const User = sequelize.define('User', {
//     id: { type: DataTypes.UUID, primaryKey: true },
//     email: { type: DataTypes.STRING, unique: true, allowNull: false },
//     password_hash: { type: DataTypes.STRING, allowNull: false },
//     // ... more fields
//   });
//
// In Go with GORM, we use struct tags to define the schema.
//
// =============================================================================

package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// =============================================================================
// USER MODEL
// =============================================================================
// User represents a user in the system. This struct is used by GORM to:
// 1. Create the database table (auto-migration)
// 2. Map database rows to Go objects
// 3. Validate and manipulate user data
//
// IMPORTANT NOTES:
// - PasswordHash is never exposed in JSON (json:"-")
// - Sensitive fields are excluded from API responses
// - Use UserResponse for API output
// =============================================================================

type User struct {
	// -------------------------------------------------------------------------
	// PRIMARY KEY
	// -------------------------------------------------------------------------
	// UUID is better than auto-increment for:
	// - Distributed systems (no conflicts)
	// - Security (can't guess next ID)
	// - API design (not exposing record counts)
	//
	// Express.js equivalent: { type: DataTypes.UUID, defaultValue: DataTypes.UUIDV4 }

	ID uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`

	// -------------------------------------------------------------------------
	// AUTHENTICATION FIELDS
	// -------------------------------------------------------------------------

	// Email is the user's login identifier (unique)
	// Express.js equivalent: { type: DataTypes.STRING, unique: true }
	Email string `json:"email" gorm:"uniqueIndex;not null"`

	// PasswordHash stores the bcrypt hash of the password
	// NEVER store plain text passwords!
	// json:"-" means this field is NEVER included in JSON output
	PasswordHash string `json:"-" gorm:"column:password_hash;not null"`

	// -------------------------------------------------------------------------
	// PROFILE FIELDS
	// -------------------------------------------------------------------------

	// Name is the user's display name
	Name string `json:"name" gorm:"not null"`

	// AvatarURL is the URL to the user's profile picture
	AvatarURL string `json:"avatar_url,omitempty" gorm:"column:avatar_url"`

	// -------------------------------------------------------------------------
	// OAUTH FIELDS
	// -------------------------------------------------------------------------
	// For social login (GitHub, Google, etc.)

	// GitHubID stores the GitHub user ID for OAuth
	GitHubID string `json:"-" gorm:"column:github_id;uniqueIndex"`

	// GoogleID stores the Google user ID for OAuth
	GoogleID string `json:"-" gorm:"column:google_id;uniqueIndex"`

	// -------------------------------------------------------------------------
	// PLAN & BILLING
	// -------------------------------------------------------------------------

	// Plan is the user's subscription plan (free, pro, team, enterprise)
	Plan string `json:"plan" gorm:"default:'free'"`

	// PlanExpiresAt is when the current plan expires (null for free plan)
	PlanExpiresAt *time.Time `json:"plan_expires_at,omitempty" gorm:"column:plan_expires_at"`

	// -------------------------------------------------------------------------
	// ROLE & STATUS FIELDS
	// -------------------------------------------------------------------------

	// Role is the user's role (user, admin, moderator)
	Role string `json:"role" gorm:"default:'user'"`

	// Status is the account status (active, inactive, suspended, pending)
	Status string `json:"status" gorm:"default:'active'"`

	// EmailVerified indicates if the user has verified their email
	EmailVerified bool `json:"email_verified" gorm:"column:email_verified;default:false"`

	// IsActive indicates if the account is active (not suspended)
	IsActive bool `json:"is_active" gorm:"column:is_active;default:true"`

	// -------------------------------------------------------------------------
	// TIMESTAMPS
	// -------------------------------------------------------------------------
	// GORM automatically manages these fields
	// Express.js equivalent: { timestamps: true } in Sequelize

	// CreatedAt is when the user was created
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	// UpdatedAt is when the user was last updated
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// LastLoginAt is when the user last logged in
	LastLoginAt *time.Time `json:"last_login_at,omitempty" gorm:"column:last_login_at"`

	// -------------------------------------------------------------------------
	// RELATIONSHIPS
	// -------------------------------------------------------------------------
	// GORM uses these to set up foreign key relationships
	// Express.js equivalent: User.hasMany(Workspace)

	// Workspaces are the user's cloud development environments
	Workspaces []Workspace `json:"workspaces,omitempty" gorm:"foreignKey:UserID"`
}

// =============================================================================
// GORM HOOKS
// =============================================================================
// Hooks are functions that run before/after database operations.
// Express.js equivalent: Sequelize hooks or Mongoose middleware
// =============================================================================

// BeforeCreate runs before inserting a new user into the database
// Ensures the user has a UUID if not already set
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// =============================================================================
// TABLE NAME
// =============================================================================
// By default, GORM would name the table "users" (pluralized struct name).
// This function explicitly sets it for clarity.
// =============================================================================

func (User) TableName() string {
	return "users"
}

// =============================================================================
// API REQUEST/RESPONSE TYPES
// =============================================================================
// These types are used for API input/output. They're separate from the
// database model to:
// 1. Only accept specific fields from clients
// 2. Only expose appropriate fields to clients
// 3. Add validation rules for input
//
// EXPRESS.JS EQUIVALENT:
//   // Request validation with express-validator
//   body('email').isEmail()
//   body('password').isLength({ min: 8 })
// =============================================================================

// CreateUserRequest is the expected format for user registration
// Includes validation tags for request validation
type CreateUserRequest struct {
	// Email must be a valid email address
	Email string `json:"email" validate:"required,email"`

	// Password must be at least 8 characters
	Password string `json:"password" validate:"required,min=8,max=100"`

	// ConfirmPassword must match Password
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`

	// Name must be 2-100 characters
	Name string `json:"name" validate:"required,min=2,max=100"`
}

// LoginRequest is the expected format for user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UpdateUserRequest is the expected format for updating user profile
type UpdateUserRequest struct {
	Name      string `json:"name" validate:"omitempty,min=2,max=100"`
	AvatarURL string `json:"avatar_url" validate:"omitempty,url"`
}

// ChangePasswordRequest is for changing the user's password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=100"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

// UserResponse is what we send to clients (excludes sensitive fields)
// Use this instead of User when returning data to the frontend
type UserResponse struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	Name          string     `json:"name"`
	AvatarURL     string     `json:"avatar_url,omitempty"`
	Role          string     `json:"role"`
	Plan          string     `json:"plan"`
	EmailVerified bool       `json:"email_verified"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
}

// =============================================================================
// MODEL METHODS
// =============================================================================
// These methods convert between internal and external representations.
// =============================================================================

// ToResponse converts a User to a UserResponse (for API output)
// Excludes sensitive fields like password hash
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:            u.ID,
		Email:         u.Email,
		Name:          u.Name,
		AvatarURL:     u.AvatarURL,
		Role:          u.Role,
		Plan:          u.Plan,
		EmailVerified: u.EmailVerified,
		CreatedAt:     u.CreatedAt,
		LastLoginAt:   u.LastLoginAt,
	}
}

// IsPro returns true if the user has an active Pro plan
func (u *User) IsPro() bool {
	if u.Plan != "pro" && u.Plan != "team" && u.Plan != "enterprise" {
		return false
	}
	// Check if plan has expired
	if u.PlanExpiresAt != nil && u.PlanExpiresAt.Before(time.Now()) {
		return false
	}
	return true
}
