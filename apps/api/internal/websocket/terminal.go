// =============================================================================
// Package: websocket
// File: terminal.go
// =============================================================================
//
// PURPOSE:
// Handles WebSocket terminal connections for interactive shell sessions.
// Creates shell sessions inside workspace containers via kubectl exec.
//
// FLOW:
// 1. Browser connects via WebSocket
// 2. Server spawns: kubectl exec -i pod-name -- /bin/bash
// 3. Input: WebSocket → kubectl stdin → Container
// 4. Output: Container → kubectl stdout → WebSocket
//
// NOTE:
// We don't use PTY on the host because:
// - PTY (github.com/creack/pty) only works on Unix systems
// - Windows doesn't support Unix PTY
// - kubectl exec handles terminal emulation with the container
//
// =============================================================================

package websocket

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os/exec"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/models"
	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// TERMINAL HANDLER
// =============================================================================

// TerminalHandler handles terminal WebSocket connections
type TerminalHandler struct {
	workspaceRepo postgres.WorkspaceRepository
	hub           *Hub
	namespace     string
}

// NewTerminalHandler creates a new terminal handler
func NewTerminalHandler(workspaceRepo postgres.WorkspaceRepository) *TerminalHandler {
	return &TerminalHandler{
		workspaceRepo: workspaceRepo,
		hub:           GetHub(),
		namespace:     "devopsee-workspaces",
	}
}

// =============================================================================
// WEBSOCKET HANDLER
// =============================================================================

// HandleTerminal handles a terminal WebSocket connection
func (h *TerminalHandler) HandleTerminal(c *websocket.Conn) {
	// Extract parameters from locals (set by middleware)
	workspaceID, ok := c.Locals("workspaceID").(uuid.UUID)
	if !ok {
		h.sendError(c, "INVALID_WORKSPACE", "Invalid workspace ID")
		return
	}

	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		h.sendError(c, "UNAUTHORIZED", "User not authenticated")
		return
	}

	// Get workspace and verify access
	ctx := context.Background()
	workspace, err := h.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		h.sendError(c, "NOT_FOUND", "Workspace not found")
		return
	}

	// Check workspace is running
	if workspace.Status != models.WorkspaceStatusRunning {
		h.sendError(c, "NOT_RUNNING", "Workspace is not running")
		return
	}

	// Check pod name exists
	if workspace.PodName == "" {
		h.sendError(c, "NO_POD", "Workspace has no associated pod")
		return
	}

	// Create connection
	connID := uuid.New().String()
	conn := &Connection{
		ID:          connID,
		Conn:        c,
		WorkspaceID: workspaceID,
		UserID:      userID,
		Done:        make(chan struct{}),
	}

	// Register connection
	h.hub.Register(conn)
	defer h.hub.Unregister(conn)

	// Start terminal session
	h.runTerminalSession(conn, workspace)
}

// =============================================================================
// TERMINAL SESSION
// =============================================================================

func (h *TerminalHandler) runTerminalSession(conn *Connection, workspace *models.Workspace) {
	// Create kubectl exec command
	// Using -i for interactive (stdin attached), not -t (no TTY on Windows)
	args := []string{
		"exec",
		"-i",
		workspace.PodName,
		"-n", h.namespace,
		"--",
		"/bin/bash",
	}

	cmd := exec.Command("kubectl", args...)

	// Get stdin pipe
	stdin, err := cmd.StdinPipe()
	if err != nil {
		logger.Error("Failed to get stdin pipe",
			zap.String("workspace_id", workspace.ID.String()),
			zap.Error(err))
		h.sendError(conn.Conn, "TERMINAL_ERROR", "Failed to start terminal: "+err.Error())
		return
	}

	// Get stdout pipe
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		logger.Error("Failed to get stdout pipe",
			zap.String("workspace_id", workspace.ID.String()),
			zap.Error(err))
		h.sendError(conn.Conn, "TERMINAL_ERROR", "Failed to start terminal: "+err.Error())
		return
	}

	// Get stderr pipe
	stderr, err := cmd.StderrPipe()
	if err != nil {
		logger.Error("Failed to get stderr pipe",
			zap.String("workspace_id", workspace.ID.String()),
			zap.Error(err))
		h.sendError(conn.Conn, "TERMINAL_ERROR", "Failed to start terminal: "+err.Error())
		return
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		logger.Error("Failed to start kubectl exec",
			zap.String("workspace_id", workspace.ID.String()),
			zap.Error(err))
		h.sendError(conn.Conn, "TERMINAL_ERROR", "Failed to start terminal: "+err.Error())
		return
	}

	// Create session info
	cols, rows := DefaultTerminalSize()
	conn.Session = &TerminalSession{
		ID:          conn.ID,
		WorkspaceID: workspace.ID,
		UserID:      conn.UserID,
		PodName:     workspace.PodName,
		Shell:       "/bin/bash",
		Cols:        cols,
		Rows:        rows,
		CreatedAt:   time.Now(),
	}

	logger.Info("Terminal session started",
		zap.String("connection_id", conn.ID),
		zap.String("workspace_id", workspace.ID.String()),
		zap.String("pod_name", workspace.PodName))

	// Use WaitGroup to track goroutines
	var wg sync.WaitGroup

	// Channel to signal termination
	done := make(chan struct{})
	var doneOnce sync.Once

	// Goroutine 1: Read from stdout, write to WebSocket
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.relayStdout(stdout, conn, done)
	}()

	// Goroutine 2: Read from stderr, write to WebSocket
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.relayStdout(stderr, conn, done)
	}()

	// Goroutine 3: Read from WebSocket, write to stdin
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.relayStdin(conn, stdin, done, &doneOnce)
	}()

	// Goroutine 4: Wait for command to exit
	wg.Add(1)
	go func() {
		defer wg.Done()
		cmd.Wait()
		doneOnce.Do(func() { close(done) })
	}()

	// Wait for either:
	// - Connection closed
	// - Done signal
	select {
	case <-conn.Done:
		logger.Info("Connection closed by hub",
			zap.String("connection_id", conn.ID))
	case <-done:
		logger.Info("Terminal session ended",
			zap.String("connection_id", conn.ID))
	}

	// Clean up
	stdin.Close()
	if cmd.Process != nil {
		cmd.Process.Kill()
	}

	// Wait for goroutines to finish
	wg.Wait()

	logger.Info("Terminal session cleaned up",
		zap.String("connection_id", conn.ID),
		zap.String("workspace_id", workspace.ID.String()))
}

