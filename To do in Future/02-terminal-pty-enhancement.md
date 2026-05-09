# Terminal PTY Enhancement Plan

> **Status**: Future Enhancement
> **Priority**: Medium
> **Date Added**: May 9, 2026

---

## Current Limitation

The current terminal WebSocket implementation uses direct stdin/stdout piping instead of PTY (pseudo-terminal) because:
- PTY (`github.com/creack/pty`) only works on Unix systems (Linux/macOS)
- Development is happening on Windows where PTY is not supported

### What Doesn't Work Currently
- Terminal resize (Ctrl+W, window resize events)
- Full colored output
- Interactive programs (vim, nano, htop, less)
- Proper Ctrl+C interrupt handling
- Tab completion visual feedback

---

## Enhancement Plan

### Option 1: Conditional PTY (Recommended for MVP)

Detect OS at runtime and use PTY on Linux/macOS, pipes on Windows.

**Implementation:**

```go
// terminal.go
import (
    "runtime"
    "github.com/creack/pty"
)

func (h *TerminalHandler) runTerminalSession(conn *Connection, workspace *models.Workspace) {
    if runtime.GOOS == "windows" {
        h.runWithPipes(conn, workspace)  // Current implementation
    } else {
        h.runWithPTY(conn, workspace)    // Full PTY support
    }
}

func (h *TerminalHandler) runWithPTY(conn *Connection, workspace *models.Workspace) {
    args := []string{
        "exec", "-it", workspace.PodName,
        "-n", h.namespace,
        "--", "/bin/bash",
    }
    
    cmd := exec.Command("kubectl", args...)
    
    // Start with PTY
    ptmx, err := pty.Start(cmd)
    if err != nil {
        // Fallback to pipes
        h.runWithPipes(conn, workspace)
        return
    }
    defer ptmx.Close()
    
    // Set initial size
    pty.Setsize(ptmx, &pty.Winsize{Cols: 120, Rows: 40})
    
    // Handle resize messages
    // ... relay input/output via ptmx
}

func (h *TerminalHandler) handleResize(conn *Connection, ptmx *os.File, data json.RawMessage) {
    resizeMsg, _ := ParseResizeMessage(data)
    pty.Setsize(ptmx, &pty.Winsize{
        Cols: uint16(resizeMsg.Cols),
        Rows: uint16(resizeMsg.Rows),
    })
}
```

### Option 2: Kubernetes Client-Go Exec API (Production)

Use the official Kubernetes Go client instead of kubectl CLI.

**Benefits:**
- No dependency on kubectl binary
- Better error handling
- More efficient
- Works with remote clusters

**Implementation:**

```go
import (
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/remotecommand"
)

func (h *TerminalHandler) runWithK8sClient(conn *Connection, workspace *models.Workspace) {
    config, _ := rest.InClusterConfig() // or from kubeconfig
    clientset, _ := kubernetes.NewForConfig(config)
    
    req := clientset.CoreV1().RESTClient().Post().
        Resource("pods").
        Name(workspace.PodName).
        Namespace(h.namespace).
        SubResource("exec").
        Param("stdin", "true").
        Param("stdout", "true").
        Param("stderr", "true").
        Param("tty", "true").
        Param("command", "/bin/bash")
    
    exec, _ := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
    
    // Create resize channel for terminal resize
    resizeChan := make(chan remotecommand.TerminalSize)
    
    exec.StreamWithContext(ctx, remotecommand.StreamOptions{
        Stdin:             stdinReader,
        Stdout:            stdoutWriter,
        Stderr:            stderrWriter,
        Tty:               true,
        TerminalSizeQueue: &terminalSizeQueue{resizeChan},
    })
}

type terminalSizeQueue struct {
    ch chan remotecommand.TerminalSize
}

func (t *terminalSizeQueue) Next() *remotecommand.TerminalSize {
    size, ok := <-t.ch
    if !ok {
        return nil
    }
    return &size
}
```

### Option 3: Container Agent (Enterprise)

Deploy a lightweight agent inside workspace containers.

**Architecture:**
```
Browser ←─WebSocket─→ API Server ←─gRPC─→ Agent ←─PTY─→ Shell
                                           │
                                    (inside container)
```

**Benefits:**
- Full PTY support
- File watching
- Port forwarding
- Process management
- Much more efficient

**Agent would handle:**
- Terminal sessions with PTY
- File operations (faster than kubectl exec)
- Port forwarding
- Process listing
- Resource monitoring

---

## Implementation Steps

### Phase 1: Conditional PTY (1-2 days)
1. Add runtime.GOOS check
2. Implement `runWithPTY()` function
3. Add resize handler for PTY mode
4. Test on Linux/macOS

### Phase 2: Kubernetes Client-Go (2-3 days)
1. Replace kubectl CLI with client-go
2. Implement SPDY executor
3. Add terminal size queue
4. Handle reconnection

### Phase 3: Container Agent (1-2 weeks)
1. Design agent protocol (gRPC or WebSocket)
2. Build lightweight Go agent
3. Add agent to container images
4. Implement file operations via agent
5. Implement terminal via agent
6. Add health checks and reconnection

---

## Files to Modify

```
apps/api/internal/websocket/
├── terminal.go          # Add runWithPTY(), runWithK8sClient()
├── terminal_pty.go      # PTY-specific code (build tag: !windows)
├── terminal_pipes.go    # Pipes code (build tag: windows)
└── resize.go            # Terminal resize handling
```

---

## Testing

1. **Linux/macOS**: Full PTY support
   - Test vim, nano
   - Test terminal resize
   - Test Ctrl+C, Ctrl+Z
   - Test colored output (npm, git)

2. **Windows (development)**: Pipes fallback
   - Basic commands work
   - No resize support (expected)

---

## Dependencies

```bash
# For PTY (already installed, will be used on Linux)
go get github.com/creack/pty

# For Kubernetes client-go (if using Option 2)
go get k8s.io/client-go@latest
```
