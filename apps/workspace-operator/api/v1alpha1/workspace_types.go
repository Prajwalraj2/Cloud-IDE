// =============================================================================
// Workspace Types - Go structs for the Workspace CRD
// =============================================================================
//
// PURPOSE:
// These Go structs represent the Workspace Custom Resource. They mirror the
// schema defined in the CRD YAML file and allow us to work with Workspaces
// in Go code.
//
// ANALOGY:
// Like defining a TypeScript interface for your API responses, or a Mongoose
// model in Node.js.
//
// EXPRESS.JS EQUIVALENT:
//   // This Go struct is like this TypeScript interface:
//   interface Workspace {
//     metadata: { name: string; namespace: string; };
//     spec: {
//       template: 'nodejs' | 'python' | 'go';
//       userId: string;
//       resources?: { cpu: string; memory: string; };
//     };
//     status: {
//       phase: 'Pending' | 'Running' | 'Stopped';
//       url: string;
//     };
//   }
//
// =============================================================================

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// =============================================================================
// WORKSPACE SPEC - What the user wants (desired state)
// =============================================================================

// ResourceSpec defines the resource requirements for a workspace
type ResourceSpec struct {
	// CPU limit (e.g., "500m", "1", "2")
	// +kubebuilder:default="500m"
	CPU string `json:"cpu,omitempty"`

	// Memory limit (e.g., "512Mi", "1Gi", "2Gi")
	// +kubebuilder:default="1Gi"
	Memory string `json:"memory,omitempty"`
}

// EnvVar represents an environment variable
type EnvVar struct {
	// Name of the environment variable
	Name string `json:"name"`

	// Value of the environment variable
	Value string `json:"value"`
}

// WorkspaceSpec defines the desired state of Workspace
// This is what users specify when creating a Workspace
type WorkspaceSpec struct {
	// Template specifies which workspace image to use
	// +kubebuilder:validation:Enum=nodejs;python;go;rust
	// +kubebuilder:validation:Required
	Template string `json:"template"`

	// UserID is the ID of the user who owns this workspace
	// +optional
	UserID string `json:"userId,omitempty"`

	// GitURL is the repository to clone into the workspace
	// +optional
	GitURL string `json:"gitUrl,omitempty"`

	// GitBranch is the branch to checkout
	// +kubebuilder:default="main"
	// +optional
	GitBranch string `json:"gitBranch,omitempty"`

	// Resources defines CPU and memory limits
	// +optional
	Resources ResourceSpec `json:"resources,omitempty"`

	// Env is a list of environment variables to set
	// +optional
	Env []EnvVar `json:"env,omitempty"`
}

// =============================================================================
// WORKSPACE STATUS - Current state (managed by operator)
// =============================================================================

// WorkspacePhase represents the current phase of the workspace
type WorkspacePhase string

const (
	// WorkspacePhasePending - Workspace is being created
	WorkspacePhasePending WorkspacePhase = "Pending"

	// WorkspacePhaseStarting - Pod is starting up
	WorkspacePhaseStarting WorkspacePhase = "Starting"

	// WorkspacePhaseRunning - Workspace is ready to use
	WorkspacePhaseRunning WorkspacePhase = "Running"

	// WorkspacePhaseStopping - Workspace is being stopped
	WorkspacePhaseStopping WorkspacePhase = "Stopping"

	// WorkspacePhaseStopped - Workspace is stopped
	WorkspacePhaseStopped WorkspacePhase = "Stopped"

	// WorkspacePhaseFailed - Something went wrong
	WorkspacePhaseFailed WorkspacePhase = "Failed"

	// WorkspacePhaseTerminating - Workspace is being deleted
	WorkspacePhaseTerminating WorkspacePhase = "Terminating"
)

// WorkspaceConditionType represents a condition type
type WorkspaceConditionType string

