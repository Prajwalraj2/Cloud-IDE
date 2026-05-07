// =============================================================================
// Package: handlers
// File: workspace.go
// =============================================================================
//
// PURPOSE:
// This handler manages all workspace-related HTTP endpoints:
// - GET    /api/v1/workspaces          - List user's workspaces
// - POST   /api/v1/workspaces          - Create a new workspace
// - GET    /api/v1/workspaces/:id      - Get workspace details
// - PATCH  /api/v1/workspaces/:id      - Update workspace settings
// - DELETE /api/v1/workspaces/:id      - Delete a workspace
// - POST   /api/v1/workspaces/:id/start - Start a workspace
// - POST   /api/v1/workspaces/:id/stop  - Stop a workspace
//
// =============================================================================

package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/middleware"
	"github.com/devopsee/api/internal/services"
	"github.com/devopsee/api/pkg/response"
	"github.com/devopsee/api/pkg/validator"
)

// =============================================================================
// REQUEST TYPES
// =============================================================================

// CreateWorkspaceRequest represents the create workspace request body
type CreateWorkspaceRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=50"`
	Description  string `json:"description" validate:"omitempty,max=500"`
	Template     string `json:"template" validate:"required,oneof=nodejs python go rust java react"`
	SourceType   string `json:"source_type" validate:"required,oneof=template github"`
	SourceURL    string `json:"source_url" validate:"omitempty,url"`
	SourceBranch string `json:"source_branch" validate:"omitempty,max=100"`
}

// UpdateWorkspaceRequest represents the update workspace request body
type UpdateWorkspaceRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=50"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

// =============================================================================
// WORKSPACE HANDLER STRUCT
// =============================================================================

type WorkspaceHandler struct {
	workspaceService services.WorkspaceService
	cfg              *config.Config
}

// NewWorkspaceHandler creates a new workspace handler
func NewWorkspaceHandler(workspaceService services.WorkspaceService, cfg *config.Config) *WorkspaceHandler {
	return &WorkspaceHandler{
		workspaceService: workspaceService,
		cfg:              cfg,
	}
}

// =============================================================================
// ROUTE REGISTRATION
// =============================================================================

func (h *WorkspaceHandler) RegisterRoutes(r fiber.Router) {
	// All workspace routes require authentication
	workspaces := r.Group("/workspaces", middleware.Auth(middleware.AuthConfig{
		JWTSecret: h.cfg.JWT.Secret,
	}))

	workspaces.Get("/", h.List)
	workspaces.Post("/", h.Create)
	workspaces.Get("/:id", h.Get)
	workspaces.Patch("/:id", h.Update)
	workspaces.Delete("/:id", h.Delete)
	workspaces.Post("/:id/start", h.Start)
	workspaces.Post("/:id/stop", h.Stop)
}

// =============================================================================
// LIST WORKSPACES
// =============================================================================

// List godoc
// @Summary      List workspaces
// @Description  Get all workspaces for the authenticated user
// @Tags         workspaces
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Page size" default(20) maximum(100)
// @Success      200 {object} response.Response "Workspaces list"
// @Failure      401 {object} response.Response "Unauthorized"
// @Router       /workspaces [get]
func (h *WorkspaceHandler) List(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse pagination params
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

	// Get workspaces
	result, err := h.workspaceService.List(c.Context(), userID, page, pageSize)
	if err != nil {
		return response.HandleError(c, err)
	}

	// Convert to response format
	workspacesResponse := make([]interface{}, len(result.Workspaces))
	for i, w := range result.Workspaces {
		workspacesResponse[i] = w.ToResponse()
	}

	return response.Success(c, "Workspaces retrieved", fiber.Map{
		"workspaces":  workspacesResponse,
		"total":       result.Total,
		"page":        result.Page,
		"page_size":   result.PageSize,
		"total_pages": result.TotalPages,
	})
}

// =============================================================================
// CREATE WORKSPACE
// =============================================================================

