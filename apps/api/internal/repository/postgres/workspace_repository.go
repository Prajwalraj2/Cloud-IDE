// =============================================================================
// Package: postgres
// File: workspace_repository.go
// =============================================================================
//
// PURPOSE:
// This file implements the Workspace Repository - the database layer for
// workspace operations. It provides CRUD operations for workspaces.
//
// WHY IS THIS IMPORTANT?
// - Separates database logic from business logic (Clean Architecture)
// - Makes it easy to test services with mock repositories
// - Centralizes all workspace database queries
// - Provides consistent error handling
//
// =============================================================================

package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/models"
	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// WORKSPACE REPOSITORY INTERFACE
// =============================================================================

type WorkspaceRepository interface {
	// Create adds a new workspace to the database
	Create(ctx context.Context, workspace *models.Workspace) error

	// FindByID retrieves a workspace by its UUID
	FindByID(ctx context.Context, id uuid.UUID) (*models.Workspace, error)

	// FindByIDAndUserID retrieves a workspace by ID only if owned by user
	FindByIDAndUserID(ctx context.Context, id, userID uuid.UUID) (*models.Workspace, error)

	// ListByUserID retrieves all workspaces for a user with pagination
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Workspace, error)

	// CountByUserID counts workspaces for a user
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)

	// Update updates an existing workspace
	Update(ctx context.Context, workspace *models.Workspace) error

	// UpdateStatus updates only the workspace status
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error

	// UpdateKubernetesInfo updates pod info after deployment
	UpdateKubernetesInfo(ctx context.Context, id uuid.UUID, podName, podIP, ingressURL string) error

	// UpdateLastAccessed updates the last_accessed_at timestamp
	UpdateLastAccessed(ctx context.Context, id uuid.UUID) error

	// Delete soft-deletes a workspace
	Delete(ctx context.Context, id uuid.UUID) error

	// ListByStatus retrieves workspaces by status (for admin/operator)
	ListByStatus(ctx context.Context, status string, limit, offset int) ([]models.Workspace, error)
}

// =============================================================================
// WORKSPACE REPOSITORY IMPLEMENTATION
// =============================================================================

type workspaceRepository struct {
	db *DB
}

// NewWorkspaceRepository creates a new WorkspaceRepository instance
func NewWorkspaceRepository(db *DB) WorkspaceRepository {
	return &workspaceRepository{db: db}
}

// =============================================================================
// CREATE
// =============================================================================

func (r *workspaceRepository) Create(ctx context.Context, workspace *models.Workspace) error {
	query := `
		INSERT INTO workspaces (
			id, user_id, name, description, source_type, source_url, source_branch,
			template, docker_image, env_vars, cpu_limit, memory_limit, storage_limit,
			status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		)
	`

	// Set defaults if not provided
	if workspace.ID == uuid.Nil {
		workspace.ID = uuid.New()
	}
	if workspace.Status == "" {
		workspace.Status = models.WorkspaceStatusStopped
	}
	if workspace.Template == "" {
		workspace.Template = "nodejs"
	}
	if workspace.CPULimit == "" {
		workspace.CPULimit = "1000m"
	}
	if workspace.MemoryLimit == "" {
		workspace.MemoryLimit = "1Gi"
	}
	if workspace.StorageLimit == "" {
		workspace.StorageLimit = "5Gi"
	}
	if workspace.SourceBranch == "" {
		workspace.SourceBranch = "main"
	}

	now := time.Now()
	workspace.CreatedAt = now
	workspace.UpdatedAt = now

	_, err := r.db.Pool.Exec(ctx, query,
		workspace.ID,
		workspace.UserID,
		workspace.Name,
		workspace.Description,
		workspace.SourceType,
		nullString(workspace.SourceURL),
		workspace.SourceBranch,
		workspace.Template,
		nullString(workspace.DockerImage),
		nullString(workspace.EnvironmentVars),
		workspace.CPULimit,
		workspace.MemoryLimit,
		workspace.StorageLimit,
		workspace.Status,
		workspace.CreatedAt,
		workspace.UpdatedAt,
	)

	if err != nil {
		logger.Error("Failed to create workspace",
			zap.Error(err),
			zap.String("name", workspace.Name),
			zap.String("user_id", workspace.UserID.String()),
		)
		return apperrors.Internal("Failed to create workspace").WithError(err)
	}

	logger.Info("Workspace created successfully",
		zap.String("workspace_id", workspace.ID.String()),
		zap.String("name", workspace.Name),
		zap.String("user_id", workspace.UserID.String()),
	)

	return nil
}

// =============================================================================
// FIND BY ID
// =============================================================================

