// =============================================================================
// Package: kubernetes
// File: pod_exec.go
//
// Interactive pod exec via the Kubernetes API (SPDY streaming). Allocates TTY
// in the cluster — no kubectl subprocess, so hosts without a controlling TTY
// (Windows + Go exec pipes) still get an interactive shell in the workspace.
// =============================================================================

package kubernetes

import (
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// WorkspaceMainContainer is the workload container created by workspace-operator.
// Updated to "workspace" for lightweight images (no code-server).
const WorkspaceMainContainer = "workspace"

// StreamPodShell runs /bin/bash in the workspace pod with a remote TTY and
// bidirectional stdin/stdout. stderr is multiplexed onto stdout when TTY is true.
func (c *Client) StreamPodShell(
	ctx context.Context,
	namespace string,
	podName string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if c == nil || c.Clientset == nil {
		return fmt.Errorf("kubernetes client not available")
	}

	req := c.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: WorkspaceMainContainer,
			Command:   []string{"/bin/bash"},
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
			TTY:       true,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(c.Config, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("create SPDY executor: %w", err)
	}

	// Under TTY, remote output is unified; omit separate stderr duplication.
	wErr := stderr
	if wErr == nil {
		wErr = io.Discard
	}

	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:             stdin,
		Stdout:            stdout,
		Stderr:            wErr,
		Tty:               true,
		TerminalSizeQueue: nil,
	})
	return err
}
