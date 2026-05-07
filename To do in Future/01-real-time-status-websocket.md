# Real-time Status Updates via WebSocket

> **Priority**: Medium  
> **Complexity**: Medium  
> **Current Workaround**: Polling every 3 seconds when workspace is in transitional state

---

## Current Implementation (Polling)

### Frontend (`apps/web/src/hooks/use-workspaces.ts`)
- Uses React Query's `refetchInterval` 
- Polls every 3 seconds when any workspace has `status: "creating"` or `status: "stopping"`
- Stops polling when all workspaces reach stable states

### Backend (`apps/api/internal/services/workspace.go`)
- `syncWorkspaceStatusFromK8s()` method fetches K8s CR status on each request
- Updates database if status changed
- Called in `List()` and `GetByID()` methods

---

## Future Implementation (WebSocket)

### Documented in `docs/03-features-and-user-flows.md`

```
wss://api.devopsee.io/ws/status/:workspaceId
├── Connect: Subscribe to workspace status
├── Message types:
│   ├── { type: "status", status: "running" | "stopped" | "error" }
│   ├── { type: "metrics", cpu: 45, memory: 512, disk: 1024 }
│   └── { type: "port", port: 3000, url: "https://..." }
└── Close: Unsubscribe
```

### Architecture (from docs)

```
┌─────────────────────────────────────────────────────────────────┐
│                           BROWSER                                │
│  ┌───────────────────┐  ┌───────────────────┐                   │
│  │  Terminal Client  │  │  Status Client    │                   │
│  │  (xterm.js)       │  │  (React Query)    │                   │
│  └─────────┬─────────┘  └───────────┬───────┘                   │
│            │ WebSocket              │ WebSocket                  │
└────────────┼────────────────────────┼────────────────────────────┘
             │                        │
┌────────────▼────────────────────────▼────────────────────────────┐
│                       API GATEWAY (Go)                           │
│  ┌─────────────────────────────────────────────────────────┐     │
│  │              WebSocket Hub (gorilla/websocket)          │     │
│  │  ┌─────────────────┐  ┌─────────────────────┐           │     │
│  │  │TerminalHandler  │  │  StatusHandler      │           │     │
│  │  └─────────────────┘  └─────────────────────┘           │     │
│  └─────────────────────────────────────────────────────────┘     │
└──────────────────────────────────────────────────────────────────┘
```

---

## Implementation Steps

### Backend

1. **Create WebSocket Hub** (`internal/websocket/hub.go`)
   ```go
   type Hub struct {
       clients    map[*Client]bool
       broadcast  chan []byte
       register   chan *Client
       unregister chan *Client
   }
   ```

2. **Create Status Handler** (`internal/websocket/status.go`)
   - Subscribe to K8s watch events for workspace CRs
   - Push status updates to connected clients

3. **Add WebSocket Route** (`internal/router/router.go`)
   ```go
   app.Get("/ws/status/:workspaceId", websocket.New(statusHandler))
   ```

4. **Watch K8s Events** 
   - Use `client-go` informers to watch workspace CR changes
   - On status change, broadcast to WebSocket clients

### Frontend

1. **Create WebSocket Hook** (`hooks/use-workspace-status.ts`)
   ```typescript
   export function useWorkspaceStatus(workspaceId: string) {
     const [status, setStatus] = useState<WorkspaceStatus>();
     
     useEffect(() => {
       const ws = new WebSocket(`wss://api.devopsee.io/ws/status/${workspaceId}`);
       ws.onmessage = (event) => {
         const data = JSON.parse(event.data);
         if (data.type === 'status') {
           setStatus(data.status);
         }
       };
       return () => ws.close();
     }, [workspaceId]);
     
     return status;
   }
   ```

2. **Integrate with React Query**
   - Update query cache when WebSocket receives status update
   - Remove polling when WebSocket is connected

---

## Benefits

| Aspect | Polling (Current) | WebSocket (Future) |
|--------|-------------------|-------------------|
| Latency | 0-3 seconds | ~100ms |
| Server Load | Higher (repeated requests) | Lower (push-based) |
| Network | More traffic | Less traffic |
| Complexity | Simple | Medium |

---

## Dependencies

- `github.com/gofiber/contrib/websocket` (already in go.mod)
- `socket.io-client` or native WebSocket on frontend

---

## When to Implement

Consider implementing when:
1. User count grows (polling becomes expensive)
2. Real-time metrics display is needed
3. Collaborative features are added
