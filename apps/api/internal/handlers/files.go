// =============================================================================
// Package: handlers
// File: files.go
// =============================================================================
//
// PURPOSE:
// HTTP handlers for file operations inside workspace containers.
//
// ENDPOINTS:
// - GET    /workspaces/:id/files       - List directory
// - GET    /workspaces/:id/files/*     - Read file content
// - PUT    /workspaces/:id/files/*     - Write/create file
// - DELETE /workspaces/:id/files/*     - Delete file/folder
// - POST   /workspaces/:id/files/mkdir - Create directory
// - POST   /workspaces/:id/files/move  - Move/rename file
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
// FILE HANDLER
// =============================================================================

type FileHandler struct {
	fileService services.FileService
	cfg         *config.Config
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService services.FileService, cfg *config.Config) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		cfg:         cfg,
	}
}

// RegisterRoutes registers file routes
func (h *FileHandler) RegisterRoutes(r fiber.Router) {
	// All file routes require authentication
	files := r.Group("/workspaces/:id/files", middleware.Auth(middleware.AuthConfig{
		JWTSecret: h.cfg.JWT.Secret,
	}))

	// List directory - GET /workspaces/:id/files?path=/src
	files.Get("/", h.ListDirectory)

	// Create directory - POST /workspaces/:id/files/mkdir
	files.Post("/mkdir", h.CreateDirectory)

	// Move/rename file - POST /workspaces/:id/files/move
	files.Post("/move", h.MoveFile)

	// Read file - GET /workspaces/:id/files/*path
	files.Get("/*", h.ReadFile)

	// Write file - PUT /workspaces/:id/files/*path
	files.Put("/*", h.WriteFile)

	// Delete file - DELETE /workspaces/:id/files/*path
	files.Delete("/*", h.DeleteFile)
}

// =============================================================================
// LIST DIRECTORY
// =============================================================================

// ListDirectory lists files and folders in a directory
// @Summary List directory contents
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param path query string false "Directory path (default: /home/coder/workspace)"
// @Success 200 {object} response.Response{data=[]services.FileInfo}
// @Router /workspaces/{id}/files [get]
func (h *FileHandler) ListDirectory(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Get path from query (default to workspace root)
	path := c.Query("path", "/home/coder/workspace")

	// List directory
	files, err := h.fileService.ListDirectory(c.Context(), userID, workspaceID, path)
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"path":  path,
		"files": files,
	})
}

// =============================================================================
// READ FILE
// =============================================================================

// ReadFile reads the content of a file
// @Summary Read file content
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param path path string true "File path"
// @Success 200 {object} response.Response{data=services.FileContent}
// @Router /workspaces/{id}/files/{path} [get]
func (h *FileHandler) ReadFile(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Get file path from wildcard param
	path := c.Params("*")
	if path == "" {
		return response.BadRequest(c, "File path is required")
	}

	// Read file
	content, err := h.fileService.ReadFile(c.Context(), userID, workspaceID, "/"+path)
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, content)
}

// =============================================================================
// WRITE FILE
// =============================================================================

// WriteFile creates or updates a file
// @Summary Write file content
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param path path string true "File path"
// @Param content body string true "File content"
// @Success 200 {object} response.Response
// @Router /workspaces/{id}/files/{path} [put]
func (h *FileHandler) WriteFile(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Get file path from wildcard param
	path := c.Params("*")
	if path == "" {
		return response.BadRequest(c, "File path is required")
	}

	// Get content from body
	// Try JSON format first
	var jsonBody struct {
		Content string `json:"content"`
	}

	var content []byte
	if err := c.BodyParser(&jsonBody); err == nil && jsonBody.Content != "" {
		content = []byte(jsonBody.Content)
	} else {
		// Use raw body
		content = c.Body()
	}

	// Write file
	if err := h.fileService.WriteFile(c.Context(), userID, workspaceID, "/"+path, content); err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"message": "File saved successfully",
		"path":    "/" + path,
	})
}

// =============================================================================
// DELETE FILE
// =============================================================================

// DeleteFile deletes a file or folder
// @Summary Delete file or folder
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param path path string true "File path"
// @Success 200 {object} response.Response
// @Router /workspaces/{id}/files/{path} [delete]
func (h *FileHandler) DeleteFile(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Get file path from wildcard param
	path := c.Params("*")
	if path == "" {
		return response.BadRequest(c, "File path is required")
	}

	// Delete file
	if err := h.fileService.DeleteFile(c.Context(), userID, workspaceID, "/"+path); err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"message": "Deleted successfully",
		"path":    "/" + path,
	})
}

// =============================================================================
// CREATE DIRECTORY
// =============================================================================

// CreateDirectoryRequest is the request body for creating a directory
type CreateDirectoryRequest struct {
	Path string `json:"path"`
}

// CreateDirectory creates a new directory
// @Summary Create directory
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param body body CreateDirectoryRequest true "Directory path"
// @Success 200 {object} response.Response
// @Router /workspaces/{id}/files/mkdir [post]
func (h *FileHandler) CreateDirectory(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Parse request body
	var req CreateDirectoryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Path == "" {
		return response.BadRequest(c, "Path is required")
	}

	// Create directory
	if err := h.fileService.CreateDirectory(c.Context(), userID, workspaceID, req.Path); err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"message": "Directory created successfully",
		"path":    req.Path,
	})
}

// =============================================================================
// MOVE FILE
// =============================================================================

// MoveFileRequest is the request body for moving a file
type MoveFileRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// MoveFile moves or renames a file/folder
// @Summary Move or rename file
// @Tags Files
// @Param id path string true "Workspace ID"
// @Param body body MoveFileRequest true "From and To paths"
// @Success 200 {object} response.Response
// @Router /workspaces/{id}/files/move [post]
func (h *FileHandler) MoveFile(c *fiber.Ctx) error {
	// Get user ID from context
	userID := middleware.GetUserID(c)
	if userID == uuid.Nil {
		return response.Unauthorized(c, "Not authenticated")
	}

	// Get workspace ID from params
	workspaceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid workspace ID")
	}

	// Parse request body
	var req MoveFileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.From == "" || req.To == "" {
		return response.BadRequest(c, "Both 'from' and 'to' paths are required")
	}

	// Move file
	if err := h.fileService.MoveFile(c.Context(), userID, workspaceID, req.From, req.To); err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"message": "Moved successfully",
		"from":    req.From,
		"to":      req.To,
	})
}
