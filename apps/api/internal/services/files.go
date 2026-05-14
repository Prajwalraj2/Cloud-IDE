// =============================================================================
// Package: services
// File: files.go
// =============================================================================
//
// PURPOSE:
// This service handles file operations inside workspace containers.
// It uses kubectl exec to run commands inside the pods.
//
// OPERATIONS:
// - List directory contents
// - Read file content
// - Write/create files
// - Delete files/folders
// - Create directories
// - Move/rename files
//
// =============================================================================

package services

import (
	"bytes" // This package is used to store the bytes
	"context" // This package is used to store the context
	"fmt" // This package is used to store the format
	"os/exec" // This package is used to execute commands in the workspace pod
	stdpath "path" // This package is used to join paths
	"strconv" // This package is used to convert strings to integers
	"strings" // This package is used to split strings
	"time" // This package is used to store the time

	"github.com/google/uuid" // This package is used to generate UUIDs
	"go.uber.org/zap" // This package is used to store the logger

	"github.com/devopsee/api/internal/models" // This package is used to store the workspace model
	"github.com/devopsee/api/internal/repository/postgres" // This package is used to store the workspace repository
	apperrors "github.com/devopsee/api/pkg/errors" // This package is used to store the errors
	"github.com/devopsee/api/pkg/logger" // This package is used to store the logger
)

// =============================================================================
// FILE SERVICE INTERFACE
// =============================================================================

type FileService interface {
	// ListDirectory lists files and folders in a directory
	ListDirectory(ctx context.Context, userID, workspaceID uuid.UUID, path string) ([]FileInfo, error)

	// ReadFile reads the content of a file
	ReadFile(ctx context.Context, userID, workspaceID uuid.UUID, path string) (*FileContent, error)

	// WriteFile creates or updates a file
	WriteFile(ctx context.Context, userID, workspaceID uuid.UUID, path string, content []byte) error

	// DeleteFile deletes a file or folder
	DeleteFile(ctx context.Context, userID, workspaceID uuid.UUID, path string) error

	// CreateDirectory creates a new directory
	CreateDirectory(ctx context.Context, userID, workspaceID uuid.UUID, path string) error

	// MoveFile moves or renames a file/folder
	MoveFile(ctx context.Context, userID, workspaceID uuid.UUID, from, to string) error

	// GetFileInfo gets information about a single file
	GetFileInfo(ctx context.Context, userID, workspaceID uuid.UUID, path string) (*FileInfo, error)
}

// =============================================================================
// TYPES
// =============================================================================

type FileInfo struct {
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	IsDirectory bool      `json:"is_directory"`
	Size        int64     `json:"size"`
	ModTime     time.Time `json:"mod_time"`
	Permissions string    `json:"permissions"`
}

type FileContent struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"` // "utf-8" or "base64"
	Size     int64  `json:"size"`
}

// =============================================================================
// FILE SERVICE IMPLEMENTATION
// =============================================================================

type fileService struct {
	workspaceRepo postgres.WorkspaceRepository
	namespace     string // Kubernetes namespace for workspaces
}

// NewFileService creates a new file service
func NewFileService(workspaceRepo postgres.WorkspaceRepository) FileService {
	return &fileService{
		workspaceRepo: workspaceRepo,
		namespace:     "devopsee-workspaces", // Default namespace
	}
}

// =============================================================================
// LIST DIRECTORY
// =============================================================================

func (s *fileService) ListDirectory(ctx context.Context, userID, workspaceID uuid.UUID, path string) ([]FileInfo, error) {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return nil, err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	logger.Debug("ListDirectory attempting to list",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("pod_name", workspace.PodName),
		zap.String("path", path))

	// Use simple ls -la command which works in all Linux containers
	output, err := s.execInPod(ctx, workspace.PodName, []string{"ls", "-la", path})
	if err != nil {
		logger.Debug("ListDirectory error",
			zap.String("path", path),
			zap.Error(err))
		// If directory doesn't exist
		if strings.Contains(err.Error(), "No such file") || strings.Contains(err.Error(), "cannot access") {
			return []FileInfo{}, nil
		}
		return nil, apperrors.Internal("Failed to list directory: " + err.Error())
	}

	logger.Debug("ListDirectory raw output",
		zap.String("output", output))

	// Parse ls -la output
	files := []FileInfo{}
	// Handle both Unix (\n) and Windows (\r\n) line endings
	output = strings.ReplaceAll(output, "\r\n", "\n")
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		// Skip empty lines and total line
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "total") {
			continue
		}

		// Parse ls -la output: drwxr-xr-x 2 user group 4096 Jan 1 12:00 filename
		parts := strings.Fields(line)
		if len(parts) < 9 {
			logger.Debug("Skipping line with insufficient parts",
				zap.String("line", line),
				zap.Int("parts_count", len(parts)))
			continue
		}

		// Skip . and ..
		name := strings.Join(parts[8:], " ")
		if name == "." || name == ".." {
			continue
		}

		isDir := parts[0][0] == 'd'
		size, _ := strconv.ParseInt(parts[4], 10, 64)

		// Use forward slashes for path joining (Linux paths)
		filePath := path + "/" + name
		if strings.HasSuffix(path, "/") {
			filePath = path + name
		}

		files = append(files, FileInfo{
			Name:        name,
			Path:        filePath,
			IsDirectory: isDir,
			Size:        size,
			Permissions: parts[0],
		})
	}

	logger.Info("Listed directory",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("path", path),
		zap.Int("file_count", len(files)))

	return files, nil
}

