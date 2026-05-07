// =============================================================================
// Package: models
// File: workspace.go
// =============================================================================
//
// PURPOSE:
// This file defines the Workspace model - representing a user's cloud
// development environment. Each workspace is an isolated container where
// users write and run code.
//
// WHY IS THIS IMPORTANT?
// - Core entity of the Cloud IDE platform
// - Defines workspace configuration and state
// - Links workspaces to users (ownership)
// - Tracks resource usage and limits
//
// =============================================================================

package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// =============================================================================
// WORKSPACE STATUS CONSTANTS
// =============================================================================
// These define the possible states of a workspace.
// Using constants prevents typos and enables IDE autocomplete.
// =============================================================================

const (
	// WorkspaceStatusCreating - Workspace is being provisioned
	WorkspaceStatusCreating = "creating"

	// WorkspaceStatusRunning - Workspace is active and accessible
	WorkspaceStatusRunning = "running"

	// WorkspaceStatusStopping - Workspace is being stopped
	WorkspaceStatusStopping = "stopping"

	// WorkspaceStatusStopped - Workspace is stopped (not consuming compute)
	WorkspaceStatusStopped = "stopped"

	// WorkspaceStatusHibernating - Workspace is being hibernated
	WorkspaceStatusHibernating = "hibernating"

	// WorkspaceStatusHibernated - Workspace is hibernated (only storage cost)
	WorkspaceStatusHibernated = "hibernated"

	// WorkspaceStatusError - Workspace encountered an error
	WorkspaceStatusError = "error"

	// WorkspaceStatusDeleting - Workspace is being deleted
	WorkspaceStatusDeleting = "deleting"
)

// =============================================================================
// WORKSPACE MODEL
// =============================================================================
// Workspace represents a cloud development environment.
// Each workspace runs in its own Kubernetes pod with isolated storage.
// =============================================================================