const (
	// WorkspaceConditionReady - Workspace is ready
	WorkspaceConditionReady WorkspaceConditionType = "Ready"

	// WorkspaceConditionPodReady - Pod is ready
	WorkspaceConditionPodReady WorkspaceConditionType = "PodReady"

	// WorkspaceConditionServiceReady - Service is ready
	WorkspaceConditionServiceReady WorkspaceConditionType = "ServiceReady"

	// WorkspaceConditionIngressReady - Ingress is ready
	WorkspaceConditionIngressReady WorkspaceConditionType = "IngressReady"
)

// WorkspaceCondition represents a condition of a workspace
type WorkspaceCondition struct {
	// Type of condition
	Type WorkspaceConditionType `json:"type"`

	// Status of the condition (True, False, Unknown)
	Status metav1.ConditionStatus `json:"status"`

	// LastTransitionTime is the last time the condition changed
	LastTransitionTime metav1.Time `json:"lastTransitionTime,omitempty"`

	// Reason is a brief machine-readable reason for the condition
	Reason string `json:"reason,omitempty"`

	// Message is a human-readable description
	Message string `json:"message,omitempty"`
}

// PreviewURL represents a preview URL for a specific port
type PreviewURL struct {
	// Port number
	Port int32 `json:"port"`

	// URL to access this port
	URL string `json:"url"`
}

// WorkspaceStatus defines the observed state of Workspace
// This is managed by the operator, not the user
type WorkspaceStatus struct {
	// Phase is the current phase of the workspace
	Phase WorkspacePhase `json:"phase,omitempty"`

	// URL is the access URL for the workspace (default port 3000)
	URL string `json:"url,omitempty"`

	// PreviewURLs contains URLs for each exposed port
	// +optional
	PreviewURLs []PreviewURL `json:"previewURLs,omitempty"`

	// PodIP is the internal IP of the workspace pod
	PodIP string `json:"podIP,omitempty"`

	// PodName is the name of the workspace pod
	PodName string `json:"podName,omitempty"`

	// StartedAt is when the workspace started running
	StartedAt *metav1.Time `json:"startedAt,omitempty"`

	// LastUpdated is the last time the status was updated
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`

	// Message is a human-readable message about the current state
	Message string `json:"message,omitempty"`

	// Conditions represent the current state of the workspace
	Conditions []WorkspaceCondition `json:"conditions,omitempty"`
}

// =============================================================================
// WORKSPACE - The main resource type
// =============================================================================

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Template",type=string,JSONPath=`.spec.template`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.url`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Workspace is the Schema for the workspaces API
// It represents a cloud development environment
type Workspace struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec defines the desired state
	Spec WorkspaceSpec `json:"spec,omitempty"`

	// Status defines the observed state
	Status WorkspaceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// WorkspaceList contains a list of Workspace
type WorkspaceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Workspace `json:"items"`
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// GetImage returns the Docker image for the workspace template
// Images are pulled from Docker Hub: prajwal270/workspace-*
func (w *Workspace) GetImage() string {
	switch w.Spec.Template {
	case "nodejs":
		return "prajwal270/workspace-node:latest"
	case "python":
		return "prajwal270/workspace-python:latest"
	case "go":
		return "prajwal270/workspace-go:latest"
	case "rust":
		return "prajwal270/workspace-rust:latest"
	case "react":
		return "prajwal270/workspace-react:latest"
	default:
		return "prajwal270/workspace-node:latest"
	}
}

// GetCPU returns the CPU limit with default
func (w *Workspace) GetCPU() string {
	if w.Spec.Resources.CPU != "" {
		return w.Spec.Resources.CPU
	}
	return "500m"
}

// GetMemory returns the memory limit with default
func (w *Workspace) GetMemory() string {
	if w.Spec.Resources.Memory != "" {
		return w.Spec.Resources.Memory
	}
	return "1Gi"
}

// IsRunning returns true if the workspace is in Running phase
func (w *Workspace) IsRunning() bool {
	return w.Status.Phase == WorkspacePhaseRunning
}

// IsStopped returns true if the workspace is in Stopped phase
func (w *Workspace) IsStopped() bool {
	return w.Status.Phase == WorkspacePhaseStopped
}
