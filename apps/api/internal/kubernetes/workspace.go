// =============================================================================
// Package: kubernetes
// File: workspace.go
// =============================================================================
//
// PURPOSE:
// Provides CRUD operations for Workspace custom resources in Kubernetes.
// This is the bridge between our API and the Kubernetes Operator.
//
// When a user creates a workspace via the API:
// 1. API saves metadata to PostgreSQL
// 2. API creates a Workspace CR via this package
// 3. Kubernetes Operator sees the CR and creates Pod/Service/Ingress
// 4. API polls the CR status to get the workspace URL
//
// =============================================================================

package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// WORKSPACE MANAGER
// =============================================================================

// WorkspaceManager handles Workspace CR operations
type WorkspaceManager struct {
	client *Client
}

// NewWorkspaceManager creates a new WorkspaceManager
func NewWorkspaceManager(client *Client) *WorkspaceManager {
	return &WorkspaceManager{
		client: client,
	}
}

// Client returns the underlying Kubernetes REST client for pod streaming (exec, etc.).
func (m *WorkspaceManager) Client() *Client {
	if m == nil {
		return nil
	}
	return m.client
}

// =============================================================================
// CREATE WORKSPACE
// =============================================================================

// CreateWorkspaceParams defines parameters for creating a workspace
type CreateWorkspaceParams struct {
	// Name is the workspace name (will be sanitized for K8s)
	Name string

	// Template is the workspace type (nodejs, python, go, react)
	Template string

	// UserID is the owner's ID
	UserID string

	// GitURL is the repository to clone (optional)
	GitURL string

	// GitBranch is the branch to checkout (optional, default: main)
	GitBranch string

	// CPU limit (e.g., "500m")
	CPU string

	// Memory limit (e.g., "1Gi")
	Memory string

	// Env is a list of environment variables
	Env map[string]string
}

// CreateWorkspace creates a new Workspace custom resource
func (m *WorkspaceManager) CreateWorkspace(ctx context.Context, params *CreateWorkspaceParams) (*Workspace, error) {
	if m.client.IsMock() {
		logger.Warn("Kubernetes client is mock - workspace will not be created in cluster")
		return &Workspace{
			ObjectMeta: metav1.ObjectMeta{
				Name:      sanitizeK8sName(params.Name),
				Namespace: m.client.WorkspaceNamespace,
			},
			Spec: WorkspaceSpec{
				Template: params.Template,
				UserID:   params.UserID,
			},
			Status: WorkspaceStatus{
				Phase:   WorkspacePhasePending,
				Message: "Mock workspace - Kubernetes not connected",
			},
		}, nil
	}

	// Sanitize name for Kubernetes (lowercase, no special chars)
	k8sName := sanitizeK8sName(params.Name)

	// Build environment variables
	var envVars []WorkspaceEnvVar
	for k, v := range params.Env {
		envVars = append(envVars, WorkspaceEnvVar{Name: k, Value: v})
	}

	// Set defaults
	if params.GitBranch == "" {
		params.GitBranch = "main"
	}
	if params.CPU == "" {
		params.CPU = "500m"
	}
	if params.Memory == "" {
		params.Memory = "1Gi"
	}

	// Build the workspace object
	workspace := &Workspace{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "devopsee.io/v1alpha1",
			Kind:       "Workspace",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      k8sName,
			Namespace: m.client.WorkspaceNamespace,
			Labels: map[string]string{
				"devopsee.io/user-id":    params.UserID,
				"devopsee.io/template":   params.Template,
				"devopsee.io/managed":    "api",
				"app.kubernetes.io/name": "workspace",
			},
		},
		Spec: WorkspaceSpec{
			Template:  params.Template,
			UserID:    params.UserID,
			GitURL:    params.GitURL,
			GitBranch: params.GitBranch,
			Resources: WorkspaceResourceSpec{
				CPU:    params.CPU,
				Memory: params.Memory,
			},
			Env: envVars,
		},
	}

	// Convert to unstructured for dynamic client
	unstructuredObj, err := workspaceToUnstructured(workspace)
	if err != nil {
		return nil, fmt.Errorf("failed to convert workspace to unstructured: %w", err)
	}

	// Create the workspace in Kubernetes
	result, err := m.client.Dynamic.Resource(WorkspaceGVR).
		Namespace(m.client.WorkspaceNamespace).
		Create(ctx, unstructuredObj, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace in Kubernetes: %w", err)
	}

	// Convert result back to Workspace
	createdWorkspace, err := unstructuredToWorkspace(result)
	if err != nil {
		return nil, fmt.Errorf("failed to convert result to workspace: %w", err)
	}

	logger.Info("Workspace CR created in Kubernetes",
		zap.String("name", createdWorkspace.Name),
		zap.String("namespace", createdWorkspace.Namespace),
		zap.String("template", createdWorkspace.Spec.Template))

	return createdWorkspace, nil
}

// =============================================================================
// GET WORKSPACE
// =============================================================================