// =============================================================================
// INPUT/OUTPUT RELAY
// =============================================================================

// relayStdout reads from stdout/stderr and sends to WebSocket
func (h *TerminalHandler) relayStdout(reader io.Reader, conn *Connection, done chan struct{}) {
	bufReader := bufio.NewReader(reader)
	buf := make([]byte, 4096)

	for {
		select {
		case <-done:
			return
		default:
			n, err := bufReader.Read(buf)
			if err != nil {
				if err != io.EOF {
					logger.Debug("Stdout read error",
						zap.String("connection_id", conn.ID),
						zap.Error(err))
				}
				return
			}

			if n > 0 {
				msg := NewOutputMessage(string(buf[:n]))
				if err := h.sendMessage(conn.Conn, msg); err != nil {
					logger.Debug("WebSocket write error",
						zap.String("connection_id", conn.ID),
						zap.Error(err))
					return
				}
			}
		}
	}
}

// relayStdin reads from WebSocket and writes to stdin
func (h *TerminalHandler) relayStdin(conn *Connection, stdin io.WriteCloser, done chan struct{}, doneOnce *sync.Once) {
	for {
		select {
		case <-done:
			return
		default:
			// Set read deadline
			conn.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

			_, message, err := conn.Conn.ReadMessage()
			if err != nil {
				if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
					logger.Debug("WebSocket closed normally",
						zap.String("connection_id", conn.ID))
				} else {
					logger.Debug("WebSocket read error",
						zap.String("connection_id", conn.ID),
						zap.Error(err))
				}
				doneOnce.Do(func() { close(done) })
				return
			}

			// Parse client message
			var clientMsg ClientMessage
			if err := json.Unmarshal(message, &clientMsg); err != nil {
				logger.Debug("Invalid message format",
					zap.String("connection_id", conn.ID),
					zap.Error(err))
				continue
			}

			// Handle message by type
			switch clientMsg.Type {
			case MessageTypeInput:
				h.handleInputToStdin(conn, stdin, clientMsg.Data)

			case MessageTypeResize:
				// Resize not supported without PTY, but we can log it
				logger.Debug("Resize requested (not supported without PTY)",
					zap.String("connection_id", conn.ID))

			case MessageTypePing:
				h.sendMessage(conn.Conn, NewPongMessage())

			default:
				logger.Debug("Unknown message type",
					zap.String("connection_id", conn.ID),
					zap.String("type", clientMsg.Type))
			}
		}
	}
}

// =============================================================================
// MESSAGE HANDLERS
// =============================================================================

// handleInputToStdin processes terminal input and writes to stdin
func (h *TerminalHandler) handleInputToStdin(conn *Connection, stdin io.Writer, data json.RawMessage) {
	inputMsg, err := ParseInputMessage(data)
	if err != nil {
		logger.Debug("Invalid input message",
			zap.String("connection_id", conn.ID),
			zap.Error(err))
		return
	}

	// Write to stdin
	_, err = stdin.Write([]byte(inputMsg.Data))
	if err != nil {
		logger.Debug("Stdin write error",
			zap.String("connection_id", conn.ID),
			zap.Error(err))
	}
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// sendMessage sends a message to the WebSocket
func (h *TerminalHandler) sendMessage(c *websocket.Conn, msg ServerMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.WriteMessage(websocket.TextMessage, data)
}

// sendError sends an error message to the WebSocket
func (h *TerminalHandler) sendError(c *websocket.Conn, code, message string) {
	msg := NewErrorMessage(code, message)
	h.sendMessage(c, msg)
	c.Close()
}
