# DevOpsee Frontend Implementation Plan
## Complete Guide for Building the Web Application

> This document outlines the comprehensive plan for building the Next.js frontend for DevOpsee Cloud IDE.

---

## Table of Contents
1. [Current State Summary](#current-state-summary)
2. [Tech Stack](#tech-stack)
3. [Implementation Phases](#implementation-phases)
4. [Folder Structure](#folder-structure)
5. [API Integration Map](#api-integration-map)
6. [Implementation Priority](#implementation-priority)
7. [Key Decisions](#key-decisions)

---

## Current State Summary

### Completed (Backend & DevOps)

| Component | Status | Description |
|-----------|--------|-------------|
| **API Gateway (Go)** | ✅ Done | Fiber-based REST API on port 8080 |
| **Authentication** | ✅ Done | JWT-based auth with register, login, logout, refresh |
| **Workspace CRUD** | ✅ Done | Create, Read, Update, Delete workspaces |
| **Workspace Lifecycle** | ✅ Done | Start/Stop workspace operations |
| **Kubernetes Operator** | ✅ Done | Custom controller for Workspace CRD |
| **Docker Images** | ✅ Done | Node.js, Python, React, Go workspace images |
| **PostgreSQL + Redis** | ✅ Done | Database and cache layer |

### API Endpoints Available

```
Authentication:
POST   /api/v1/auth/register     - Create new account
POST   /api/v1/auth/login        - Login and get JWT tokens
POST   /api/v1/auth/logout       - Invalidate tokens
POST   /api/v1/auth/refresh      - Refresh access token
GET    /api/v1/auth/me           - Get current user profile

Workspaces:
GET    /api/v1/workspaces        - List user's workspaces
POST   /api/v1/workspaces        - Create new workspace
GET    /api/v1/workspaces/:id    - Get workspace details
PATCH  /api/v1/workspaces/:id    - Update workspace
DELETE /api/v1/workspaces/:id    - Delete workspace
POST   /api/v1/workspaces/:id/start  - Start workspace
POST   /api/v1/workspaces/:id/stop   - Stop workspace
```

### To Build

- Complete `apps/web` Next.js frontend from scratch

---

## Tech Stack

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Next.js** | 14.x | React Framework | App Router, SSR, excellent DX |
| **React** | 18.x | UI Library | Industry standard, huge ecosystem |
| **TypeScript** | 5.x | Type Safety | Catch errors early, better DX |
| **TailwindCSS** | 3.x | Styling | Rapid development, consistent design |
| **shadcn/ui** | Latest | Component Library | Beautiful, accessible, customizable |
| **Zustand** | 4.x | Client State | Simple, performant, TypeScript-first |
| **TanStack Query** | 5.x | Server State | Caching, background updates |
| **Socket.io Client** | 4.x | Real-time | WebSocket with fallbacks |
| **xterm.js** | 5.x | Terminal | Full terminal in browser |
| **Monaco Editor** | Latest | Code Editor | Same engine as VS Code |
| **Framer Motion** | 10.x | Animations | Smooth, declarative animations |
| **react-hook-form** | 7.x | Forms | Performance, validation |
| **zod** | 3.x | Schema Validation | TypeScript-first validation |

---

## Implementation Phases

### Phase 1: Project Setup & Core Infrastructure

#### 1.1 Initialize Next.js Project
- Create Next.js 14 app with App Router
- TypeScript configuration
- TailwindCSS setup
- shadcn/ui initialization

#### 1.2 Project Structure
```
apps/web/
├── src/
│   ├── app/                    # Next.js 14 App Router
│   ├── components/             # UI Components
│   ├── hooks/                  # Custom React Hooks
│   ├── lib/                    # Utilities & API Client
│   ├── stores/                 # Zustand Stores
│   └── types/                  # TypeScript Types
├── public/                     # Static assets
├── tailwind.config.ts
├── next.config.mjs
├── package.json
└── Dockerfile
```

#### 1.3 Core Setup Tasks
- [x] Create Next.js project
- [ ] Configure TailwindCSS with custom theme
- [ ] Initialize shadcn/ui
- [ ] Setup ESLint & Prettier
- [ ] Create API client with axios
- [ ] Define TypeScript interfaces
- [ ] Setup React Query provider
- [ ] Create Zustand auth store
- [ ] Implement token management

---

### Phase 2: Authentication Pages

#### 2.1 Login Page (`/login`)
```typescript
Features:
- Email/password form with validation
- Error handling with toast notifications
- "Remember me" checkbox
- Link to register page
- OAuth buttons (GitHub, Google) - UI ready for future
- Redirect to dashboard on success
```

#### 2.2 Register Page (`/signup`)
```typescript
Features:
- Name, email, password form
- Password strength indicator
- Confirm password field
- Terms acceptance checkbox
- Link to login page
- Auto-login after successful registration
```

#### 2.3 Auth Layout
- Split layout (form on right, branding on left)
- Responsive design (single column on mobile)
- Consistent styling across auth pages

---

### Phase 3: Dashboard

#### 3.1 Dashboard Layout
```
┌─────────────────────────────────────────────────────────────┐
│  Header: Logo | Search | Notifications | User Dropdown      │
├───────────────┬─────────────────────────────────────────────┤
│               │                                             │
│   Sidebar     │              Main Content                   │
│               │                                             │
│  - Dashboard  │   ┌─────────────────────────────────────┐   │
│  - Workspaces │   │                                     │   │
│  - Settings   │   │       Page Content Here             │   │
│               │   │                                     │   │
│               │   └─────────────────────────────────────┘   │
│               │                                             │
└───────────────┴─────────────────────────────────────────────┘
```

#### 3.2 Dashboard Home (`/dashboard`)
- Welcome message with user name
- Quick stats (total workspaces, running, storage used)
- Quick actions card (Create Workspace)
- Recent workspaces (last 5)

#### 3.3 Workspaces List (`/dashboard/workspaces`)
```typescript
Features:
- Grid/List view toggle
- Workspace cards showing:
  - Name and template icon
  - Status badge (Running/Stopped/Creating/Error)
  - Last accessed timestamp
  - Quick actions (Start, Stop, Open, Delete)
- "Create Workspace" button
- Search and filter
- Pagination
- Empty state with CTA
```

#### 3.4 Create Workspace Dialog
```typescript
Fields:
- Workspace name (required)
- Template selection: Node.js, Python, Go, Rust, React, Java
- Source type: Template / GitHub Import
- Git URL (if GitHub selected)
- Branch (optional)
- Description (optional)

Behavior:
- Form validation
- Loading state during creation
- Progress indicator
- Redirect to workspace on success
```

---

### Phase 4: Workspace IDE View

#### 4.1 IDE Layout (`/workspace/[id]`)
```
┌─────────────────────────────────────────────────────────────────────┐
│  Workspace Header: Name | Status | Actions (Stop/Share) | Close    │
├───────────┬─────────────────────────────────────────┬───────────────┤
│           │                                         │               │
│  File     │            Code Editor                  │   Preview     │
│  Explorer │                                         │   Panel       │
│           │  ┌───────────────────────────────────┐  │   (optional)  │
│  ▼ src/   │  │  // index.js                     │  │               │
│    app.js │  │  const express = require(...)    │  │   [iframe]    │
│    ...    │  │                                  │  │               │
│           │  └───────────────────────────────────┘  │               │
│           ├─────────────────────────────────────────┤               │
│           │            Terminal Panel               │               │
│           │  $ npm run dev                          │               │
│           │  Server running on port 3000            │               │
└───────────┴─────────────────────────────────────────┴───────────────┘
```

#### 4.2 File Explorer Component
```typescript
Features:
- Tree view with expand/collapse
- File/folder icons by type
- Right-click context menu (New File, New Folder, Rename, Delete)
- Drag and drop (future)
- Search files (Cmd+P)
```

#### 4.3 Code Editor (Monaco)
```typescript
Features:
- Tab management for multiple files
- Syntax highlighting for all languages
- IntelliSense/autocomplete
- Find and replace
- Multiple cursors
- Minimap
- Theme support (VS Code themes)
```

#### 4.4 Terminal Panel (xterm.js)
```typescript
Features:
- Full PTY terminal via WebSocket
- Multiple terminal tabs
- Split terminal (horizontal/vertical)
- Copy/paste support
- Scrollback buffer (10,000 lines)
- Resize handling
- Search in terminal output
```

#### 4.5 Preview Panel
```typescript
Features:
- Iframe showing running application
- Port detection notification
- Open in new tab button
- Refresh button
- URL display
```

---

### Phase 5: Real-time & WebSocket Integration

#### 5.1 WebSocket Manager
```typescript
class WebSocketManager {
  connect(workspaceId: string): void
  disconnect(): void
  send(message: object): void
  onMessage(handler: (msg) => void): void
  onStatusChange(handler: (status) => void): void
}
```

#### 5.2 Terminal WebSocket
```
Endpoint: wss://api.devopsee.io/ws/terminal/{workspaceId}

Messages:
- { type: "input", data: "ls -la\n" }     → Send keystrokes
- { type: "output", data: "..." }         ← Receive output
- { type: "resize", cols: 120, rows: 40 } → Resize terminal
- { type: "ping" } / { type: "pong" }     ↔ Keep alive
```

#### 5.3 Workspace Status Updates
```typescript
Status transitions:
- creating → running (success)
- creating → error (failure)
- running → stopped (user action)
- stopped → running (user action)

Real-time metrics:
- CPU usage percentage
- Memory usage (MB)
- Storage used (MB)
```

---

### Phase 6: Settings & Profile

#### 6.1 Settings Layout (`/dashboard/settings`)
- Tab-based navigation
- Profile, Security, Preferences, Billing sections

#### 6.2 Profile Settings
- Update display name
- Update avatar (upload)
- View/change email
- Connected accounts (GitHub, Google)

#### 6.3 Security Settings
- Change password
- View active sessions
- Enable MFA (future)
- Delete account

#### 6.4 Editor Preferences
- Theme selection (Light/Dark/System)
- Editor font size
- Tab size (2/4 spaces)
- Keybindings (VS Code/Vim/Emacs)

---

### Phase 7: Polish & Enhancement

#### 7.1 Loading States
- Skeleton loaders for lists
- Spinners for actions
- Progress bars for long operations
- Optimistic updates

#### 7.2 Error Handling
- Error boundaries for crashes
- Toast notifications for errors
- Retry buttons
- Fallback UI

#### 7.3 Animations
- Page transitions
- Modal animations
- List item animations
- Micro-interactions

#### 7.4 Theme System
- Light/Dark mode
- System preference detection
- Persistent preference
- CSS variables for theming

---

## Folder Structure

```
apps/web/
├── src/
│   ├── app/
│   │   ├── (auth)/
│   │   │   ├── login/
│   │   │   │   └── page.tsx
│   │   │   ├── signup/
│   │   │   │   └── page.tsx
│   │   │   └── layout.tsx
│   │   ├── (dashboard)/
│   │   │   ├── dashboard/
│   │   │   │   ├── page.tsx
│   │   │   │   ├── workspaces/
│   │   │   │   │   └── page.tsx
│   │   │   │   └── settings/
│   │   │   │       └── page.tsx
│   │   │   └── layout.tsx
│   │   ├── workspace/
│   │   │   └── [id]/
│   │   │       └── page.tsx
│   │   ├── layout.tsx
│   │   ├── page.tsx
│   │   └── globals.css
│   │
│   ├── components/
│   │   ├── ui/                       # shadcn/ui components
│   │   │   ├── button.tsx
│   │   │   ├── input.tsx
│   │   │   ├── card.tsx
│   │   │   ├── dialog.tsx
│   │   │   ├── dropdown-menu.tsx
│   │   │   ├── toast.tsx
│   │   │   └── ...
│   │   ├── auth/
│   │   │   ├── login-form.tsx
│   │   │   ├── register-form.tsx
│   │   │   └── oauth-buttons.tsx
│   │   ├── dashboard/
│   │   │   ├── header.tsx
│   │   │   ├── sidebar.tsx
│   │   │   ├── workspace-card.tsx
│   │   │   ├── workspace-grid.tsx
│   │   │   ├── create-workspace-dialog.tsx
│   │   │   └── stats-cards.tsx
│   │   ├── workspace/
│   │   │   ├── ide-layout.tsx
│   │   │   ├── file-tree/
│   │   │   │   ├── file-tree.tsx
│   │   │   │   └── file-node.tsx
│   │   │   ├── editor/
│   │   │   │   ├── code-editor.tsx
│   │   │   │   └── editor-tabs.tsx
│   │   │   ├── terminal/
│   │   │   │   ├── terminal-panel.tsx
│   │   │   │   └── terminal-tabs.tsx
│   │   │   └── preview/
│   │   │       └── preview-panel.tsx
│   │   └── shared/
│   │       ├── loading-spinner.tsx
│   │       ├── error-boundary.tsx
│   │       ├── page-header.tsx
│   │       └── empty-state.tsx
│   │
│   ├── hooks/
│   │   ├── use-auth.ts
│   │   ├── use-workspaces.ts
│   │   ├── use-workspace.ts
│   │   ├── use-terminal.ts
│   │   ├── use-websocket.ts
│   │   ├── use-theme.ts
│   │   └── use-debounce.ts
│   │
│   ├── lib/
│   │   ├── api/
│   │   │   ├── client.ts             # Axios instance
│   │   │   ├── auth.ts               # Auth API calls
│   │   │   └── workspaces.ts         # Workspace API calls
│   │   ├── auth.ts                   # Auth utilities
│   │   ├── socket.ts                 # WebSocket client
│   │   ├── utils.ts                  # General utilities (cn, etc.)
│   │   └── validations.ts            # Zod schemas
│   │
│   ├── stores/
│   │   ├── auth-store.ts
│   │   ├── workspace-store.ts
│   │   ├── editor-store.ts
│   │   ├── terminal-store.ts
│   │   └── ui-store.ts
│   │
│   ├── types/
│   │   ├── api.ts                    # API response types
│   │   ├── user.ts                   # User types
│   │   └── workspace.ts              # Workspace types
│   │
│   └── providers/
│       ├── query-provider.tsx        # React Query provider
│       ├── theme-provider.tsx        # Theme provider
│       └── auth-provider.tsx         # Auth context provider
│
├── public/
│   ├── logo.svg
│   ├── logo-dark.svg
│   ├── favicon.ico
│   └── icons/
│       ├── nodejs.svg
│       ├── python.svg
│       ├── go.svg
│       ├── rust.svg
│       └── react.svg
│
├── .env.local                        # Environment variables
├── .env.example                      # Example env file
├── tailwind.config.ts
├── next.config.mjs
├── tsconfig.json
├── components.json                   # shadcn/ui config
├── package.json
├── Dockerfile
└── README.md
```

---

## API Integration Map

| Frontend Feature | API Endpoint | Method | React Query Key |
|-----------------|--------------|--------|-----------------|
| Register | `/api/v1/auth/register` | POST | `useMutation` |
| Login | `/api/v1/auth/login` | POST | `useMutation` |
| Logout | `/api/v1/auth/logout` | POST | `useMutation` |
| Get Current User | `/api/v1/auth/me` | GET | `['user']` |
| List Workspaces | `/api/v1/workspaces` | GET | `['workspaces']` |
| Create Workspace | `/api/v1/workspaces` | POST | `useMutation` |
| Get Workspace | `/api/v1/workspaces/:id` | GET | `['workspace', id]` |
| Update Workspace | `/api/v1/workspaces/:id` | PATCH | `useMutation` |
| Delete Workspace | `/api/v1/workspaces/:id` | DELETE | `useMutation` |
| Start Workspace | `/api/v1/workspaces/:id/start` | POST | `useMutation` |
| Stop Workspace | `/api/v1/workspaces/:id/stop` | POST | `useMutation` |

---

## Implementation Priority

### P0 - Must Have (MVP)

| Step | Feature | Estimated Effort |
|------|---------|------------------|
| 1 | Project setup (Next.js, Tailwind, shadcn) | 2-3 hours |
| 2 | API client & TypeScript types | 2-3 hours |
| 3 | Auth store & token management | 2-3 hours |
| 4 | Login page | 2-3 hours |
| 5 | Register page | 1-2 hours |
| 6 | Dashboard layout (header, sidebar) | 3-4 hours |
| 7 | Workspace list page | 3-4 hours |
| 8 | Create workspace dialog | 2-3 hours |
| 9 | Workspace detail page (basic) | 3-4 hours |

### P1 - Important

| Step | Feature | Estimated Effort |
|------|---------|------------------|
| 10 | Terminal integration (xterm.js) | 4-6 hours |
| 11 | File tree component | 4-6 hours |
| 12 | Code editor (Monaco) | 4-6 hours |
| 13 | WebSocket integration | 4-6 hours |

### P2 - Nice to Have

| Step | Feature | Estimated Effort |
|------|---------|------------------|
| 14 | Preview panel | 2-3 hours |
| 15 | Settings pages | 3-4 hours |
| 16 | Dark/light theme | 2-3 hours |
| 17 | Landing page | 4-6 hours |

### P3 - Future Enhancements

| Step | Feature | Estimated Effort |
|------|---------|------------------|
| 18 | Animations & polish | 4-6 hours |
| 19 | OAuth integration (GitHub, Google) | 4-6 hours |
| 20 | Collaboration features | 8+ hours |
| 21 | AI code assistance | 8+ hours |

---

## Key Decisions

### 1. code-server vs Custom IDE

**Decision**: Use code-server for the primary IDE experience, with custom dashboard for workspace management.

**Rationale**:
- code-server provides full VS Code experience out of the box
- Users get familiar VS Code UI, extensions, keybindings
- Much less custom development required
- Frontend dashboard manages workspace lifecycle
- When user clicks "Open Workspace", redirect to code-server URL

### 2. Authentication Strategy

**Decision**: JWT tokens with:
- Access token (15 min expiry) stored in memory/Zustand
- Refresh token (7 days expiry) stored in httpOnly cookie

**Token Refresh Flow**:
```
1. API call with access token
2. If 401 response, try refresh
3. If refresh succeeds, retry original request
4. If refresh fails, redirect to login
```

### 3. State Management Split

**Zustand** (Client State):
- Auth state (user, isAuthenticated)
- UI state (sidebar open, theme, modals)
- Editor state (open files, active tab)
- Terminal state (sessions)

**React Query** (Server State):
- User profile
- Workspaces list
- Workspace details
- All API data with caching

### 4. Styling Approach

**TailwindCSS + shadcn/ui**:
- Utility-first CSS with Tailwind
- Pre-built accessible components from shadcn/ui
- Custom theme via CSS variables
- Dark mode with `class` strategy

---

## Environment Variables

```bash
# apps/web/.env.local

# API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

# WebSocket Configuration
NEXT_PUBLIC_WS_URL=ws://localhost:8080/ws

# App Configuration
NEXT_PUBLIC_APP_NAME=DevOpsee
NEXT_PUBLIC_APP_URL=http://localhost:3000

# OAuth (future)
# NEXT_PUBLIC_GITHUB_CLIENT_ID=
# NEXT_PUBLIC_GOOGLE_CLIENT_ID=
```

---

## Getting Started

### Prerequisites
- Node.js 18+ (LTS)
- npm or pnpm

### Initial Setup Commands

```bash
# Navigate to apps folder
cd apps

# Create Next.js project
npx create-next-app@latest web --typescript --tailwind --eslint --app --src-dir --import-alias "@/*"

# Navigate to web folder
cd web

# Install additional dependencies
npm install @tanstack/react-query zustand axios react-hook-form zod @hookform/resolvers framer-motion lucide-react

# Install shadcn/ui
npx shadcn@latest init

# Add common shadcn components
npx shadcn@latest add button input card dialog dropdown-menu toast avatar badge separator skeleton tabs

# Install terminal and editor (for later phases)
npm install xterm xterm-addon-fit @monaco-editor/react

# Create env file
cp .env.example .env.local

# Start development server
npm run dev
```

---

## Next Steps

After initial setup, proceed with:

1. **Configure TailwindCSS** - Add custom colors, fonts
2. **Setup API Client** - Create axios instance with interceptors
3. **Create Auth Store** - Implement Zustand store for auth
4. **Build Login Page** - First functional page
5. **Build Dashboard** - Layout and workspace list

See individual phase sections above for detailed implementation steps.

---

## References

- [Next.js 14 Documentation](https://nextjs.org/docs)
- [shadcn/ui Components](https://ui.shadcn.com)
- [TanStack Query](https://tanstack.com/query)
- [Zustand](https://zustand-demo.pmnd.rs)
- [xterm.js](https://xtermjs.org)
- [Monaco Editor](https://microsoft.github.io/monaco-editor)