type Workspace struct {
	// -------------------------------------------------------------------------
	// PRIMARY KEY & OWNERSHIP
	// -------------------------------------------------------------------------

	// ID is the unique identifier for this workspace
	ID uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`

	// UserID links this workspace to its owner
	// Express.js equivalent: { references: { model: 'users', key: 'id' } }
	UserID uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index"`

	// User is the owner (loaded via GORM preload)
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`

	// -------------------------------------------------------------------------
	// BASIC INFO
	// -------------------------------------------------------------------------

	// Name is a human-readable workspace name
	Name string `json:"name" gorm:"not null"`

	// Description is an optional description
	Description string `json:"description,omitempty"`

	// -------------------------------------------------------------------------
	// SOURCE CONFIGURATION
	// -------------------------------------------------------------------------
	// Where the code comes from (template, GitHub, upload)

	// SourceType: "template", "github", "gitlab", "upload"
	SourceType string `json:"source_type" gorm:"column:source_type"`

	// SourceURL: Repository URL (for git sources)
	SourceURL string `json:"source_url,omitempty" gorm:"column:source_url"`

	// SourceBranch: Branch to clone (default: main)
	SourceBranch string `json:"source_branch,omitempty" gorm:"column:source_branch;default:'main'"`

	// -------------------------------------------------------------------------
	// ENVIRONMENT CONFIGURATION
	// -------------------------------------------------------------------------

	// Template: Base template (nodejs, python, go, rust, etc.)
	Template string `json:"template" gorm:"not null;default:'nodejs'"`

	// DockerImage: Custom Docker image (for advanced users)
	DockerImage string `json:"docker_image,omitempty" gorm:"column:docker_image"`

	// EnvironmentVars: Encrypted environment variables (JSON)
	// Stored encrypted in production!
	EnvironmentVars string `json:"-" gorm:"column:env_vars;type:text"`

	// -------------------------------------------------------------------------
	// RESOURCE LIMITS
	// -------------------------------------------------------------------------
	// Kubernetes resource requests and limits

	// CPULimit: Maximum CPU (e.g., "1000m" = 1 core)
	CPULimit string `json:"cpu_limit" gorm:"column:cpu_limit;default:'1000m'"`

	// MemoryLimit: Maximum memory (e.g., "1Gi" = 1 GB)
	MemoryLimit string `json:"memory_limit" gorm:"column:memory_limit;default:'1Gi'"`

	// StorageLimit: Maximum storage (e.g., "5Gi" = 5 GB)
	StorageLimit string `json:"storage_limit" gorm:"column:storage_limit;default:'5Gi'"`

	// -------------------------------------------------------------------------
	// KUBERNETES STATE
	// -------------------------------------------------------------------------
	// Managed by the Workspace Manager operator

	// Status: Current workspace state (creating, running, stopped, etc.)
	Status string `json:"status" gorm:"not null;default:'stopped';index"`

	// PodName: Name of the Kubernetes pod (if running)
	PodName string `json:"-" gorm:"column:pod_name"`

	// PodIP: IP address of the pod (if running)
	PodIP string `json:"-" gorm:"column:pod_ip"`

	// IngressURL: Public URL to access the workspace
	IngressURL string `json:"ingress_url,omitempty" gorm:"column:ingress_url"`

	// -------------------------------------------------------------------------
	// TIMESTAMPS & ACTIVITY
	// -------------------------------------------------------------------------

	// CreatedAt: When the workspace was created
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	// UpdatedAt: When the workspace was last modified
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// LastAccessedAt: When the workspace was last accessed
	// Used for hibernation decisions
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty" gorm:"column:last_accessed_at"`

	// -------------------------------------------------------------------------
	// SOFT DELETE
	// -------------------------------------------------------------------------
	// GORM soft delete - sets DeletedAt instead of actually deleting

	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// =============================================================================
// GORM HOOKS
// =============================================================================

// BeforeCreate runs before inserting a new workspace
func (w *Workspace) BeforeCreate(tx *gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return nil
}

// TableName explicitly sets the table name
func (Workspace) TableName() string {
	return "workspaces"
}

// =============================================================================
// API REQUEST/RESPONSE TYPES
// =============================================================================

// CreateWorkspaceRequest is for creating a new workspace
type CreateWorkspaceRequest struct {
	// Name must be 2-50 characters, alphanumeric and hyphens
	Name string `json:"name" validate:"required,min=2,max=50"`

	// Description is optional
	Description string `json:"description" validate:"omitempty,max=500"`

	// Template: nodejs, python, go, rust, etc.
	Template string `json:"template" validate:"required,oneof=nodejs python go rust"`

	// SourceType: template, github
	SourceType string `json:"source_type" validate:"required,oneof=template github"`

	// SourceURL: Required if source_type is github
	SourceURL string `json:"source_url" validate:"omitempty,url"`

	// SourceBranch: Default is main
	SourceBranch string `json:"source_branch" validate:"omitempty,max=100"`
}

// UpdateWorkspaceRequest is for updating workspace settings
type UpdateWorkspaceRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=50"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

// WorkspaceResponse is what we send to clients
type WorkspaceResponse struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	Description    string     `json:"description,omitempty"`
	Template       string     `json:"template"`
	Status         string     `json:"status"`
	SourceType     string     `json:"source_type"`
	SourceURL      string     `json:"source_url,omitempty"`
	SourceBranch   string     `json:"source_branch,omitempty"`
	IngressURL     string     `json:"ingress_url,omitempty"`
	CPULimit       string     `json:"cpu_limit"`
	MemoryLimit    string     `json:"memory_limit"`
	StorageLimit   string     `json:"storage_limit"`
	CreatedAt      time.Time  `json:"created_at"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

// =============================================================================
// MODEL METHODS
// =============================================================================

// ToResponse converts a Workspace to WorkspaceResponse
func (w *Workspace) ToResponse() *WorkspaceResponse {
	return &WorkspaceResponse{
		ID:             w.ID,
		Name:           w.Name,
		Description:    w.Description,
		Template:       w.Template,
		Status:         w.Status,
		SourceType:     w.SourceType,
		SourceURL:      w.SourceURL,
		SourceBranch:   w.SourceBranch,
		IngressURL:     w.IngressURL,
		CPULimit:       w.CPULimit,
		MemoryLimit:    w.MemoryLimit,
		StorageLimit:   w.StorageLimit,
		CreatedAt:      w.CreatedAt,
		LastAccessedAt: w.LastAccessedAt,
	}
}

// IsRunning returns true if the workspace is running
func (w *Workspace) IsRunning() bool {
	return w.Status == WorkspaceStatusRunning
}

// CanStart returns true if the workspace can be started
func (w *Workspace) CanStart() bool {
	return w.Status == WorkspaceStatusStopped || w.Status == WorkspaceStatusHibernated
}

// CanStop returns true if the workspace can be stopped
func (w *Workspace) CanStop() bool {
	return w.Status == WorkspaceStatusRunning
}
