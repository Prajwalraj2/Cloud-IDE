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
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/kubernetes"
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
	k8sManager    *kubernetes.WorkspaceManager // Kubernetes workspace manager
}

// NewWorkspaceService creates a new workspace service
func NewWorkspaceService(
	cfg *config.Config,
	workspaceRepo postgres.WorkspaceRepository,
	userRepo postgres.UserRepository,
	k8sManager *kubernetes.WorkspaceManager,
) WorkspaceService {
	return &workspaceService{
		cfg:           cfg,
		workspaceRepo: workspaceRepo,
		userRepo:      userRepo,
		k8sManager:    k8sManager,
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

	// Validate template
	if req.Template != "" && !kubernetes.IsValidTemplate(req.Template) {
		return nil, apperrors.BadRequest(fmt.Sprintf("Invalid template. Valid options: %v", kubernetes.ValidTemplates()))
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
		Status:       models.WorkspaceStatusCreating, // Start as creating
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

	// Save to database first
	if err := s.workspaceRepo.Create(ctx, workspace); err != nil {
		return nil, err
	}

	// Create workspace in Kubernetes
	if s.k8sManager != nil {
		k8sWorkspace, err := s.k8sManager.CreateWorkspace(ctx, &kubernetes.CreateWorkspaceParams{
			Name:      workspace.ID.String()[:8] + "-" + workspace.Name, // Use short ID + name
			Template:  workspace.Template,
			UserID:    userID.String(),
			GitURL:    workspace.SourceURL,
			GitBranch: workspace.SourceBranch,
			CPU:       workspace.CPULimit,
			Memory:    workspace.MemoryLimit,
		})
		if err != nil {
			// Log error but don't fail - workspace is created in DB
			logger.Error("Failed to create workspace in Kubernetes",
				zap.String("workspace_id", workspace.ID.String()),
				zap.Error(err))
			// Update status to error
			_ = s.workspaceRepo.UpdateStatus(ctx, workspace.ID, models.WorkspaceStatusError)
			workspace.Status = models.WorkspaceStatusError
		} else {
			// Update workspace with K8s info
			workspace.PodName = k8sWorkspace.Name
			workspace.Status = models.WorkspaceStatusCreating

			logger.Info("Workspace CR created in Kubernetes",
				zap.String("workspace_id", workspace.ID.String()),
				zap.String("k8s_name", k8sWorkspace.Name))
		}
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

	// Clean up Kubernetes resources if any exist
	if s.k8sManager != nil && workspace.PodName != "" {
		if err := s.k8sManager.DeleteWorkspace(ctx, workspace.PodName); err != nil {
			logger.Warn("Failed to delete workspace from Kubernetes",
				zap.String("workspace_id", workspaceID.String()),
				zap.Error(err))
			// Continue anyway - clean up DB record
		}
	}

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

	// If we have a Kubernetes manager, poll for workspace status
	if s.k8sManager != nil && workspace.PodName != "" {
		// Wait for workspace to be ready (with 60 second timeout)
		k8sWorkspace, err := s.k8sManager.WaitForWorkspaceReady(ctx, workspace.PodName, 60*time.Second)
		if err != nil {
			logger.Error("Workspace failed to start",
				zap.String("workspace_id", workspaceID.String()),
				zap.Error(err))
			_ = s.workspaceRepo.UpdateStatus(ctx, workspaceID, models.WorkspaceStatusError)
			return nil, apperrors.Internal("Workspace failed to start: " + err.Error())
		}

		// Update with real Kubernetes info
		if err := s.workspaceRepo.UpdateKubernetesInfo(ctx, workspaceID,
			k8sWorkspace.Status.PodName,
			k8sWorkspace.Status.PodIP,
			k8sWorkspace.Status.URL,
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
			zap.String("ingress_url", k8sWorkspace.Status.URL),
		)
	} else {
		// Fallback for when K8s manager is not available (dev mode)
		ingressURL := "http://ws-" + workspace.ID.String()[:8] + ".127.0.0.1.nip.io"

		if err := s.workspaceRepo.UpdateKubernetesInfo(ctx, workspaceID,
			"workspace-"+workspace.ID.String()[:8],
			"10.0.0.100",
			ingressURL,
		); err != nil {
			return nil, err
		}

		if err := s.workspaceRepo.UpdateStatus(ctx, workspaceID, models.WorkspaceStatusRunning); err != nil {
			return nil, err
		}

		logger.Info("Workspace started (mock mode)",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("user_id", userID.String()),
		)
	}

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

	// Delete workspace from Kubernetes (operator will clean up Pod/Service/Ingress)
	if s.k8sManager != nil && workspace.PodName != "" {
		if err := s.k8sManager.DeleteWorkspace(ctx, workspace.PodName); err != nil {
			logger.Warn("Failed to delete workspace from Kubernetes",
				zap.String("workspace_id", workspaceID.String()),
				zap.Error(err))
			// Continue anyway - workspace might already be deleted
		}
	}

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
