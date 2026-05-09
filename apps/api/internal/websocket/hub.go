// =============================================================================
// Package: websocket
// File: hub.go
// =============================================================================
//
// PURPOSE:
// Manages WebSocket connections and terminal sessions.
// Acts as a central registry for all active connections.
//
// RESPONSIBILITIES:
// - Track active connections per workspace
// - Handle connection lifecycle (connect, disconnect)
// - Clean up resources when connections close
//
// =============================================================================

package websocket

import (
	"sync"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// HUB
// =============================================================================

// Hub manages all WebSocket connections
type Hub struct {
	// connections maps workspace ID to a map of connection ID to connection
	connections map[uuid.UUID]map[string]*Connection
	mu          sync.RWMutex
}

// Connection represents a single WebSocket connection
type Connection struct {
	ID          string
	Conn        *websocket.Conn
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Session     *TerminalSession
	Done        chan struct{}
}

// NewHub creates a new Hub instance
func NewHub() *Hub {
	return &Hub{
		connections: make(map[uuid.UUID]map[string]*Connection),
	}
}

// =============================================================================
// CONNECTION MANAGEMENT
// =============================================================================

// Register adds a new connection to the hub
func (h *Hub) Register(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[conn.WorkspaceID] == nil {
		h.connections[conn.WorkspaceID] = make(map[string]*Connection)
	}
	h.connections[conn.WorkspaceID][conn.ID] = conn

	logger.Info("WebSocket connection registered",
		zap.String("connection_id", conn.ID),
		zap.String("workspace_id", conn.WorkspaceID.String()),
		zap.String("user_id", conn.UserID.String()))
}

// Unregister removes a connection from the hub
func (h *Hub) Unregister(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if conns, ok := h.connections[conn.WorkspaceID]; ok {
		if _, exists := conns[conn.ID]; exists {
			delete(conns, conn.ID)
			
			// Clean up empty workspace map
			if len(conns) == 0 {
				delete(h.connections, conn.WorkspaceID)
			}

			logger.Info("WebSocket connection unregistered",
				zap.String("connection_id", conn.ID),
				zap.String("workspace_id", conn.WorkspaceID.String()))
		}
	}
}

// GetConnection retrieves a connection by workspace and connection ID
func (h *Hub) GetConnection(workspaceID uuid.UUID, connID string) *Connection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if conns, ok := h.connections[workspaceID]; ok {
		return conns[connID]
	}
	return nil
}

// GetWorkspaceConnections retrieves all connections for a workspace
func (h *Hub) GetWorkspaceConnections(workspaceID uuid.UUID) []*Connection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var result []*Connection
	if conns, ok := h.connections[workspaceID]; ok {
		for _, conn := range conns {
			result = append(result, conn)
		}
	}
	return result
}

// GetConnectionCount returns the total number of active connections
func (h *Hub) GetConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, conns := range h.connections {
		count += len(conns)
	}
	return count
}

// GetWorkspaceConnectionCount returns connections for a specific workspace
func (h *Hub) GetWorkspaceConnectionCount(workspaceID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if conns, ok := h.connections[workspaceID]; ok {
		return len(conns)
	}
	return 0
}

// CloseWorkspaceConnections closes all connections for a workspace
func (h *Hub) CloseWorkspaceConnections(workspaceID uuid.UUID) {
	h.mu.Lock()
	conns := h.connections[workspaceID]
	delete(h.connections, workspaceID)
	h.mu.Unlock()

	for _, conn := range conns {
		close(conn.Done)
		conn.Conn.Close()
	}

	logger.Info("Closed all connections for workspace",
		zap.String("workspace_id", workspaceID.String()),
		zap.Int("count", len(conns)))
}

// =============================================================================
// GLOBAL HUB INSTANCE
// =============================================================================

var globalHub *Hub
var hubOnce sync.Once

// GetHub returns the global hub instance
func GetHub() *Hub {
	hubOnce.Do(func() {
		globalHub = NewHub()
	})
	return globalHub
}
