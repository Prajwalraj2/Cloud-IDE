# DevOpsee Custom IDE - Implementation Plan

> **Decision**: Build a full custom IDE experience (like CodeSandbox) instead of embedding code-server.
> **Date**: May 8, 2026

---

## Table of Contents

1. [Overview](#overview)
2. [Research Findings](#research-findings)
3. [Architecture Decisions](#architecture-decisions)
4. [Component Breakdown](#component-breakdown)
5. [Backend API Plan](#backend-api-plan)
6. [Frontend Component Plan](#frontend-component-plan)
7. [Implementation Phases](#implementation-phases)

---

## Overview

### Goal
Build a production-grade custom IDE experience with:
- Monaco Editor (VS Code's editor engine)
- xterm.js Terminal (WebSocket to backend)
- Custom File Explorer (API-driven)
- Preview Pane (iframe for running apps)
- Resizable panel layout

### Visual Layout

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  DEVOPSEE IDE                                                                   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │  HEADER BAR                                                              │   │
│  │  [Logo] [Workspace: my-project ▾] [Run ▶] [Share] [Settings] [← Back]    │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  ┌──────────┬────────────────────────────────────┬─────────────────────────┐   │
│  │          │                                    │                         │   │
│  │  FILE    │         CODE EDITOR                │      PREVIEW            │   │
│  │  TREE    │         (Monaco)                   │      PANE               │   │
│  │          │                                    │                         │   │
│  │  📁 src  │  [index.ts] [App.tsx] [styles.css] │  ┌─────────────────┐   │   │
│  │   └📄    │  ─────────────────────────────────  │  │                 │   │   │
│  │   └📄    │  1│ import React from 'react';     │  │   Live Preview  │   │   │
│  │  📁 pub  │  2│                                │  │                 │   │   │
│  │  📄 pkg  │  3│ export function App() {        │  │   Hello World   │   │   │
│  │          │  4│   return <h1>Hello</h1>;       │  │                 │   │   │
│  │          │  5│ }                              │  └─────────────────┘   │   │
│  │          │                                    │                         │   │
│  ├──────────┴────────────────────────────────────┴─────────────────────────┤   │
│  │  TERMINAL PANEL                                                    [+]  │   │
│  │  ────────────────────────────────────────────────────────────────────── │   │
│  │  [bash] [node] [+]                                                      │   │
│  │  user@workspace:~/project$ npm run dev                                  │   │
│  │  > vite                                                                 │   │
│  │  VITE v5.0.0  ready in 300ms                                           │   │
│  │  ➜  Local:   http://localhost:5173/                                    │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │  STATUS BAR                                                              │   │
│  │  TypeScript │ UTF-8 │ LF │ Ln 4, Col 12 │ Connected 🟢 │ 2 Problems     │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## Research Findings

### How Gitpod Works (Open Source Reference)

Gitpod follows a **microservices architecture** built on Kubernetes:

**Core Services:**
- **Workspace Manager** – Orchestrates workspace lifecycle
- **Workspace Daemon** – Manages workspace resources and file system operations
- **Content Service** – Manages file content, git operations, and synchronization
- **IDE Service** – Manages IDE instances
- **Proxy** – Routes traffic to workspaces

**Communication:**
- WebSocket for terminal/files via **RPC calls**
- **Management connection** provides access to filesystem and terminals
- **Extension connection** creates remote extension host process

### How CodeSandbox Works

- Persistent file system at `/project/workspace`
- SDK provides Node.js fs module-like API for file operations
- Files are persisted between reboots
- Hibernation/shutdown creates commits to track filesystem state
- Agent-based approach for fast file operations

---

## Architecture Decisions

### 1. Terminal Approach: **Option A - API Server as Proxy**

```
┌──────────────┐   WebSocket   ┌─────────────┐    kubectl exec -it    ┌──────────────┐
│   Browser    │ ◀──────────▶  │  API Server │ ◀─────────────────────▶│  Workspace   │
│  (xterm.js)  │               │    (Go)     │      PTY Session       │    Pod       │
└──────────────┘               └─────────────┘                        └──────────────┘
```

**Rationale:**
- Similar to how Gitpod works (management connection → container)
- API server maintains control over all connections
- Easier to add authentication, rate limiting, logging
- No need to expose additional ports from pods

### 2. File Operations: **Option A - kubectl exec (MVP)**

```
Browser                  API Server                 Workspace Pod
   │                         │                           │
   │ GET /files?path=/src    │                           │
   │────────────────────────▶│                           │
   │                         │ kubectl exec -- ls /src   │
   │                         │──────────────────────────▶│
   │                         │◀──────────────────────────│
   │◀────────────────────────│                           │
```

**Rationale:**
- Simpler to implement (no agent needed in pods)
- Works with existing container images
- Good enough for MVP
- Can upgrade to agent-based approach later if performance becomes an issue

**Future Enhancement (Option B - Agent):**
- Add a lightweight file agent to container images
- Communicates via gRPC or WebSocket
- Much faster for large file operations

### 3. Preview URL: **Use Existing Ingress**

The workspace already has an ingress URL:
```
http://ws-abc123-my-project.127.0.0.1.nip.io
```

For MVP:
- Use the existing ingress URL
- Let users access their app directly

Future Enhancement:
- Port-specific ingresses: `http://5173-ws-abc123.127.0.0.1.nip.io`
- Proxy through API server for additional control

---

## Component Breakdown

### Frontend Libraries

| Component | Library | Purpose |
|-----------|---------|---------|
| **Layout Manager** | `react-resizable-panels` | Resizable split panes |
| **Code Editor** | `@monaco-editor/react` | VS Code's editor engine |
| **Terminal** | `xterm` + `xterm-addon-fit` | Terminal emulator |
| **File Tree** | Custom + `lucide-react` | File explorer |
| **Preview Pane** | iframe | Live app preview |
| **Tabs** | Custom | Editor tabs management |
| **Command Palette** | `cmdk` | Cmd+K actions |

### Libraries to Install

```bash
# Monaco Editor
npm install @monaco-editor/react monaco-editor

# Terminal
npm install xterm xterm-addon-fit xterm-addon-web-links

# Resizable Panels
npm install react-resizable-panels

# Command Palette
npm install cmdk

# File Icons (optional)
npm install file-icons-js
```

### State Management (Zustand)

| Store | Purpose |
|-------|---------|
| `workspace-store` | Current workspace, connection status |
| `editor-store` | Open files, active tab, unsaved changes |
| `terminal-store` | Terminal sessions, output |
| `file-tree-store` | File tree state, expanded folders |

---

## Backend API Plan

### Currently Implemented ✅

| Endpoint | Method | Status |
|----------|--------|--------|
| `/auth/register` | POST | ✅ Done |
| `/auth/login` | POST | ✅ Done |
| `/auth/logout` | POST | ✅ Done |
| `/auth/refresh` | POST | ✅ Done |
| `/auth/me` | GET | ✅ Done |
| `/workspaces` | GET | ✅ Done |
| `/workspaces` | POST | ✅ Done |
| `/workspaces/:id` | GET | ✅ Done |
| `/workspaces/:id` | PATCH | ✅ Done |
| `/workspaces/:id` | DELETE | ✅ Done |
| `/workspaces/:id/start` | POST | ✅ Done |
| `/workspaces/:id/stop` | POST | ✅ Done |

### Files API (To Implement)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/workspaces/:id/files` | GET | List files in directory (query: `?path=/src`) |
| `/workspaces/:id/files/*path` | GET | Read file content |
| `/workspaces/:id/files/*path` | PUT | Write/create file |
| `/workspaces/:id/files/*path` | DELETE | Delete file/folder |
| `/workspaces/:id/files/mkdir` | POST | Create directory |
| `/workspaces/:id/files/move` | POST | Move/rename file |

### Terminal WebSocket (To Implement)

| Endpoint | Type | Purpose |
|----------|------|---------|
| `/ws/terminal/:workspaceId` | WebSocket | Terminal PTY session |

**Message Types:**
```json
// Input (browser → server)
{ "type": "input", "data": "ls -la\n" }

// Output (server → browser)
{ "type": "output", "data": "total 12\ndrwxr-xr-x..." }

// Resize (browser → server)
{ "type": "resize", "cols": 120, "rows": 40 }

// Ping/Pong (keepalive)
{ "type": "ping" } / { "type": "pong" }
```

### Status WebSocket (Future)

| Endpoint | Type | Purpose |
|----------|------|---------|
| `/ws/status/:workspaceId` | WebSocket | Real-time status updates |
| `/ws/files/:workspaceId` | WebSocket | File change notifications |

---

## Frontend Component Plan

### File Structure

```
apps/web/src/
├── app/
│   └── workspace/
│       └── [id]/
│           └── page.tsx              # IDE page entry
│
├── components/
│   └── ide/
│       ├── ide-layout.tsx            # Main IDE container
│       ├── header/
│       │   ├── ide-header.tsx        # Top bar with actions
│       │   └── workspace-selector.tsx
│       ├── sidebar/
│       │   ├── sidebar.tsx           # Left sidebar container
│       │   ├── file-tree.tsx         # File explorer
│       │   ├── file-node.tsx         # Single file/folder item
│       │   └── file-icons.tsx        # Icon mappings
│       ├── editor/
│       │   ├── editor-area.tsx       # Editor container
│       │   ├── editor-tabs.tsx       # Tab bar
│       │   ├── code-editor.tsx       # Monaco wrapper
│       │   └── welcome-tab.tsx       # Welcome/empty state
│       ├── terminal/
│       │   ├── terminal-panel.tsx    # Terminal container
│       │   ├── terminal-tabs.tsx     # Terminal tab bar
│       │   └── terminal-instance.tsx # Single terminal
│       ├── preview/
│       │   ├── preview-panel.tsx     # Preview container
│       │   └── preview-toolbar.tsx   # URL bar, refresh, etc.
│       └── statusbar/
│           └── status-bar.tsx        # Bottom status bar
│
├── hooks/
│   ├── use-workspace-files.ts        # File operations
│   ├── use-terminal.ts               # Terminal WebSocket
│   ├── use-file-content.ts           # Read/write files
│   └── use-websocket.ts              # WebSocket connection
│
├── stores/
│   ├── editor-store.ts               # Editor state
│   ├── terminal-store.ts             # Terminal state
│   └── file-tree-store.ts            # File tree state
│
├── lib/
│   ├── api/
│   │   └── files.ts                  # File API calls
│   ├── socket/
│   │   └── terminal-socket.ts        # Terminal WebSocket
│   └── utils/
│       ├── file-icons.ts             # File icon mappings
│       └── language-detection.ts     # Detect file language
│
└── types/
    ├── file.ts                       # File/Folder types
    └── terminal.ts                   # Terminal types
```

### Backend File Structure

```
apps/api/internal/
├── handlers/
│   ├── files.go              # NEW: File operations handler
│   └── workspace.go          # Existing
├── services/
│   ├── files.go              # NEW: File service (kubectl exec wrapper)
│   └── workspace.go          # Existing
├── websocket/
│   ├── hub.go                # NEW: WebSocket hub
│   ├── terminal.go           # NEW: Terminal handler
│   └── types.go              # NEW: Message types
└── router/
    └── router.go             # Add file routes
```

---

## Implementation Phases

### Phase 1: File System API (Backend) ⬅️ CURRENT

**Files to create:**
- `apps/api/internal/handlers/files.go`
- `apps/api/internal/services/files.go`
- Update `apps/api/internal/router/router.go`

**Endpoints:**
- `GET /workspaces/:id/files` - List directory
- `GET /workspaces/:id/files/*` - Read file
- `PUT /workspaces/:id/files/*` - Write file
- `DELETE /workspaces/:id/files/*` - Delete
- `POST /workspaces/:id/files/mkdir` - Create directory
- `POST /workspaces/:id/files/move` - Move/rename

### Phase 2: Terminal WebSocket (Backend)

**Files to create:**
- `apps/api/internal/websocket/hub.go`
- `apps/api/internal/websocket/terminal.go`
- `apps/api/internal/websocket/types.go`

**Features:**
- WebSocket connection handling
- PTY session via kubectl exec
- Input/output relay
- Terminal resize support

### Phase 3: IDE Shell (Frontend)

**Features:**
- Create `/workspace/[id]` page
- Set up resizable panel layout
- Add IDE header with back button
- Basic file tree (connected to API)
- Monaco editor (single file)

### Phase 4: Terminal Integration (Frontend)

**Features:**
- xterm.js integration
- WebSocket connection
- Multiple terminal tabs
- Terminal resize handling

### Phase 5: Polish & Preview

**Features:**
- Preview pane with iframe
- Status bar
- Command palette (Cmd+K)
- Keyboard shortcuts
- File icons
- Syntax highlighting themes

---

## Look & Feel

### Dark Theme (Default)

| Element | Color |
|---------|-------|
| Background | `#1e1e1e` (VS Code dark) |
| Sidebar | `#252526` |
| Editor | `#1e1e1e` |
| Terminal | `#1e1e1e` |
| Accent | `#007acc` (VS Code blue) |
| Text | `#cccccc` |
| Active Tab | `#1e1e1e` |
| Inactive Tab | `#2d2d2d` |

### Features

- Smooth panel resizing with drag handles
- File icons based on extension (JS, TS, JSON, etc.)
- Syntax highlighting for all major languages
- Git status indicators (modified, untracked) - future
- Breadcrumb navigation
- Split editor support - future
- Find & Replace (Cmd+F, Cmd+H)
- Auto-save with debounce

---

## Technical Notes

### How kubectl exec Works for Files

```go
// List directory
cmd := exec.Command("kubectl", "exec", podName, "-n", namespace, "--", "ls", "-la", path)

// Read file
cmd := exec.Command("kubectl", "exec", podName, "-n", namespace, "--", "cat", filePath)

// Write file (using stdin)
cmd := exec.Command("kubectl", "exec", "-i", podName, "-n", namespace, "--", "tee", filePath)
cmd.Stdin = bytes.NewReader(content)

// Delete file
cmd := exec.Command("kubectl", "exec", podName, "-n", namespace, "--", "rm", "-rf", filePath)

// Create directory
cmd := exec.Command("kubectl", "exec", podName, "-n", namespace, "--", "mkdir", "-p", dirPath)
```

### How Terminal WebSocket Works

```go
// Create PTY session
cmd := exec.Command("kubectl", "exec", "-it", podName, "-n", namespace, "--", "/bin/bash")
pty, _ := pty.Start(cmd)

// Relay input (WebSocket → PTY)
go io.Copy(pty, wsReader)

// Relay output (PTY → WebSocket)
go io.Copy(wsWriter, pty)
```

---

## Next Steps

1. ✅ Document the plan (this file)
2. 🔄 Implement File System API (backend)
3. ⏳ Implement Terminal WebSocket (backend)
4. ⏳ Build Frontend IDE components
5. ⏳ Integration testing
6. ⏳ Polish and optimize
