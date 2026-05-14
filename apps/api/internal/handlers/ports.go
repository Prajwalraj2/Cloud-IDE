// =============================================================================
// Package: handlers
// File: ports.go
// =============================================================================
//
// PURPOSE:
// This handler manages port detection endpoints.
// It allows the frontend to discover which ports have running services.
//
// ENDPOINTS:
// GET /api/v1/workspaces/:id/ports - Detect listening ports in workspace
//
// =============================================================================

package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/internal/middleware"
	"github.com/devopsee/api/internal/services"
	"github.com/devopsee/api/pkg/response"
)

// =============================================================================
// PORT HANDLER
// =============================================================================

type PortHandler struct {
	portService services.PortService
	cfg         *config.Config
}

// NewPortHandler creates a new port handler
func NewPortHandler(portService services.PortService, cfg *config.Config) *PortHandler {
	return &PortHandler{
		portService: portService,
		cfg:         cfg,
	}
}

// =============================================================================
// ROUTE REGISTRATION
// =============================================================================

// RegisterRoutes registers port-related routes
func (h *PortHandler) RegisterRoutes(router fiber.Router) {
	// All port routes require authentication
	ports := router.Group("/workspaces/:id/ports", middleware.Auth(middleware.AuthConfig{
		JWTSecret: h.cfg.JWT.Secret,
	}))

	// GET /api/v1/workspaces/:id/ports - Detect listening ports
	ports.Get("/", h.DetectPorts)
}

// =============================================================================
// HANDLERS
// =============================================================================

// DetectPorts handles GET /api/v1/workspaces/:id/ports
// @Summary Detect listening ports in workspace
// @Description Scans the workspace container for ports with running services
// @Tags Ports
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} response.Response{data=[]services.PortInfo}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /workspaces/{id}/ports [get]
func (h *PortHandler) DetectPorts(c *fiber.Ctx) error {
	// Get user ID from context (set by JWT middleware)
	userID := middleware.GetUserID(c)

	// Parse workspace ID
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Detect ports
	ports, err := h.portService.DetectPorts(c.Context(), userID, workspaceID)
	if err != nil {
		return response.HandleError(c, err)
	}

	// Return detected ports
	return response.OK(c, fiber.Map{
		"ports": ports,
		"total": len(ports),
	})
}