func (r *workspaceRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Workspace, error) {
	query := `
		SELECT id, user_id, name, description, source_type, 
			   COALESCE(source_url, ''), COALESCE(source_branch, 'main'),
			   template, COALESCE(docker_image, ''), COALESCE(env_vars, ''),
			   cpu_limit, memory_limit, storage_limit, status,
			   COALESCE(pod_name, ''), COALESCE(pod_ip, ''), COALESCE(ingress_url, ''),
			   created_at, updated_at, last_accessed_at
		FROM workspaces
		WHERE id = $1 AND deleted_at IS NULL
	`

	workspace := &models.Workspace{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&workspace.ID,
		&workspace.UserID,
		&workspace.Name,
		&workspace.Description,
		&workspace.SourceType,
		&workspace.SourceURL,
		&workspace.SourceBranch,
		&workspace.Template,
		&workspace.DockerImage,
		&workspace.EnvironmentVars,
		&workspace.CPULimit,
		&workspace.MemoryLimit,
		&workspace.StorageLimit,
		&workspace.Status,
		&workspace.PodName,
		&workspace.PodIP,
		&workspace.IngressURL,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
		&workspace.LastAccessedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("Workspace not found")
		}
		logger.Error("Failed to find workspace by ID",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
		)
		return nil, apperrors.Internal("Failed to find workspace").WithError(err)
	}

	return workspace, nil
}

// =============================================================================
// FIND BY ID AND USER ID (Ownership check)
// =============================================================================

func (r *workspaceRepository) FindByIDAndUserID(ctx context.Context, id, userID uuid.UUID) (*models.Workspace, error) {
	query := `
		SELECT id, user_id, name, description, source_type, 
			   COALESCE(source_url, ''), COALESCE(source_branch, 'main'),
			   template, COALESCE(docker_image, ''), COALESCE(env_vars, ''),
			   cpu_limit, memory_limit, storage_limit, status,
			   COALESCE(pod_name, ''), COALESCE(pod_ip, ''), COALESCE(ingress_url, ''),
			   created_at, updated_at, last_accessed_at
		FROM workspaces
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	workspace := &models.Workspace{}
	err := r.db.Pool.QueryRow(ctx, query, id, userID).Scan(
		&workspace.ID,
		&workspace.UserID,
		&workspace.Name,
		&workspace.Description,
		&workspace.SourceType,
		&workspace.SourceURL,
		&workspace.SourceBranch,
		&workspace.Template,
		&workspace.DockerImage,
		&workspace.EnvironmentVars,
		&workspace.CPULimit,
		&workspace.MemoryLimit,
		&workspace.StorageLimit,
		&workspace.Status,
		&workspace.PodName,
		&workspace.PodIP,
		&workspace.IngressURL,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
		&workspace.LastAccessedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("Workspace not found")
		}
		logger.Error("Failed to find workspace",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, apperrors.Internal("Failed to find workspace").WithError(err)
	}

	return workspace, nil
}

// =============================================================================
// LIST BY USER ID
// =============================================================================

func (r *workspaceRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Workspace, error) {
	query := `
		SELECT id, user_id, name, description, source_type, 
			   COALESCE(source_url, ''), COALESCE(source_branch, 'main'),
			   template, COALESCE(docker_image, ''), COALESCE(env_vars, ''),
			   cpu_limit, memory_limit, storage_limit, status,
			   COALESCE(pod_name, ''), COALESCE(pod_ip, ''), COALESCE(ingress_url, ''),
			   created_at, updated_at, last_accessed_at
		FROM workspaces
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY updated_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		logger.Error("Failed to list workspaces",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, apperrors.Internal("Failed to list workspaces").WithError(err)
	}
	defer rows.Close()

	var workspaces []models.Workspace
	for rows.Next() {
		var w models.Workspace
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Name,
			&w.Description,
			&w.SourceType,
			&w.SourceURL,
			&w.SourceBranch,
			&w.Template,
			&w.DockerImage,
			&w.EnvironmentVars,
			&w.CPULimit,
			&w.MemoryLimit,
			&w.StorageLimit,
			&w.Status,
			&w.PodName,
			&w.PodIP,
			&w.IngressURL,
			&w.CreatedAt,
			&w.UpdatedAt,
			&w.LastAccessedAt,
		)
		if err != nil {
			logger.Error("Failed to scan workspace row", zap.Error(err))
			return nil, apperrors.Internal("Failed to scan workspace data").WithError(err)
		}
		workspaces = append(workspaces, w)
	}

	if err := rows.Err(); err != nil {
		logger.Error("Error iterating workspace rows", zap.Error(err))
		return nil, apperrors.Internal("Error processing workspace data").WithError(err)
	}

	return workspaces, nil
}

// =============================================================================
// COUNT BY USER ID
// =============================================================================