// =============================================================================
// READ FILE
// =============================================================================

func (s *fileService) ReadFile(ctx context.Context, userID, workspaceID uuid.UUID, path string) (*FileContent, error) {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return nil, err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	logger.Debug("ReadFile attempting to read",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("pod_name", workspace.PodName),
		zap.String("path", path))

	// Check if file exists using test -f (more portable than stat)
	_, err = s.execInPod(ctx, workspace.PodName, []string{"test", "-f", path})
	if err != nil {
		logger.Debug("File not found",
			zap.String("path", path),
			zap.Error(err))
		return nil, apperrors.NotFound("File not found: " + path)
	}

	// Get file size using wc -c (more portable)
	sizeOutput, _ := s.execInPod(ctx, workspace.PodName, []string{"wc", "-c", path})
	size, _ := strconv.ParseInt(strings.Fields(sizeOutput)[0], 10, 64)

	// Check file size limit (10MB)
	const maxFileSize = 10 * 1024 * 1024
	if size > maxFileSize {
		return nil, apperrors.BadRequest("File too large. Maximum size is 10MB")
	}

	// Read file content
	content, err := s.execInPod(ctx, workspace.PodName, []string{"cat", path})
	if err != nil {
		return nil, apperrors.Internal("Failed to read file: " + err.Error())
	}

	logger.Info("Read file",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("path", path),
		zap.Int64("size", size))

	return &FileContent{
		Path:     path,
		Content:  content,
		Encoding: "utf-8",
		Size:     size,
	}, nil
}

// =============================================================================
// WRITE FILE
// =============================================================================

func (s *fileService) WriteFile(ctx context.Context, userID, workspaceID uuid.UUID, path string, content []byte) error {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	// Check content size limit (10MB)
	const maxFileSize = 10 * 1024 * 1024
	if len(content) > maxFileSize {
		return apperrors.BadRequest("File too large. Maximum size is 10MB")
	}

	// Ensure parent directory exists
	dir := stdpath.Dir(path)
	if dir != "/" && dir != "." {
		_, _ = s.execInPod(ctx, workspace.PodName, []string{"mkdir", "-p", dir})
	}

	// Write file using tee with stdin
	err = s.execInPodWithStdin(ctx, workspace.PodName, []string{"tee", path}, content)
	if err != nil {
		return apperrors.Internal("Failed to write file: " + err.Error())
	}

	logger.Info("Wrote file",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("path", path),
		zap.Int("size", len(content)))

	return nil
}

// =============================================================================
// DELETE FILE
// =============================================================================

func (s *fileService) DeleteFile(ctx context.Context, userID, workspaceID uuid.UUID, path string) error {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	// Prevent deleting root or critical paths
	if path == "/" || path == "/home" || path == "/home/coder" {
		return apperrors.BadRequest("Cannot delete system directories")
	}

	// Delete file or directory
	_, err = s.execInPod(ctx, workspace.PodName, []string{"rm", "-rf", path})
	if err != nil {
		return apperrors.Internal("Failed to delete: " + err.Error())
	}

	logger.Info("Deleted file/folder",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("path", path))

	return nil
}

// =============================================================================
// CREATE DIRECTORY
// =============================================================================

func (s *fileService) CreateDirectory(ctx context.Context, userID, workspaceID uuid.UUID, path string) error {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	// Create directory
	_, err = s.execInPod(ctx, workspace.PodName, []string{"mkdir", "-p", path})
	if err != nil {
		return apperrors.Internal("Failed to create directory: " + err.Error())
	}

	logger.Info("Created directory",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("path", path))

	return nil
}

