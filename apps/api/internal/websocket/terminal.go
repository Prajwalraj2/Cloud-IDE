// =============================================================================
// Package: websocket
// File: terminal.go
// =============================================================================
//
// Interactive terminal sessions via WebSocket, streaming exec into workspace pods.
//
// Uses Kubernetes client-go remotecommand.Stream (SPDY exec) with TTY=true so the
// container gets a pseudo-terminal. This works when the API runs on Windows: we
// avoid `kubectl exec -t`, which requires a local controlling TTY.
//
// FLOW:
// 1. Browser connects via WebSocket
// 2. API opens pods/exec SPDY stream with stdin/stdout and TTY
// 3. Input: WebSocket → stdin pipe → kube exec → container bash
// 4. Output: container → kube exec stdout → pipe → WebSocket
//
// =============================================================================

package websocket

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/kubernetes"
	"github.com/devopsee/api/internal/models"
	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/pkg/logger"
)

// TerminalHandler handles terminal WebSocket connections
type TerminalHandler struct {
	workspaceRepo postgres.WorkspaceRepository
	k8sClient     *kubernetes.Client
	hub           *Hub
	namespace     string
}

// NewTerminalHandler creates a new terminal handler
func NewTerminalHandler(workspaceRepo postgres.WorkspaceRepository, k8s *kubernetes.Client) *TerminalHandler {
	return &TerminalHandler{
		workspaceRepo: workspaceRepo,
		k8sClient:     k8s,
		hub:           GetHub(),
		namespace:     "devopsee-workspaces",
	}
}

// HandleTerminal handles a terminal WebSocket connection
func (h *TerminalHandler) HandleTerminal(c *websocket.Conn) {

	// Get workspace ID from locals set by the middleware
	workspaceID, ok := c.Locals("workspaceID").(uuid.UUID)
	if !ok {
		h.sendError(c, "INVALID_WORKSPACE", "Invalid workspace ID")
		return
	}

	// Get user ID from locals set by the middleware
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		h.sendError(c, "UNAUTHORIZED", "User not authenticated")
		return
	}

	// Find workspace by ID and user ID
	ctx := context.Background()
	workspace, err := h.workspaceRepo.FindByIDAndUserID(ctx, workspaceID, userID)
	if err != nil {
		h.sendError(c, "NOT_FOUND", "Workspace not found")
		return
	}

	// Check if workspace is running
	if workspace.Status != models.WorkspaceStatusRunning {
		h.sendError(c, "NOT_RUNNING", "Workspace is not running")
		return
	}

	// Check if workspace has a pod
	if workspace.PodName == "" {
		h.sendError(c, "NO_POD", "Workspace has no associated pod")
		return
	}

	// Check if Kubernetes is configured
	if h.k8sClient == nil || h.k8sClient.IsMock() {
		h.sendError(c, "TERMINAL_ERROR", "Kubernetes is not configured (terminal unavailable)")
		return
	}

	// Create a new connection
	connID := uuid.New().String()
	conn := &Connection{
		ID:          connID,
		Conn:        c,
		WorkspaceID: workspaceID,
		UserID:      userID,
		Done:        make(chan struct{}),
	}

	// Register connection with the hub
	h.hub.Register(conn)
	defer h.hub.Unregister(conn)

	// Run terminal session
	h.runTerminalSession(conn, workspace)
}

// runTerminalSession runs the terminal session
func (h *TerminalHandler) runTerminalSession(conn *Connection, workspace *models.Workspace) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()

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

	var wg sync.WaitGroup
	done := make(chan struct{})
	var doneOnce sync.Once

	signalDone := func() {
		doneOnce.Do(func() { close(done) })
	}

	// SPDY exec stream → pod (runs until context cancel / stream EOF)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer stdoutW.Close()

		streamErr := h.k8sClient.StreamPodShell(
			ctx,
			h.namespace,
			workspace.PodName,
			stdinR,
			stdoutW,
			stdoutW,
		)
		if streamErr != nil && ctx.Err() == nil {
			logger.Debug("Pod exec stream ended",
				zap.String("connection_id", conn.ID),
				zap.Error(streamErr))
		}
		signalDone()
	}()

	// Exec output → browser
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.relayStdout(stdoutR, conn, done)
	}()

	// Browser → stdin
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.relayStdin(conn, stdinW, done, &doneOnce)
	}()

	select {
	case <-conn.Done:
		logger.Info("Connection closed by hub",
			zap.String("connection_id", conn.ID))
	case <-done:
		logger.Info("Terminal session ended",
			zap.String("connection_id", conn.ID))
	}

	cancel()
	stdinW.Close()

	wg.Wait()

	logger.Info("Terminal session cleaned up",
		zap.String("connection_id", conn.ID),
		zap.String("workspace_id", workspace.ID.String()))
}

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
					logger.Debug("Exec stdout read error",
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

func (h *TerminalHandler) relayStdin(conn *Connection, stdin io.WriteCloser, done chan struct{}, doneOnce *sync.Once) {
	for {
		select {
		case <-done:
			return
		default:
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

			var clientMsg ClientMessage
			if err := json.Unmarshal(message, &clientMsg); err != nil {
				logger.Debug("Invalid message format",
					zap.String("connection_id", conn.ID),
					zap.Error(err))
				continue
			}

			switch clientMsg.Type {
			case MessageTypeInput:
				h.handleInputToStdin(conn, stdin, clientMsg.Data)

			case MessageTypeResize:
				logger.Debug("Resize requested (not yet forwarded to kube exec resize channel)",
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

func (h *TerminalHandler) handleInputToStdin(conn *Connection, stdin io.Writer, data json.RawMessage) {
	inputMsg, err := ParseInputMessage(data)
	if err != nil {
		logger.Debug("Invalid input message",
			zap.String("connection_id", conn.ID),
			zap.Error(err))
		return
	}

	if _, err = stdin.Write([]byte(inputMsg.Data)); err != nil {
		logger.Debug("Stdin write error",
			zap.String("connection_id", conn.ID),
			zap.Error(err))
	}
}

func (h *TerminalHandler) sendMessage(c *websocket.Conn, msg ServerMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.WriteMessage(websocket.TextMessage, data)
}

func (h *TerminalHandler) sendError(c *websocket.Conn, code, message string) {
	msg := NewErrorMessage(code, message)
	h.sendMessage(c, msg)
	c.Close()
}
