// =============================================================================
// Package: services
// File: workspace.go
// =============================================================================
//
// PURPOSE:
// This service handles all workspace-related business logic:
// 1. Workspace CRUD operations
// 2. Workspace lifecycle management (start, stop, hibernate)
// 3. Resource limit enforcement
// 4. Integration with Kubernetes (via Workspace Manager)
//
// WHY IS THIS IMPORTANT?
// - Centralizes workspace business logic
// - Enforces plan limits (free users get X workspaces, pro gets Y)
// - Manages workspace state transitions
// - Prepares for Kubernetes integration
//
// =============================================================================

package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/models"
	"github.com/devopsee/api/internal/repository/postgres"
	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// WORKSPACE SERVICE INTERFACE
// =============================================================================

type WorkspaceService interface {
	// Create creates a new workspace
	Create(ctx context.Context, userID uuid.UUID, req *CreateWorkspaceRequest) (*models.Workspace, error)

	// GetByID retrieves a workspace by ID (with ownership check)
	GetByID(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error)

	// List retrieves all workspaces for a user
	List(ctx context.Context, userID uuid.UUID, page, pageSize int) (*WorkspaceListResponse, error)

	// Update updates workspace settings
	Update(ctx context.Context, userID, workspaceID uuid.UUID, req *UpdateWorkspaceRequest) (*models.Workspace, error)

	// Delete soft-deletes a workspace
	Delete(ctx context.Context, userID, workspaceID uuid.UUID) error

	// Start starts a workspace (provisions Kubernetes resources)
	Start(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error)

	// Stop stops a workspace (releases compute, keeps storage)
	Stop(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error)
}

// =============================================================================
// REQUEST/RESPONSE TYPES
// =============================================================================

type CreateWorkspaceRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Template     string `json:"template"`
	SourceType   string `json:"source_type"`
	SourceURL    string `json:"source_url"`
	SourceBranch string `json:"source_branch"`
}

type UpdateWorkspaceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type WorkspaceListResponse struct {
	Workspaces []models.Workspace `json:"workspaces"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

// =============================================================================
// PLAN LIMITS
// =============================================================================

type PlanLimits struct {
	MaxWorkspaces int
	MaxCPU        string
	MaxMemory     string
	MaxStorage    string
}

var planLimits = map[string]PlanLimits{
	"free": {
		MaxWorkspaces: 3,
		MaxCPU:        "500m",
		MaxMemory:     "512Mi",
		MaxStorage:    "2Gi",
	},
	"pro": {
		MaxWorkspaces: 10,
		MaxCPU:        "2000m",
		MaxMemory:     "4Gi",
		MaxStorage:    "20Gi",
	},
	"team": {
		MaxWorkspaces: 50,
		MaxCPU:        "4000m",
		MaxMemory:     "8Gi",
		MaxStorage:    "50Gi",
	},
	"enterprise": {
		MaxWorkspaces: -1, // Unlimited
		MaxCPU:        "8000m",
		MaxMemory:     "16Gi",
		MaxStorage:    "100Gi",
	},
}

// =============================================================================
// WORKSPACE SERVICE IMPLEMENTATION
// =============================================================================

type workspaceService struct {
	cfg           *config.Config
	workspaceRepo postgres.WorkspaceRepository
	userRepo      postgres.UserRepository
	// TODO: Add Kubernetes client for actual workspace provisioning
	// k8sClient kubernetes.Interface
}

// NewWorkspaceService creates a new workspace service
func NewWorkspaceService(
	cfg *config.Config,
	workspaceRepo postgres.WorkspaceRepository,
	userRepo postgres.UserRepository,
) WorkspaceService {
	return &workspaceService{
		cfg:           cfg,
		workspaceRepo: workspaceRepo,
		userRepo:      userRepo,
	}
}

// =============================================================================
// CREATE WORKSPACE
// =============================================================================

func (s *workspaceService) Create(ctx context.Context, userID uuid.UUID, req *CreateWorkspaceRequest) (*models.Workspace, error) {
	// Get user to check plan limits
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, apperrors.Internal("Failed to get user").WithError(err)
	}

	// Check workspace count limit
	limits := s.getPlanLimits(user.Plan)
	if limits.MaxWorkspaces > 0 {
		count, err := s.workspaceRepo.CountByUserID(ctx, userID)
		if err != nil {
			return nil, apperrors.Internal("Failed to count workspaces").WithError(err)
		}
		if count >= limits.MaxWorkspaces {
			return nil, apperrors.Forbidden("Workspace limit reached. Upgrade your plan to create more workspaces.")
		}
	}

	// Create workspace with plan-appropriate limits
	workspace := &models.Workspace{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         req.Name,
		Description:  req.Description,
		Template:     req.Template,
		SourceType:   req.SourceType,
		SourceURL:    req.SourceURL,
		SourceBranch: req.SourceBranch,
		Status:       models.WorkspaceStatusStopped,
		CPULimit:     limits.MaxCPU,
		MemoryLimit:  limits.MaxMemory,
		StorageLimit: limits.MaxStorage,
	}

	// Set defaults
	if workspace.SourceBranch == "" {
		workspace.SourceBranch = "main"
	}
	if workspace.Template == "" {
		workspace.Template = "nodejs"
	}

	// Save to database
	if err := s.workspaceRepo.Create(ctx, workspace); err != nil {
		return nil, err
	}

	logger.Info("Workspace created",
		zap.String("workspace_id", workspace.ID.String()),
		zap.String("user_id", userID.String()),
		zap.String("name", workspace.Name),
		zap.String("template", workspace.Template),
	)

	return workspace, nil
}

// =============================================================================
// GET WORKSPACE BY ID
// =============================================================================

func (s *workspaceService) GetByID(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error) {
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	// Update last accessed time (async, don't block response)
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.workspaceRepo.UpdateLastAccessed(bgCtx, workspaceID)
	}()

	return workspace, nil
}

// =============================================================================
// LIST WORKSPACES
// =============================================================================

func (s *workspaceService) List(ctx context.Context, userID uuid.UUID, page, pageSize int) (*WorkspaceListResponse, error) {
	// Validate pagination
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	// Get workspaces
	workspaces, err := s.workspaceRepo.ListByUserID(ctx, userID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	// Get total count
	total, err := s.workspaceRepo.CountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := total / pageSize
	if total%pageSize > 0 {
		totalPages++
	}

	return &WorkspaceListResponse{
		Workspaces: workspaces,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// =============================================================================
// UPDATE WORKSPACE
// =============================================================================

func (s *workspaceService) Update(ctx context.Context, userID, workspaceID uuid.UUID, req *UpdateWorkspaceRequest) (*models.Workspace, error) {
	// Get workspace (with ownership check)
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		workspace.Name = req.Name
	}
	if req.Description != "" {
		workspace.Description = req.Description
	}

	// Save changes
	if err := s.workspaceRepo.Update(ctx, workspace); err != nil {
		return nil, err
	}

	logger.Info("Workspace updated",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("user_id", userID.String()),
	)

	return workspace, nil
}

// =============================================================================
// DELETE WORKSPACE
// =============================================================================

func (s *workspaceService) Delete(ctx context.Context, userID, workspaceID uuid.UUID) error {
	// Get workspace (with ownership check)
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return err
	}

	// Can't delete a running workspace - must stop first
	if workspace.Status == models.WorkspaceStatusRunning {
		return apperrors.BadRequest("Cannot delete a running workspace. Stop it first.")
	}

	// TODO: Clean up Kubernetes resources if any exist
	// s.k8sClient.DeleteWorkspace(ctx, workspace)

	// Soft delete in database
	if err := s.workspaceRepo.Delete(ctx, workspaceID); err != nil {
		return err
	}

	logger.Info("Workspace deleted",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("user_id", userID.String()),
	)

	return nil
}

// =============================================================================
// START WORKSPACE
// =============================================================================

func (s *workspaceService) Start(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error) {
	// Get workspace (with ownership check)
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	// Check if workspace can be started
	if !workspace.CanStart() {
		return nil, apperrors.BadRequest("Workspace cannot be started in its current state: " + workspace.Status)
	}

	// Update status to "creating" (provisioning)
	if err := s.workspaceRepo.UpdateStatus(ctx, workspaceID, models.WorkspaceStatusCreating); err != nil {
		return nil, err
	}

	// TODO: Actually provision the workspace in Kubernetes
	// This would be an async operation in production:
	// 1. Create PersistentVolumeClaim for storage
	// 2. Create Pod with code-server
	// 3. Create Service and Ingress
	// 4. Wait for pod to be ready
	// 5. Update status to "running" and set ingress URL

	// For now, simulate instant provisioning
	// In production, a background worker would do this
	ingressURL := "https://" + workspace.ID.String()[:8] + ".workspaces.devopsee.com"

	// Update with mock Kubernetes info
	if err := s.workspaceRepo.UpdateKubernetesInfo(ctx, workspaceID,
		"workspace-"+workspace.ID.String()[:8], // podName
		"10.0.0.100",                            // podIP (mock)
		ingressURL,                              // ingressURL
	); err != nil {
		return nil, err
	}

	// Update status to running
	if err := s.workspaceRepo.UpdateStatus(ctx, workspaceID, models.WorkspaceStatusRunning); err != nil {
		return nil, err
	}

	logger.Info("Workspace started",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("user_id", userID.String()),
		zap.String("ingress_url", ingressURL),
	)

	// Fetch updated workspace
	return s.workspaceRepo.FindByID(ctx, workspaceID)
}

// =============================================================================
// STOP WORKSPACE
// =============================================================================

func (s *workspaceService) Stop(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error) {
	// Get workspace (with ownership check)
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	// Check if workspace can be stopped
	if !workspace.CanStop() {
		return nil, apperrors.BadRequest("Workspace cannot be stopped in its current state: " + workspace.Status)
	}

	// TODO: Actually stop the workspace in Kubernetes
	// 1. Delete the Pod (keeps PVC for storage)
	// 2. Delete the Service
	// 3. Update Ingress to show "stopped" page

	// Update status to stopped
	if err := s.workspaceRepo.UpdateStatus(ctx, workspaceID, models.WorkspaceStatusStopped); err != nil {
		return nil, err
	}

	// Clear Kubernetes info
	if err := s.workspaceRepo.UpdateKubernetesInfo(ctx, workspaceID, "", "", ""); err != nil {
		return nil, err
	}

	logger.Info("Workspace stopped",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("user_id", userID.String()),
	)

	// Fetch updated workspace
	return s.workspaceRepo.FindByID(ctx, workspaceID)
}

// =============================================================================
// HELPER METHODS
// =============================================================================

func (s *workspaceService) getPlanLimits(plan string) PlanLimits {
	if limits, ok := planLimits[plan]; ok {
		return limits
	}
	return planLimits["free"] // Default to free plan
}