func (r *workspaceRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM workspaces WHERE user_id = $1 AND deleted_at IS NULL`

	var count int
	err := r.db.Pool.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		logger.Error("Failed to count workspaces",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return 0, apperrors.Internal("Failed to count workspaces").WithError(err)
	}

	return count, nil
}

// =============================================================================
// UPDATE
// =============================================================================

func (r *workspaceRepository) Update(ctx context.Context, workspace *models.Workspace) error {
	query := `
		UPDATE workspaces
		SET name = $1, description = $2, updated_at = $3
		WHERE id = $4 AND deleted_at IS NULL
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query,
		workspace.Name,
		workspace.Description,
		time.Now(),
		workspace.ID,
	)

	if err != nil {
		logger.Error("Failed to update workspace",
			zap.Error(err),
			zap.String("workspace_id", workspace.ID.String()),
		)
		return apperrors.Internal("Failed to update workspace").WithError(err)
	}

	if cmdTag.RowsAffected() == 0 {
		return apperrors.NotFound("Workspace not found")
	}

	logger.Info("Workspace updated successfully",
		zap.String("workspace_id", workspace.ID.String()),
	)

	return nil
}

// =============================================================================
// UPDATE STATUS
// =============================================================================

func (r *workspaceRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `
		UPDATE workspaces
		SET status = $1, updated_at = $2
		WHERE id = $3 AND deleted_at IS NULL
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		logger.Error("Failed to update workspace status",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
			zap.String("status", status),
		)
		return apperrors.Internal("Failed to update workspace status").WithError(err)
	}

	if cmdTag.RowsAffected() == 0 {
		return apperrors.NotFound("Workspace not found")
	}

	logger.Info("Workspace status updated",
		zap.String("workspace_id", id.String()),
		zap.String("status", status),
	)

	return nil
}

// =============================================================================
// UPDATE KUBERNETES INFO
// =============================================================================

func (r *workspaceRepository) UpdateKubernetesInfo(ctx context.Context, id uuid.UUID, podName, podIP, ingressURL string) error {
	query := `
		UPDATE workspaces
		SET pod_name = $1, pod_ip = $2, ingress_url = $3, updated_at = $4
		WHERE id = $5 AND deleted_at IS NULL
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query, podName, podIP, ingressURL, time.Now(), id)
	if err != nil {
		logger.Error("Failed to update workspace Kubernetes info",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
		)
		return apperrors.Internal("Failed to update workspace Kubernetes info").WithError(err)
	}

	if cmdTag.RowsAffected() == 0 {
		return apperrors.NotFound("Workspace not found")
	}

	return nil
}

// =============================================================================
// UPDATE LAST ACCESSED
// =============================================================================

func (r *workspaceRepository) UpdateLastAccessed(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE workspaces
		SET last_accessed_at = $1, updated_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, time.Now(), id)
	if err != nil {
		logger.Error("Failed to update workspace last accessed",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
		)
		return apperrors.Internal("Failed to update workspace last accessed").WithError(err)
	}

	return nil
}

// =============================================================================
// DELETE (Soft Delete)
// =============================================================================

func (r *workspaceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE workspaces
		SET deleted_at = $1, updated_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query, time.Now(), id)
	if err != nil {
		logger.Error("Failed to delete workspace",
			zap.Error(err),
			zap.String("workspace_id", id.String()),
		)
		return apperrors.Internal("Failed to delete workspace").WithError(err)
	}

	if cmdTag.RowsAffected() == 0 {
		return apperrors.NotFound("Workspace not found")
	}

	logger.Info("Workspace deleted (soft delete)",
		zap.String("workspace_id", id.String()),
	)

	return nil
}

// =============================================================================
// LIST BY STATUS (Admin/Operator use)
// =============================================================================

func (r *workspaceRepository) ListByStatus(ctx context.Context, status string, limit, offset int) ([]models.Workspace, error) {
	query := `
		SELECT id, user_id, name, description, source_type, 
			   COALESCE(source_url, ''), COALESCE(source_branch, 'main'),
			   template, COALESCE(docker_image, ''), COALESCE(env_vars, ''),
			   cpu_limit, memory_limit, storage_limit, status,
			   COALESCE(pod_name, ''), COALESCE(pod_ip, ''), COALESCE(ingress_url, ''),
			   created_at, updated_at, last_accessed_at
		FROM workspaces
		WHERE status = $1 AND deleted_at IS NULL
		ORDER BY updated_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, status, limit, offset)
	if err != nil {
		logger.Error("Failed to list workspaces by status",
			zap.Error(err),
			zap.String("status", status),
		)
		return nil, apperrors.Internal("Failed to list workspaces").WithError(err)
	}
	defer rows.Close()

	var workspaces []models.Workspace
	for rows.Next() {
		var w models.Workspace
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Name,
			&w.Description,
			&w.SourceType,
			&w.SourceURL,
			&w.SourceBranch,
			&w.Template,
			&w.DockerImage,
			&w.EnvironmentVars,
			&w.CPULimit,
			&w.MemoryLimit,
			&w.StorageLimit,
			&w.Status,
			&w.PodName,
			&w.PodIP,
			&w.IngressURL,
			&w.CreatedAt,
			&w.UpdatedAt,
			&w.LastAccessedAt,
		)
		if err != nil {
			logger.Error("Failed to scan workspace row", zap.Error(err))
			return nil, apperrors.Internal("Failed to scan workspace data").WithError(err)
		}
		workspaces = append(workspaces, w)
	}

	return workspaces, nil
}