// Create godoc
// @Summary      Create workspace
// @Description  Create a new workspace for the authenticated user
// @Tags         workspaces
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body CreateWorkspaceRequest true "Workspace details"
// @Success      201 {object} response.Response "Workspace created"
// @Failure      400 {object} response.Response "Validation error"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      403 {object} response.Response "Workspace limit reached"
// @Router       /workspaces [post]
func (h *WorkspaceHandler) Create(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse request body
	var req CreateWorkspaceRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Create workspace
	workspace, err := h.workspaceService.Create(c.Context(), userID, &services.CreateWorkspaceRequest{
		Name:         req.Name,
		Description:  req.Description,
		Template:     req.Template,
		SourceType:   req.SourceType,
		SourceURL:    req.SourceURL,
		SourceBranch: req.SourceBranch,
	})
	if err != nil {
		return response.HandleError(c, err)
	}

	return response.CreatedWithMessage(c, "Workspace created successfully", workspace.ToResponse())
}

// =============================================================================
// GET WORKSPACE
// =============================================================================

// Get godoc
// @Summary      Get workspace
// @Description  Get details of a specific workspace
// @Tags         workspaces
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Workspace ID"
// @Success      200 {object} response.Response "Workspace details"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      404 {object} response.Response "Workspace not found"
// @Router       /workspaces/{id} [get]
func (h *WorkspaceHandler) Get(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Get workspace
	workspace, err := h.workspaceService.GetByID(c.Context(), userID, workspaceID)
	if err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Workspace retrieved", workspace.ToResponse())
}

// =============================================================================
// UPDATE WORKSPACE
// =============================================================================

// Update godoc
// @Summary      Update workspace
// @Description  Update workspace settings
// @Tags         workspaces
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Workspace ID"
// @Param        request body UpdateWorkspaceRequest true "Update details"
// @Success      200 {object} response.Response "Workspace updated"
// @Failure      400 {object} response.Response "Validation error"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      404 {object} response.Response "Workspace not found"
// @Router       /workspaces/{id} [patch]
func (h *WorkspaceHandler) Update(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Parse request body
	var req UpdateWorkspaceRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if errors := validator.ValidateStruct(&req); errors != nil {
		return response.ValidationError(c, "Validation failed", errors)
	}

	// Update workspace
	workspace, err := h.workspaceService.Update(c.Context(), userID, workspaceID, &services.UpdateWorkspaceRequest{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Workspace updated successfully", workspace.ToResponse())
}

// =============================================================================
// DELETE WORKSPACE
// =============================================================================

// Delete godoc
// @Summary      Delete workspace
// @Description  Delete a workspace (must be stopped first)
// @Tags         workspaces
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Workspace ID"
// @Success      200 {object} response.Response "Workspace deleted"
// @Failure      400 {object} response.Response "Cannot delete running workspace"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      404 {object} response.Response "Workspace not found"
// @Router       /workspaces/{id} [delete]
func (h *WorkspaceHandler) Delete(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Delete workspace
	if err := h.workspaceService.Delete(c.Context(), userID, workspaceID); err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Workspace deleted successfully", nil)
}

// =============================================================================
// START WORKSPACE
// =============================================================================

// Start godoc
// @Summary      Start workspace
// @Description  Start a stopped workspace
// @Tags         workspaces
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Workspace ID"
// @Success      200 {object} response.Response "Workspace started"
// @Failure      400 {object} response.Response "Workspace cannot be started"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      404 {object} response.Response "Workspace not found"
// @Router       /workspaces/{id}/start [post]
func (h *WorkspaceHandler) Start(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Start workspace
	workspace, err := h.workspaceService.Start(c.Context(), userID, workspaceID)
	if err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Workspace started successfully", workspace.ToResponse())
}

// =============================================================================
// STOP WORKSPACE
// =============================================================================

// Stop godoc
// @Summary      Stop workspace
// @Description  Stop a running workspace
// @Tags         workspaces
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Workspace ID"
// @Success      200 {object} response.Response "Workspace stopped"
// @Failure      400 {object} response.Response "Workspace cannot be stopped"
// @Failure      401 {object} response.Response "Unauthorized"
// @Failure      404 {object} response.Response "Workspace not found"
// @Router       /workspaces/{id}/stop [post]
func (h *WorkspaceHandler) Stop(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Stop workspace
	workspace, err := h.workspaceService.Stop(c.Context(), userID, workspaceID)
	if err != nil {
		return response.HandleError(c, err)
	}

	return response.Success(c, "Workspace stopped successfully", workspace.ToResponse())
}
