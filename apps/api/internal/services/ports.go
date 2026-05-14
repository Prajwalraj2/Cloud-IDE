// =============================================================================
// Package: services
// File: ports.go
// =============================================================================
//
// PURPOSE:
// This service detects listening ports inside workspace containers.
// It executes `ss -tlnp` to find which ports have services running.
//
// =============================================================================

package services

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/repository/postgres"
	apperrors "github.com/devopsee/api/pkg/errors"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// PORT SERVICE INTERFACE
// =============================================================================

type PortService interface {
	// DetectPorts scans the container for listening ports
	DetectPorts(ctx context.Context, userID, workspaceID uuid.UUID) ([]PortInfo, error)
}

// =============================================================================
// TYPES
// =============================================================================

type PortInfo struct {
	Port    int32  `json:"port"`
	URL     string `json:"url"`
	Process string `json:"process,omitempty"`
	State   string `json:"state"`
}

// Exposed ports that have Ingress rules
var ExposedPorts = map[int32]bool{
	3000: true,
	4000: true,
	5000: true,
	5173: true,
	8000: true,
	8080: true,
}

// =============================================================================
// PORT SERVICE IMPLEMENTATION
// =============================================================================

type portService struct {
	workspaceRepo postgres.WorkspaceRepository
	namespace     string
	ingressDomain string
}

// NewPortService creates a new port service
func NewPortService(workspaceRepo postgres.WorkspaceRepository) PortService {
	return &portService{
		workspaceRepo: workspaceRepo,
		namespace:     "devopsee-workspaces",
		ingressDomain: "127.0.0.1.nip.io",
	}
}

// =============================================================================
// DETECT PORTS
// =============================================================================

// DetectPorts scans the container for listening ports using `ss -tlnp`
func (s *portService) DetectPorts(ctx context.Context, userID, workspaceID uuid.UUID) ([]PortInfo, error) {
	// Get workspace from database (also verifies ownership)
	workspace, err := s.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		return nil, apperrors.NotFound("Workspace not found")
	}

	// Check if workspace is running
	if workspace.Status != "running" {
		return nil, apperrors.BadRequest("Workspace is not running")
	}

	// Get pod name
	podName := workspace.PodName
	if podName == "" {
		podName = fmt.Sprintf("ws-%s", workspaceID.String()[:8])
	}

	logger.Info("Detecting ports in workspace",
		zap.String("workspace_id", workspaceID.String()),
		zap.String("pod_name", podName),
	)

	// Execute ss -tlnp to find listening ports
	ports, err := s.execPortScan(ctx, podName)
	if err != nil {
		logger.Error("Failed to scan ports", zap.Error(err))
		return nil, err
	}

	// Build port info with URLs
	result := make([]PortInfo, 0)

	// Use the pod name for URL (it already has ws- prefix) - remove this

	// The pod name in Kubernetes is the same as workspace.Name (e.g., "ws-9f7df183-praj-nodejs")
	// The Ingress host is built as: ws-{workspace.Name}.domain
	// So for workspace "ws-9f7df183-praj-nodejs", ingress host is "ws-ws-9f7df183-praj-nodejs.domain"
	// We need to match this format exactly!
	wsName := workspace.PodName
	if wsName == "" {
		wsName = fmt.Sprintf("ws-%s", workspaceID.String()[:8])
	}
	// // Ensure ws- prefix exists
	// if !strings.HasPrefix(wsName, "ws-") {
	// 	wsName = "ws-" + wsName
	// }

	// Build the ingress host format: ws-{wsName}.domain
	// This matches the operator's buildIngress() function
	ingressHostBase := fmt.Sprintf("ws-%s", wsName)

	for _, port := range ports {
		// Only include ports that have Ingress rules
		if !ExposedPorts[port.Port] {
			continue
		}

		// Build URL
		var url string
		if port.Port == 3000 {
			// Main URL (no port prefix)
			// url = fmt.Sprintf("http://%s.%s", wsName, s.ingressDomain)
			url = fmt.Sprintf("http://%s.%s", ingressHostBase, s.ingressDomain)
		} else {
			// Port-specific URL
			// url = fmt.Sprintf("http://%d-%s.%s", port.Port, wsName, s.ingressDomain)
			url = fmt.Sprintf("http://%d-%s.%s", port.Port, ingressHostBase, s.ingressDomain)
		}

		result = append(result, PortInfo{
			Port:    port.Port,
			URL:     url,
			Process: port.Process,
			State:   "listening",
		})
	}

	logger.Info("Detected ports",
		zap.Int("count", len(result)),
		zap.String("workspace_id", workspaceID.String()),
	)

	return result, nil
}

// =============================================================================
// INTERNAL HELPERS
// =============================================================================

type detectedPort struct {
	Port    int32
	Process string
}

