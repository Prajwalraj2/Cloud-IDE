# Port Detection Optimization Plan

> **Status**: Future Enhancement
> **Priority**: High (for production scalability)
> **Date Added**: May 13, 2026

---

## Current Implementation

### How It Works Now (Polling)

```
┌──────────────┐     every 15 seconds      ┌──────────────┐
│   Frontend   │ ─────────────────────────▶│   Backend    │
│ (preview-pane)│  GET /workspaces/:id/ports│  (Go API)    │
└──────────────┘                           └──────────────┘
                                                  │
                                                  │ kubectl exec
                                                  ▼
                                           ┌──────────────┐
                                           │  Pod         │
                                           │  ss -tlnp    │
                                           └──────────────┘
```

### Files Involved

| File | Purpose |
|------|---------|
| `apps/web/src/components/ide/preview/preview-pane.tsx` | Polls every 15 seconds |
| `apps/api/internal/services/ports.go` | Executes `kubectl exec ... ss -tlnp` |
| `apps/api/internal/handlers/ports.go` | REST endpoint handler |

### Code Locations

**Frontend Polling (preview-pane.tsx):**
```typescript
// Refresh ports every 15 seconds
intervalRef.current = setInterval(fetchPorts, 15000);
```

**Backend Port Scan (ports.go):**
```go
cmd := exec.CommandContext(execCtx, "kubectl", "exec",
    podName, "-n", s.namespace, "-c", "workspace",
    "--", "ss", "-tlnp",
)
```

---

## Problem: Scalability

### Current Load Analysis

| Users | Requests/sec | kubectl exec/sec | Load |
|-------|-------------|------------------|------|
| 10    | 0.67        | 0.67             | Low |
| 100   | 6.67        | 6.67             | Medium |
| 1,000 | 66.67       | 66.67            | **High** |
| 10,000| 666.67      | 666.67           | **Critical** |

### Why kubectl exec is Expensive

Each `kubectl exec` call:
1. Opens a new connection to Kubernetes API server
2. Creates a new exec session via SPDY/WebSocket
3. Spawns a process inside the container
4. Waits for output
5. Closes the connection

**This is fundamentally inefficient for polling!**

---

## Solution Options

### Option 1: WebSocket Push (Recommended)

**Instead of polling, push port changes to frontend.**

```
┌──────────────┐                           ┌──────────────┐
│   Frontend   │◄──────WebSocket──────────▶│   Backend    │
│              │  "ports_update" events    │              │
└──────────────┘                           └──────────────┘
                                                  │
                                           One connection per
                                           workspace (shared)
                                                  │
                                                  ▼
                                           ┌──────────────┐
                                           │  Pod         │
                                           │  (agent or   │
                                           │   periodic)  │
                                           └──────────────┘
```

**Benefits:**
- No repeated polling requests
- Instant updates when ports change
- Much lower server load
- Better user experience

**Implementation:**

```go
// apps/api/internal/websocket/ports.go

type PortsHandler struct {
    clients    map[string]map[*websocket.Conn]bool // workspaceID -> connections
    portCache  map[string][]PortInfo              // workspaceID -> cached ports
    mu         sync.RWMutex
}

// Client connects to WebSocket
func (h *PortsHandler) HandleConnection(c *websocket.Conn, workspaceID string) {
    h.addClient(workspaceID, c)
    defer h.removeClient(workspaceID, c)
    
    // Send current ports immediately
    ports := h.getPortsForWorkspace(workspaceID)
    c.WriteJSON(PortsUpdate{Type: "ports", Ports: ports})
    
    // Keep connection alive, wait for close
    for {
        _, _, err := c.ReadMessage()
        if err != nil {
            break
        }
    }
}

// Background goroutine scans ports periodically
func (h *PortsHandler) StartPortScanner() {
    ticker := time.NewTicker(10 * time.Second)
    for range ticker.C {
        h.mu.RLock()
        workspaces := make([]string, 0, len(h.clients))
        for wsID := range h.clients {
            workspaces = append(workspaces, wsID)
        }
        h.mu.RUnlock()
        
        for _, wsID := range workspaces {
            newPorts := h.scanPorts(wsID)
            if h.portsChanged(wsID, newPorts) {
                h.portCache[wsID] = newPorts
                h.broadcastToWorkspace(wsID, PortsUpdate{
                    Type:  "ports",
                    Ports: newPorts,
                })
            }
        }
    }
}
```

**Frontend:**
```typescript
// apps/web/src/hooks/usePortsWebSocket.ts

export function usePortsWebSocket(workspaceId: string) {
    const [ports, setPorts] = useState<PortInfo[]>([]);
    const wsRef = useRef<WebSocket | null>(null);
    
    useEffect(() => {
        const ws = new WebSocket(
            `ws://localhost:8081/api/v1/workspaces/${workspaceId}/ports/ws`
        );
        
        ws.onmessage = (event) => {
            const data = JSON.parse(event.data);
            if (data.type === 'ports') {
                setPorts(data.ports);
            }
        };
        
        wsRef.current = ws;
        return () => ws.close();
    }, [workspaceId]);
    
    return ports;
}
```

---

### Option 2: Server-Side Caching

**Cache port scan results, refresh periodically per workspace.**

```go
type PortCache struct {
    mu    sync.RWMutex
    cache map[string]CachedPorts
}

