// =============================================================================
// Package: websocket
// File: types.go
// =============================================================================
//
// PURPOSE:
// Defines message types for WebSocket communication between browser and server.
//
// MESSAGE FLOW:
// Browser (xterm.js) ←→ WebSocket ←→ API Server ←→ PTY ←→ Container
//
// =============================================================================

package websocket

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// =============================================================================
// MESSAGE TYPES
// =============================================================================

const (
	// Client → Server message types
	MessageTypeInput  = "input"  // Terminal input (keystrokes)
	MessageTypeResize = "resize" // Terminal resize event
	MessageTypePing   = "ping"   // Keep-alive ping

	// Server → Client message types
	MessageTypeOutput = "output" // Terminal output
	MessageTypePong   = "pong"   // Keep-alive pong
	MessageTypeError  = "error"  // Error message
	MessageTypeClose  = "close"  // Connection closing
)

// =============================================================================
// CLIENT → SERVER MESSAGES
// =============================================================================

// ClientMessage represents a message from the browser to the server
type ClientMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// InputMessage contains terminal input data
type InputMessage struct {
	Data string `json:"data"` // Raw terminal input (keystrokes)
}

// ResizeMessage contains terminal dimensions
type ResizeMessage struct {
	Cols int `json:"cols"` // Number of columns
	Rows int `json:"rows"` // Number of rows
}

// =============================================================================
// SERVER → CLIENT MESSAGES
// =============================================================================

// ServerMessage represents a message from the server to the browser
type ServerMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

// OutputMessage contains terminal output data
type OutputMessage struct {
	Data string `json:"data"` // Raw terminal output
}

// ErrorMessage contains error information
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// =============================================================================
// TERMINAL SESSION
// =============================================================================

// TerminalSession represents an active terminal session
type TerminalSession struct {
	ID          string    `json:"id"`           // Session ID
	WorkspaceID uuid.UUID `json:"workspace_id"` // Associated workspace
	UserID      uuid.UUID `json:"user_id"`      // Owner user
	PodName     string    `json:"pod_name"`     // Kubernetes pod name
	Shell       string    `json:"shell"`        // Shell type (bash, sh, zsh)
	Cols        int       `json:"cols"`         // Terminal columns
	Rows        int       `json:"rows"`         // Terminal rows
	CreatedAt   time.Time `json:"created_at"`   // Session start time
}

// DefaultTerminalSize returns default terminal dimensions
func DefaultTerminalSize() (cols, rows int) {
	return 120, 40
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// NewOutputMessage creates a new output message
func NewOutputMessage(data string) ServerMessage {
	return ServerMessage{
		Type: MessageTypeOutput,
		Data: OutputMessage{Data: data},
	}
}

// NewErrorMessage creates a new error message
func NewErrorMessage(code, message string) ServerMessage {
	return ServerMessage{
		Type: MessageTypeError,
		Data: ErrorMessage{Code: code, Message: message},
	}
}

// NewPongMessage creates a pong response
func NewPongMessage() ServerMessage {
	return ServerMessage{
		Type: MessageTypePong,
	}
}

// NewCloseMessage creates a close message
func NewCloseMessage(reason string) ServerMessage {
	return ServerMessage{
		Type: MessageTypeClose,
		Data: map[string]string{"reason": reason},
	}
}

// ParseInputMessage parses an input message from raw JSON
func ParseInputMessage(data json.RawMessage) (*InputMessage, error) {
	var msg InputMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ParseResizeMessage parses a resize message from raw JSON
func ParseResizeMessage(data json.RawMessage) (*ResizeMessage, error) {
	var msg ResizeMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