// execPortScan executes ss -tlnp in the container and parses the output
func (s *portService) execPortScan(ctx context.Context, podName string) ([]detectedPort, error) {
	// Create timeout context
	execCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Execute ss -tlnp to find listening TCP ports
	// -t = TCP only
	// -l = listening sockets only
	// -n = numeric (don't resolve names)
	// -p = show process using socket
	cmd := exec.CommandContext(execCtx, "kubectl", "exec",
		podName,
		"-n", s.namespace,
		"-c", "workspace",
		"--",
		"ss", "-tlnp",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// ss might not be installed, try netstat as fallback
		return s.execNetstatScan(ctx, podName)
	}

	return s.parseSSOutput(stdout.String()), nil
}

// execNetstatScan is a fallback using netstat if ss is not available
func (s *portService) execNetstatScan(ctx context.Context, podName string) ([]detectedPort, error) {
	execCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Try netstat as fallback
	cmd := exec.CommandContext(execCtx, "kubectl", "exec",
		podName,
		"-n", s.namespace,
		"-c", "workspace",
		"--",
		"netstat", "-tlnp",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Neither ss nor netstat available, try a simple approach
		return s.execSimplePortCheck(ctx, podName)
	}

	return s.parseNetstatOutput(stdout.String()), nil
}

// execSimplePortCheck checks known ports using /dev/tcp
func (s *portService) execSimplePortCheck(ctx context.Context, podName string) ([]detectedPort, error) {
	var result []detectedPort

	// Check each exposed port
	for port := range ExposedPorts {
		execCtx, cancel := context.WithTimeout(ctx, 2*time.Second)

		// Use bash to check if port is open
		cmd := exec.CommandContext(execCtx, "kubectl", "exec",
			podName,
			"-n", s.namespace,
			"-c", "workspace",
			"--",
			"bash", "-c", fmt.Sprintf("echo > /dev/tcp/localhost/%d 2>/dev/null && echo open", port),
		)

		var stdout bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Run() // Ignore error - we just check if it outputs "open"
		cancel()

		if strings.Contains(stdout.String(), "open") {
			result = append(result, detectedPort{
				Port:    port,
				Process: "unknown",
			})
		}
	}

	return result, nil
}

// parseSSOutput parses ss -tlnp output
// Example output:
// State    Recv-Q   Send-Q     Local Address:Port     Peer Address:Port   Process
// LISTEN   0        511              0.0.0.0:3000          0.0.0.0:*       users:(("node",pid=123,fd=18))
func (s *portService) parseSSOutput(output string) []detectedPort {
	var result []detectedPort
	lines := strings.Split(output, "\n")

	// Regex to extract port and process
	// Matches: *:3000 or 0.0.0.0:3000 or 127.0.0.1:3000 or [::]:3000
	portRegex := regexp.MustCompile(`(?:0\.0\.0\.0|127\.0\.0\.1|\*|\[::\]):(\d+)`)
	processRegex := regexp.MustCompile(`"([^"]+)"`)

	for _, line := range lines {
		if !strings.Contains(line, "LISTEN") {
			continue
		}

		// Extract port
		portMatch := portRegex.FindStringSubmatch(line)
		if portMatch == nil {
			continue
		}

		port, err := strconv.Atoi(portMatch[1])
		if err != nil {
			continue
		}

		// Extract process name
		process := "unknown"
		processMatch := processRegex.FindStringSubmatch(line)
		if processMatch != nil {
			process = processMatch[1]
		}

		result = append(result, detectedPort{
			Port:    int32(port),
			Process: process,
		})
	}

	return result
}

// parseNetstatOutput parses netstat -tlnp output
// Example output:
// Proto Recv-Q Send-Q Local Address           Foreign Address         State       PID/Program name
// tcp        0      0 0.0.0.0:3000            0.0.0.0:*               LISTEN      123/node
func (s *portService) parseNetstatOutput(output string) []detectedPort {
	var result []detectedPort
	lines := strings.Split(output, "\n")

	// Regex to extract port and process
	portRegex := regexp.MustCompile(`(?:0\.0\.0\.0|127\.0\.0\.1|:::):(\d+)`)
	processRegex := regexp.MustCompile(`(\d+)/(\S+)`)

	for _, line := range lines {
		if !strings.Contains(line, "LISTEN") {
			continue
		}

		// Extract port
		portMatch := portRegex.FindStringSubmatch(line)
		if portMatch == nil {
			continue
		}

		port, err := strconv.Atoi(portMatch[1])
		if err != nil {
			continue
		}

		// Extract process name
		process := "unknown"
		processMatch := processRegex.FindStringSubmatch(line)
		if processMatch != nil {
			process = processMatch[2]
		}

		result = append(result, detectedPort{
			Port:    int32(port),
			Process: process,
		})
	}

	return result
}