// =============================================================================
// MOVE FILE
// =============================================================================

func (s *fileService) MoveFile(ctx context.Context, userID, workspaceID uuid.UUID, from, to string) error {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return err
	}

	// Sanitize paths
	from = s.sanitizePath(from)
	to = s.sanitizePath(to)

	// Ensure parent directory of destination exists
	dir := stdpath.Dir(to)
	if dir != "/" && dir != "." {
		_, _ = s.execInPod(ctx, workspace.PodName, []string{"mkdir", "-p", dir})
	}

	// Move file
	_, err = s.execInPod(ctx, workspace.PodName, []string{"mv", from, to})
	if err != nil {
		return apperrors.Internal("Failed to move file: " + err.Error())
	}

	logger.Info("Moved file",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("from", from),
		zap.String("to", to))

	return nil
}

// =============================================================================
// GET FILE INFO
// =============================================================================

func (s *fileService) GetFileInfo(ctx context.Context, userID, workspaceID uuid.UUID, path string) (*FileInfo, error) {
	// Get workspace and verify ownership
	workspace, err := s.getWorkspaceWithAccess(ctx, userID, workspaceID)
	if err != nil {
		return nil, err
	}

	// Sanitize path
	path = s.sanitizePath(path)

	// Get file info using stat
	output, err := s.execInPod(ctx, workspace.PodName, []string{"stat", "-c", "%n|%s|%F|%A|%Y", path})
	if err != nil {
		return nil, apperrors.NotFound("File not found: " + path)
	}

	parts := strings.Split(strings.TrimSpace(output), "|")
	if len(parts) < 5 {
		return nil, apperrors.Internal("Failed to parse file info")
	}

	size, _ := strconv.ParseInt(parts[1], 10, 64)
	mtime, _ := strconv.ParseInt(parts[4], 10, 64)
	isDir := strings.Contains(parts[2], "directory")

	return &FileInfo{
		Name:        stdpath.Base(path),
		Path:        path,
		IsDirectory: isDir,
		Size:        size,
		ModTime:     time.Unix(mtime, 0),
		Permissions: parts[3],
	}, nil
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// getWorkspaceWithAccess gets workspace and verifies user has access
func (s *fileService) getWorkspaceWithAccess(ctx context.Context, userID, workspaceID uuid.UUID) (*models.Workspace, error) {
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	// Check workspace is running
	if workspace.Status != models.WorkspaceStatusRunning {
		return nil, apperrors.BadRequest("Workspace is not running. Current status: " + workspace.Status)
	}

	// Check pod name exists
	if workspace.PodName == "" {
		return nil, apperrors.BadRequest("Workspace has no associated pod")
	}

	return workspace, nil
}

// sanitizePath cleans and validates the file path
// NOTE: We're running kubectl exec to Linux containers, so paths must use forward slashes
func (s *fileService) sanitizePath(path string) string {
	// Convert any Windows backslashes to forward slashes (for when running on Windows)
	path = strings.ReplaceAll(path, "\\", "/")

	// Remove any duplicate slashes
	for strings.Contains(path, "//") {
		path = strings.ReplaceAll(path, "//", "/")
	}

	// Trim leading/trailing whitespace
	path = strings.TrimSpace(path)

	// Ensure it starts with /
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// Default to workspace directory if just root
	if path == "/" {
		path = "/home/coder/workspace"
	}

	// If path is already within /home/coder, use it as-is
	if strings.HasPrefix(path, "/home/coder") {
		return path
	}

	// Otherwise, prepend the workspace directory
	return "/home/coder/workspace" + path
}

// execInPod executes a command inside the workspace pod
func (s *fileService) execInPod(ctx context.Context, podName string, command []string) (string, error) {
	args := []string{
		"exec",
		podName,
		"-n", s.namespace,
		"-c", "workspace", // Explicitly specify container name
		"--",
	}
	args = append(args, command...)

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := stderr.String()
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("%s", errMsg)
	}

	return stdout.String(), nil
}

// execInPodWithStdin executes a command with stdin input
func (s *fileService) execInPodWithStdin(ctx context.Context, podName string, command []string, stdin []byte) error {
	args := []string{
		"exec",
		"-i",
		podName,
		"-n", s.namespace,
		"-c", "workspace", // Explicitly specify container name
		"--",
	}
	args = append(args, command...)

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	cmd.Stdin = bytes.NewReader(stdin)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := stderr.String()
		if errMsg == "" {
			errMsg = err.Error()
		}
		return fmt.Errorf("%s", errMsg)
	}

	return nil
}
