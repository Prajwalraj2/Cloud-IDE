// =============================================================================
// Package: kubernetes
// File: client.go
// =============================================================================
//
// PURPOSE:
// Provides a Kubernetes client wrapper that can connect to a cluster in two ways:
// 1. In-cluster: When the API runs inside Kubernetes (as a Pod)
// 2. Out-of-cluster: When running locally for development (~/.kube/config)
//
// This allows the same code to work in both development and production.
//
// =============================================================================

package kubernetes

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// CLIENT STRUCT
// =============================================================================

// Client wraps Kubernetes clients for interacting with the cluster
type Client struct {
	// Standard Kubernetes client (for Pods, Services, etc.)
	Clientset *kubernetes.Clientset

	// Dynamic client (for custom resources like Workspace)
	Dynamic dynamic.Interface

	// REST config (for creating additional clients if needed)
	Config *rest.Config

	// Namespace where workspaces are created
	WorkspaceNamespace string
}

// =============================================================================
// CLIENT OPTIONS
// =============================================================================

// ClientOptions configures the Kubernetes client
type ClientOptions struct {
	// KubeconfigPath is the path to the kubeconfig file (for out-of-cluster)
	// If empty, uses default (~/.kube/config)
	KubeconfigPath string

	// InCluster forces in-cluster configuration
	// If false, tries in-cluster first, then falls back to kubeconfig
	InCluster bool

	// WorkspaceNamespace is the namespace where workspaces are created
	// Default: "devopsee-workspaces"
	WorkspaceNamespace string
}

// DefaultOptions returns default client options
func DefaultOptions() *ClientOptions {
	return &ClientOptions{
		WorkspaceNamespace: "devopsee-workspaces",
	}
}

// =============================================================================
// CLIENT CONSTRUCTOR
// =============================================================================

// NewClient creates a new Kubernetes client
// It automatically detects whether it's running in-cluster or out-of-cluster
func NewClient(opts *ClientOptions) (*Client, error) {
	if opts == nil {
		opts = DefaultOptions()
	}

	// Set default namespace
	if opts.WorkspaceNamespace == "" {
		opts.WorkspaceNamespace = "devopsee-workspaces"
	}

	var config *rest.Config
	var err error

	// Try to get configuration
	if opts.InCluster {
		// Force in-cluster config
		config, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to get in-cluster config: %w", err)
		}
		logger.Info("Using in-cluster Kubernetes configuration")
	} else {
		// Try in-cluster first, fall back to kubeconfig
		config, err = rest.InClusterConfig()
		if err != nil {
			// Not in cluster, try kubeconfig
			kubeconfigPath := opts.KubeconfigPath
			if kubeconfigPath == "" {
				// Use default kubeconfig path
				homeDir, err := os.UserHomeDir()
				if err != nil {
					return nil, fmt.Errorf("failed to get home directory: %w", err)
				}
				kubeconfigPath = filepath.Join(homeDir, ".kube", "config")
			}

			config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
			if err != nil {
				return nil, fmt.Errorf("failed to build config from kubeconfig: %w", err)
			}
			logger.Info("Using kubeconfig for Kubernetes configuration",
				zap.String("path", kubeconfigPath))
		} else {
			logger.Info("Using in-cluster Kubernetes configuration")
		}
	}

	// Create standard clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	// Create dynamic client (for CRDs)
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	// Verify connection by getting server version
	version, err := clientset.Discovery().ServerVersion()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Kubernetes cluster: %w", err)
	}
	logger.Info("Connected to Kubernetes cluster",
		zap.String("version", version.String()),
		zap.String("workspace_namespace", opts.WorkspaceNamespace))

	return &Client{
		Clientset:          clientset,
		Dynamic:            dynamicClient,
		Config:             config,
		WorkspaceNamespace: opts.WorkspaceNamespace,
	}, nil
}

// =============================================================================
// HEALTH CHECK
// =============================================================================

// HealthCheck verifies the connection to the Kubernetes cluster
func (c *Client) HealthCheck() error {
	_, err := c.Clientset.Discovery().ServerVersion()
	if err != nil {
		return fmt.Errorf("kubernetes cluster unreachable: %w", err)
	}
	return nil
}

// =============================================================================
// OPTIONAL: Mock Client for Testing
// =============================================================================

// NewMockClient creates a client that doesn't connect to any cluster
// Useful for testing when Kubernetes is not available
func NewMockClient() *Client {
	return &Client{
		WorkspaceNamespace: "devopsee-workspaces",
		// Clientset and Dynamic will be nil - check before using
	}
}

// IsMock returns true if this is a mock client
func (c *Client) IsMock() bool {
	return c.Clientset == nil || c.Dynamic == nil
}
