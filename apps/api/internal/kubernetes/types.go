// =============================================================================
// Package: kubernetes
// File: types.go
// =============================================================================
//
// PURPOSE:
// Defines Go structs that mirror our Workspace CRD (Custom Resource Definition).
// These structs allow us to create, read, and manipulate Workspace resources
// in Kubernetes using typed Go code.
//
// These types MUST match the CRD schema defined in k8s/operator/crd.yaml
// and the types in apps/workspace-operator/api/v1alpha1/workspace_types.go
//
// =============================================================================

package kubernetes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// =============================================================================
// GROUP VERSION RESOURCE
// =============================================================================

// WorkspaceGVR defines the Group, Version, Resource for our Workspace CRD
var WorkspaceGVR = schema.GroupVersionResource{
	Group:    "devopsee.io",
	Version:  "v1alpha1",
	Resource: "workspaces",
}

// =============================================================================
// WORKSPACE SPEC - What the user wants (desired state)
// =============================================================================

// WorkspaceResourceSpec defines CPU and memory limits
type WorkspaceResourceSpec struct {
	// CPU limit (e.g., "500m", "1", "2")
	CPU string `json:"cpu,omitempty"`

	// Memory limit (e.g., "512Mi", "1Gi", "2Gi")
	Memory string `json:"memory,omitempty"`
}

// WorkspaceEnvVar represents an environment variable
type WorkspaceEnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// WorkspaceSpec defines the desired state of a Workspace
type WorkspaceSpec struct {
	// Template specifies which workspace image to use (nodejs, python, go, react)
	Template string `json:"template"`

	// UserID is the ID of the user who owns this workspace
	UserID string `json:"userId,omitempty"`

	// GitURL is the repository to clone into the workspace
	GitURL string `json:"gitUrl,omitempty"`

	// GitBranch is the branch to checkout (default: main)
	GitBranch string `json:"gitBranch,omitempty"`

	// Resources defines CPU and memory limits
	Resources WorkspaceResourceSpec `json:"resources,omitempty"`

	// Env is a list of environment variables to set
	Env []WorkspaceEnvVar `json:"env,omitempty"`
}

// =============================================================================
// WORKSPACE STATUS - Current state (managed by operator)
// =============================================================================

// WorkspaceStatus defines the observed state of a Workspace
type WorkspaceStatus struct {
	// Phase is the current phase (Pending, Starting, Running, Stopping, Stopped, Failed)
	Phase string `json:"phase,omitempty"`

	// URL is the access URL for the workspace
	URL string `json:"url,omitempty"`

	// PodIP is the internal IP of the workspace pod
	PodIP string `json:"podIP,omitempty"`

	// PodName is the name of the workspace pod
	PodName string `json:"podName,omitempty"`

	// Message is a human-readable message about the current state
	Message string `json:"message,omitempty"`

	// StartedAt is when the workspace started running
	StartedAt *metav1.Time `json:"startedAt,omitempty"`

	// LastUpdated is the last time the status was updated
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`
}

// =============================================================================
// WORKSPACE - The main resource type
// =============================================================================

// Workspace represents our custom Workspace resource
type Workspace struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WorkspaceSpec   `json:"spec,omitempty"`
	Status WorkspaceStatus `json:"status,omitempty"`
}

// WorkspaceList contains a list of Workspace resources
type WorkspaceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Workspace `json:"items"`
}

// =============================================================================
// WORKSPACE PHASES (Constants matching the operator)
// =============================================================================

const (
	WorkspacePhasePending     = "Pending"
	WorkspacePhaseStarting    = "Starting"
	WorkspacePhaseRunning     = "Running"
	WorkspacePhaseStopping    = "Stopping"
	WorkspacePhaseStopped     = "Stopped"
	WorkspacePhaseFailed      = "Failed"
	WorkspacePhaseTerminating = "Terminating"
)

// =============================================================================
// WORKSPACE TEMPLATES (Supported workspace types)
// =============================================================================

const (
	WorkspaceTemplateNodeJS = "nodejs"
	WorkspaceTemplatePython = "python"
	WorkspaceTemplateGo     = "go"
	WorkspaceTemplateReact  = "react"
)

// ValidTemplates returns a list of valid workspace templates
func ValidTemplates() []string {
	return []string{
		WorkspaceTemplateNodeJS,
		WorkspaceTemplatePython,
		WorkspaceTemplateGo,
		WorkspaceTemplateReact,
	}
}

// IsValidTemplate checks if a template name is valid
func IsValidTemplate(template string) bool {
	for _, t := range ValidTemplates() {
		if t == template {
			return true
		}
	}
	return false
}