// GetWorkspace retrieves a Workspace by name
func (m *WorkspaceManager) GetWorkspace(ctx context.Context, name string) (*Workspace, error) {
	if m.client.IsMock() {
		return nil, fmt.Errorf("workspace not found (mock client)")
	}

	k8sName := sanitizeK8sName(name)

	result, err := m.client.Dynamic.Resource(WorkspaceGVR).
		Namespace(m.client.WorkspaceNamespace).
		Get(ctx, k8sName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	return unstructuredToWorkspace(result)
}

// =============================================================================
// DELETE WORKSPACE
// =============================================================================

// DeleteWorkspace deletes a Workspace CR
func (m *WorkspaceManager) DeleteWorkspace(ctx context.Context, name string) error {
	if m.client.IsMock() {
		logger.Warn("Kubernetes client is mock - workspace will not be deleted in cluster")
		return nil
	}

	k8sName := sanitizeK8sName(name)

	err := m.client.Dynamic.Resource(WorkspaceGVR).
		Namespace(m.client.WorkspaceNamespace).
		Delete(ctx, k8sName, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}

	logger.Info("Workspace CR deleted from Kubernetes",
		zap.String("name", k8sName))

	return nil
}

// =============================================================================
// LIST WORKSPACES
// =============================================================================

// ListWorkspacesByUser lists all workspaces for a specific user
func (m *WorkspaceManager) ListWorkspacesByUser(ctx context.Context, userID string) ([]Workspace, error) {
	if m.client.IsMock() {
		return []Workspace{}, nil
	}

	// Use label selector to filter by user
	labelSelector := fmt.Sprintf("devopsee.io/user-id=%s", userID)

	result, err := m.client.Dynamic.Resource(WorkspaceGVR).
		Namespace(m.client.WorkspaceNamespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: labelSelector,
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}

	var workspaces []Workspace
	for _, item := range result.Items {
		ws, err := unstructuredToWorkspace(&item)
		if err != nil {
			logger.Warn("Failed to convert workspace", zap.Error(err))
			continue
		}
		workspaces = append(workspaces, *ws)
	}

	return workspaces, nil
}

// =============================================================================
// WAIT FOR WORKSPACE READY
// =============================================================================

// WaitForWorkspaceReady polls the workspace status until it's Running or timeout
func (m *WorkspaceManager) WaitForWorkspaceReady(ctx context.Context, name string, timeout time.Duration) (*Workspace, error) {
	if m.client.IsMock() {
		return &Workspace{
			Status: WorkspaceStatus{
				Phase: WorkspacePhaseRunning,
				URL:   "http://mock-workspace.example.com",
			},
		}, nil
	}

	k8sName := sanitizeK8sName(name)
	deadline := time.Now().Add(timeout)
	pollInterval := 2 * time.Second

	for time.Now().Before(deadline) {
		workspace, err := m.GetWorkspace(ctx, k8sName)
		if err != nil {
			return nil, err
		}

		switch workspace.Status.Phase {
		case WorkspacePhaseRunning:
			return workspace, nil
		case WorkspacePhaseFailed:
			return workspace, fmt.Errorf("workspace failed: %s", workspace.Status.Message)
		}

		// Wait before next poll
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
			// Continue polling
		}
	}

	return nil, fmt.Errorf("timeout waiting for workspace to be ready")
}

// =============================================================================
// HELPERS
// =============================================================================

// sanitizeK8sName converts a name to a valid Kubernetes resource name
// K8s names must be lowercase, alphanumeric, and may contain '-'
func sanitizeK8sName(name string) string {
	// Convert to lowercase
	result := strings.ToLower(name)

	// Replace spaces and underscores with hyphens
	result = strings.ReplaceAll(result, " ", "-")
	result = strings.ReplaceAll(result, "_", "-")

	// Remove any characters that aren't alphanumeric or hyphen
	var sanitized []rune
	for _, r := range result {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			sanitized = append(sanitized, r)
		}
	}
	result = string(sanitized)

	// Remove leading/trailing hyphens
	result = strings.Trim(result, "-")

	// Ensure it doesn't start with a number
	if len(result) > 0 && result[0] >= '0' && result[0] <= '9' {
		result = "ws-" + result
	}

	// Limit length to 63 characters (K8s limit)
	if len(result) > 63 {
		result = result[:63]
	}

	// Ensure we have a valid name
	if result == "" {
		result = "workspace"
	}

	return result
}

// workspaceToUnstructured converts a Workspace to unstructured.Unstructured
func workspaceToUnstructured(workspace *Workspace) (*unstructured.Unstructured, error) {
	// Convert to JSON first
	data, err := json.Marshal(workspace)
	if err != nil {
		return nil, err
	}

	// Then to map
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}

	return &unstructured.Unstructured{Object: obj}, nil
}

// unstructuredToWorkspace converts unstructured.Unstructured to Workspace
func unstructuredToWorkspace(obj *unstructured.Unstructured) (*Workspace, error) {
	// Convert to JSON first
	data, err := json.Marshal(obj.Object)
	if err != nil {
		return nil, err
	}

	// Then to Workspace
	var workspace Workspace
	if err := json.Unmarshal(data, &workspace); err != nil {
		return nil, err
	}

	return &workspace, nil
}