type CachedPorts struct {
    Ports     []PortInfo
    ScannedAt time.Time
}

func (c *PortCache) GetOrScan(ctx context.Context, workspaceID string) []PortInfo {
    c.mu.RLock()
    if cached, ok := c.cache[workspaceID]; ok {
        if time.Since(cached.ScannedAt) < 10*time.Second {
            c.mu.RUnlock()
            return cached.Ports // Return cached
        }
    }
    c.mu.RUnlock()
    
    // Actually scan
    ports := scanPortsFromPod(ctx, workspaceID)
    
    c.mu.Lock()
    c.cache[workspaceID] = CachedPorts{
        Ports:     ports,
        ScannedAt: time.Now(),
    }
    c.mu.Unlock()
    
    return ports
}
```

**Benefits:**
- Simple to implement
- Reduces duplicate scans for same workspace
- Works with existing polling frontend

**Drawbacks:**
- Still requires polling from frontend
- Still runs kubectl exec (just less frequently)

---

### Option 3: Container Agent (Best for Enterprise)

**Deploy a lightweight agent inside each workspace container.**

```
┌──────────────┐                           ┌──────────────┐
│   Frontend   │◄──────WebSocket──────────▶│   Backend    │
└──────────────┘                           └──────────────┘
                                                  │
                                           gRPC/WebSocket
                                                  │
                                                  ▼
                                           ┌──────────────┐
                                           │  Workspace   │
                                           │  Container   │
                                           │ ┌──────────┐ │
                                           │ │  Agent   │ │
                                           │ │ (Go bin) │ │
                                           │ └──────────┘ │
                                           └──────────────┘
```

**Agent watches:**
- Port bindings (via netlink or polling /proc/net/tcp)
- File changes (via inotify)
- Process list

**Agent reports:**
- Port changes immediately
- File save events
- Terminal output

**Benefits:**
- Real-time updates
- No kubectl exec overhead
- Can watch files for hot reload
- Can provide CPU/memory metrics

**Implementation Outline:**

```go
// containers/workspace-agent/main.go

func main() {
    server := grpc.NewServer()
    
    // Port watcher
    go watchPorts(func(ports []Port) {
        broadcast("ports_changed", ports)
    })
    
    // File watcher
    go watchFiles("/home/coder/workspace", func(event FileEvent) {
        broadcast("file_changed", event)
    })
    
    // Start gRPC server
    server.Serve(lis)
}
```

---

## Recommended Implementation Path

### Phase 1: Server-Side Caching (1-2 hours)
Low effort, immediate improvement.

1. Add `PortCache` struct to `services/ports.go`
2. Cache results for 10 seconds per workspace
3. Multiple frontend requests get cached response

### Phase 2: WebSocket Push (1-2 days)
Medium effort, significant improvement.

1. Create `websocket/ports.go` handler
2. Add WebSocket endpoint `/workspaces/:id/ports/ws`
3. Create `usePortsWebSocket` React hook
4. Update `preview-pane.tsx` to use WebSocket
5. Background goroutine scans only workspaces with active connections

### Phase 3: Container Agent (1-2 weeks)
High effort, enterprise-grade solution.

1. Design agent protocol (gRPC recommended)
2. Build lightweight Go agent binary
3. Add agent to Dockerfile (auto-starts with container)
4. Implement port watching via netlink/proc
5. Implement file watching via inotify
6. Add agent communication to backend API

---

## Files to Create/Modify

### Phase 1: Caching

```
apps/api/internal/services/
├── ports.go          # Add PortCache
└── ports_cache.go    # Cache implementation (new)
```

### Phase 2: WebSocket

```
apps/api/internal/websocket/
├── terminal.go       # Existing
└── ports.go          # New - WebSocket handler

apps/api/internal/router/
└── router.go         # Add WebSocket route

apps/web/src/hooks/
└── usePortsWebSocket.ts  # New hook

apps/web/src/components/ide/preview/
└── preview-pane.tsx  # Use WebSocket instead of polling
```

### Phase 3: Agent

```
containers/workspace-agent/
├── main.go           # Agent entry point
├── ports.go          # Port watching
├── files.go          # File watching
├── grpc/             # gRPC definitions
└── Dockerfile        # Build agent binary

containers/workspace-base/
└── Dockerfile        # Add agent to image

apps/api/internal/services/
└── agent_client.go   # gRPC client to agent
```

---

## Load Comparison

| Approach | 1,000 users | CPU Usage | Network | Latency |
|----------|-------------|-----------|---------|---------|
| Current (polling) | 66 req/s | High | High | 15s |
| Caching | 66 req/s | Medium | High | 15s |
| WebSocket | ~0 req/s* | Low | Low | <1s |
| Agent | ~0 req/s* | Very Low | Very Low | <100ms |

*Only scan workspaces with active connections, push on change

---

## Testing

1. **Load Test**: Simulate 100+ concurrent users
2. **Latency Test**: Measure time from `npm start` to port appearing
3. **Memory Test**: Verify no memory leaks in caching
4. **Reconnection Test**: WebSocket reconnects after disconnect

---

## Dependencies

```bash
# For WebSocket (already have gorilla/websocket)
# No new dependencies needed for Phase 1-2

# For Phase 3 (Agent)
go get google.golang.org/grpc
go get github.com/fsnotify/fsnotify  # File watching
```
