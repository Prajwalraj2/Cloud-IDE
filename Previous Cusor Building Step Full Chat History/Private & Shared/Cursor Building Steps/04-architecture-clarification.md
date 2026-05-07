# DevOpsee - Architecture Clarification
## Understanding the Components & How They Connect

> This document clarifies the relationship between different services and how they work together.

---

## Table of Contents
1. [Component Overview](#component-overview)
2. [Detailed Component Breakdown](#detailed-component-breakdown)
3. [Request Flow](#request-flow)
4. [Who Talks to Kubernetes API?](#who-talks-to-kubernetes-api)
5. [Local Development Setup](#local-development-setup)
6. [Monaco vs code-server](#monaco-vs-code-server)
7. [Final Decisions](#final-decisions)

---

## Component Overview

### Traditional Setup vs DevOpsee Setup

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                         HOW THE SERVICES RELATE                                      │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│   TRADITIONAL WEB APP SETUP:                                                        │
│   ┌──────────────────┐           ┌──────────────────┐                               │
│   │     Frontend     │◀─────────▶│     Backend      │                               │
│   │   (React, etc)   │   API     │   (Node/Go/etc)  │                               │
│   │   Port: 3000     │           │   Port: 8080     │                               │
│   └──────────────────┘           └────────┬─────────┘                               │
│                                           │                                         │
│                                           ▼                                         │
│                                  ┌──────────────────┐                               │
│                                  │    Database      │                               │
│                                  │   Port: 5432     │                               │
│                                  └──────────────────┘                               │
│                                                                                     │
│   ══════════════════════════════════════════════════════════════════════════════    │
│                                                                                     │
│   DEVOPSEE SETUP:                                                                   │
│                                                                                     │
│   ┌──────────────────┐           ┌──────────────────┐     ┌──────────────────────┐  │
│   │     Frontend     │◀─────────▶│   API Gateway    │────▶│  Workspace Manager   │  │
│   │    (Next.js)     │   API     │      (Go)        │     │  (K8s Operator)      │  │
│   │   Port: 3000     │           │   Port: 8080     │     │  (No external port)  │  │
│   └──────────────────┘           └────────┬─────────┘     └──────────┬───────────┘  │
│                                           │                          │              │
│        CONTROL PLANE ▲                    │                          │              │
│        ──────────────┼────────────────────┼──────────────────────────┼───────────   │
│        EXECUTION     │                    │                          │              │
│        PLANE         ▼                    ▼                          ▼              │
│                                  ┌──────────────────┐     ┌──────────────────────┐  │
│                                  │    PostgreSQL    │     │   Kubernetes API     │  │
│                                  │    + Redis       │     │   (Creates Pods)     │  │
│                                  │   Port: 5432     │     │                      │  │
│                                  └──────────────────┘     └──────────────────────┘  │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Detailed Component Breakdown

### 1. Frontend (Next.js) - Port 3000

```
┌─────────────────────────────────────────────────────────────────┐
│  FRONTEND - Typical React/Next.js Application                  │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  This is a standard React/Next.js application                   │
│                                                                 │
│  Responsibilities:                                              │
│  • Renders UI (dashboard, IDE interface)                        │
│  • Makes API calls to backend                                   │
│  • Handles WebSocket for terminal/real-time                     │
│                                                                 │
│  Runs as: npm run dev (Port 3000)                               │
│                                                                 │
│  Same as traditional frontend development! ✅                   │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 2. API Gateway (Go) - Port 8080 - **CONTROL PLANE**

```
┌─────────────────────────────────────────────────────────────────┐
│  API GATEWAY - Main Backend (Control Plane)                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  This is the MAIN BACKEND - handles all business logic          │
│                                                                 │
│  Responsibilities:                                              │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  • REST API endpoints (/api/workspaces, /api/users)       │  │
│  │  • JWT Authentication & Authorization                     │  │
│  │  • Database operations (PostgreSQL)                       │  │
│  │  • Session management (Redis)                             │  │
│  │  • WebSocket connections (terminal, file sync)            │  │
│  │  • Rate limiting, logging, metrics                        │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  Communicates with:                                             │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  → PostgreSQL (store user data, workspace metadata)       │  │
│  │  → Redis (sessions, cache, pub/sub)                       │  │
│  │  → Workspace Manager (to create/delete workspaces)        │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  Runs as: go run main.go (Port 8080)                            │
│                                                                 │
│  Similar to Express/NestJS backend - just written in Go! ✅     │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 3. Workspace Manager (K8s Operator) - **EXECUTION PLANE**

```
┌─────────────────────────────────────────────────────────────────┐
│  WORKSPACE MANAGER - Kubernetes Operator (Execution Plane)      │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ⚠️  This is NOT a typical HTTP server!                         │
│                                                                 │
│  It's a KUBERNETES OPERATOR - a special application that        │
│  watches Kubernetes resources and reacts to changes.            │
│                                                                 │
│  How it works:                                                  │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                                                           │  │
│  │   API Gateway                    Kubernetes API           │  │
│  │       │                              │                    │  │
│  │       │  1. "Create workspace       │                    │  │
│  │       │      for user X"            │                    │  │
│  │       │                             │                    │  │
│  │       ▼                             │                    │  │
│  │   ┌─────────────────────────────────┴──────────────────┐  │  │
│  │   │            WORKSPACE MANAGER                       │  │  │
│  │   │                                                    │  │  │
│  │   │  2. Creates a "Workspace" Custom Resource (CR)     │  │  │
│  │   │                                                    │  │  │
│  │   │  3. Watches for new Workspace CRs                  │  │  │
│  │   │                                                    │  │  │
│  │   │  4. When it sees new CR:                           │  │  │
│  │   │     → Creates Pod (with code-server)               │  │  │
│  │   │     → Creates Service                              │  │  │
│  │   │     → Creates PVC (storage)                        │  │  │
│  │   │     → Creates Ingress                              │  │  │
│  │   │                                                    │  │  │
│  │   │  5. Watches Pod status, updates CR status          │  │  │
│  │   └────────────────────────────────────────────────────┘  │  │
│  │                                                           │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  Runs as: A Pod inside Kubernetes (not on localhost!)           │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 4. Workspace Container Images - **NOT SERVERS! (Templates)**

```
┌─────────────────────────────────────────────────────────────────┐
│  WORKSPACE IMAGES - Docker Images (Blueprints/Templates)        │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ⚠️  These are NOT running servers!                             │
│                                                                 │
│  These are DOCKER IMAGES - like blueprints/templates.           │
│  They get USED when Workspace Manager creates a user workspace. │
│                                                                 │
│  Available Images:                                              │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  workspace-node:latest     ← For Node.js projects         │  │
│  │  workspace-python:latest   ← For Python projects          │  │
│  │  workspace-go:latest       ← For Go projects              │  │
│  │  workspace-rust:latest     ← For Rust projects            │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  When user creates a Node.js workspace:                         │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                                                           │  │
│  │  Workspace Manager tells Kubernetes:                      │  │
│  │  "Create a Pod using image: workspace-node:latest"        │  │
│  │                                                           │  │
│  │         ┌─────────────────────────────────────────┐       │  │
│  │         │  POD: workspace-user123-abc             │       │  │
│  │         │  Image: workspace-node:latest           │       │  │
│  │         │                                         │       │  │
│  │         │  Contains:                              │       │  │
│  │         │  • code-server (VS Code)                │       │  │
│  │         │  • Node.js 20                           │       │  │
│  │         │  • npm, yarn                            │       │  │
│  │         │  • Git                                  │       │  │
│  │         │                                         │       │  │
│  │         │  Accessible at:                         │       │  │
│  │         │  ws-abc123.devopsee.io                  │       │  │
│  │         └─────────────────────────────────────────┘       │  │
│  │                                                           │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  Build command: docker build -t workspace-node .                │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Request Flow

### What Happens When User Creates a Workspace

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                    COMPLETE REQUEST FLOW                                             │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│   STEP 1: User clicks "Create Workspace" in browser                                 │
│                                                                                     │
│   ┌──────────┐                                                                      │
│   │ Browser  │                                                                      │
│   │ (Next.js)│                                                                      │
│   └────┬─────┘                                                                      │
│        │                                                                            │
│        │  POST /api/workspaces                                                      │
│        │  { "template": "nodejs", "name": "my-app" }                                │
│        ▼                                                                            │
│   ┌──────────────────┐                                                              │
│   │   API Gateway    │  ◀── BACKEND (Go, Port 8080)                                 │
│   │   (Port 8080)    │                                                              │
│   └────────┬─────────┘                                                              │
│            │                                                                        │
│            │  1. Validates JWT token                                                │
│            │  2. Checks user's plan quota                                           │
│            │  3. Saves workspace to PostgreSQL                                      │
│            │  4. Calls Workspace Manager                                            │
│            ▼                                                                        │
│   ┌──────────────────────────────────────────────────────────────────────────────┐  │
│   │                          WORKSPACE MANAGER                                   │  │
│   │                      (Kubernetes Operator)                                   │  │
│   │                                                                              │  │
│   │   5. Creates Kubernetes resources:                                           │  │
│   │      → PersistentVolumeClaim (storage)                                       │  │
│   │      → Pod (code-server container)                                           │  │
│   │      → Service (networking)                                                  │  │
│   │      → Ingress (public URL)                                                  │  │
│   │                                                                              │  │
│   └──────────────────────────────────────────────────────────────────────────────┘  │
│            │                                                                        │
│            │  6. Pod starts running inside Kubernetes cluster                       │
│            ▼                                                                        │
│   ┌──────────────────────────────────────────────────────────────────────────────┐  │
│   │                                                                              │  │
│   │   KUBERNETES CLUSTER                                                         │  │
│   │                                                                              │  │
│   │   ┌──────────────────────────────────────────────────────────────────────┐   │  │
│   │   │  POD: workspace-user123-abc                                          │   │  │
│   │   │                                                                      │   │  │
│   │   │  ┌────────────────────────────────────────────────────────────────┐  │   │  │
│   │   │  │  code-server (VS Code in browser)                              │  │   │  │
│   │   │  │                                                                │  │   │  │
│   │   │  │  User's actual development environment!                        │  │   │  │
│   │   │  │  - Write code                                                  │  │   │  │
│   │   │  │  - Run terminal                                                │  │   │  │
│   │   │  │  - npm install, npm run dev                                    │  │   │  │
│   │   │  │                                                                │  │   │  │
│   │   │  └────────────────────────────────────────────────────────────────┘  │   │  │
│   │   │                                                                      │   │  │
│   │   │  URL: https://ws-abc123.devopsee.io                                  │   │  │
│   │   │                                                                      │   │  │
│   │   └──────────────────────────────────────────────────────────────────────┘   │  │
│   │                                                                              │  │
│   └──────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                     │
│   7. User is redirected to ws-abc123.devopsee.io                                    │
│   8. They see VS Code in their browser and start coding!                            │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Who Talks to Kubernetes API?

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                    KUBERNETES API COMMUNICATION                                      │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│   Answer: Only WORKSPACE MANAGER talks to Kubernetes API!                           │
│                                                                                     │
│   ┌───────────────────┐                     ┌─────────────────────────────────────┐ │
│   │   API Gateway     │                     │        KUBERNETES API               │ │
│   │   (Your Backend)  │                     │        (Port 6443)                  │ │
│   └─────────┬─────────┘                     └──────────────────┬──────────────────┘ │
│             │                                                  ▲                    │
│             │  "Hey, create workspace for user123"             │                    │
│             │                                                  │                    │
│             ▼                                                  │                    │
│   ┌─────────────────────────────────────────────────────────────┴────────────────┐  │
│   │                       WORKSPACE MANAGER                                      │  │
│   │                    (Kubernetes Operator)                                     │  │
│   │                                                                              │  │
│   │   Uses: client-go (official Kubernetes Go library)                           │  │
│   │                                                                              │  │
│   │   // Go code inside Workspace Manager                                        │  │
│   │   import "k8s.io/client-go/kubernetes"                                       │  │
│   │                                                                              │  │
│   │   // Create a Pod                                                            │  │
│   │   clientset.CoreV1().Pods("default").Create(ctx, pod, opts)                  │  │
│   │                                                                              │  │
│   │   // Create a Service                                                        │  │
│   │   clientset.CoreV1().Services("default").Create(ctx, service, opts)          │  │
│   │                                                                              │  │
│   │   The Workspace Manager runs INSIDE Kubernetes and has permission            │  │
│   │   to create/delete Pods, Services, etc. via ServiceAccount.                  │  │
│   │                                                                              │  │
│   └──────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                     │
│   Frontend and API Gateway NEVER talk directly to Kubernetes.                       │
│   Only the Workspace Manager does!                                                  │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Local Development Setup

### What Runs Where?

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                    LOCAL DEVELOPMENT OPTIONS                                         │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│   OPTION A: Docker Compose (Simpler - Phase 1)                                      │
│   ┌─────────────────────────────────────────────────────────────────────────────┐   │
│   │                                                                             │   │
│   │   docker-compose up                                                         │   │
│   │                                                                             │   │
│   │   Running containers:                                                       │   │
│   │   ├── frontend     (Port 3000)                                              │   │
│   │   ├── api          (Port 8080)                                              │   │
│   │   ├── postgres     (Port 5432)                                              │   │
│   │   ├── redis        (Port 6379)                                              │   │
│   │   └── workspace-1  (Port 8443)  ← Single test workspace                     │   │
│   │                                                                             │   │
│   │   No Kubernetes needed for initial development!                             │   │
│   │                                                                             │   │
│   └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
│   ══════════════════════════════════════════════════════════════════════════════    │
│                                                                                     │
│   OPTION B: Kubernetes (Minikube - Phase 2+)                                        │
│   ┌─────────────────────────────────────────────────────────────────────────────┐   │
│   │                                                                             │   │
│   │   Terminal 1: npm run dev (Frontend, Port 3000)                             │   │
│   │   Terminal 2: go run main.go (API, Port 8080)                               │   │
│   │   Terminal 3: minikube start (Kubernetes cluster)                           │   │
│   │                                                                             │   │
│   │   Inside Minikube:                                                          │   │
│   │   ├── PostgreSQL Pod                                                        │   │
│   │   ├── Redis Pod                                                             │   │
│   │   ├── Workspace Manager Pod                                                 │   │
│   │   └── User Workspace Pods (created dynamically)                             │   │
│   │                                                                             │   │
│   └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Monaco vs code-server

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                    EDITOR OPTIONS COMPARISON                                         │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│   OPTION A: code-server (CHOSEN ✅)                                                 │
│   ┌─────────────────────────────────────────────────────────────────────────────┐   │
│   │                                                                             │   │
│   │   What is it?                                                               │   │
│   │   → VS Code, but runs on a server and accessed via browser                  │   │
│   │   → Made by Coder (coder.com)                                               │   │
│   │   → Open source: github.com/coder/code-server                               │   │
│   │                                                                             │   │
│   │   What you get OUT OF THE BOX:                                              │   │
│   │   ✅ Full VS Code UI                                                        │   │
│   │   ✅ Extensions (most work!)                                                │   │
│   │   ✅ Built-in terminal                                                      │   │
│   │   ✅ Built-in file explorer                                                 │   │
│   │   ✅ Git integration                                                        │   │
│   │   ✅ Debugging                                                              │   │
│   │   ✅ All keybindings work                                                   │   │
│   │                                                                             │   │
│   │   Downside:                                                                 │   │
│   │   → ~500MB per workspace (heavier)                                          │   │
│   │   → We don't control the UI (it's VS Code's UI)                             │   │
│   │                                                                             │   │
│   │   Used by: Gitpod, GitHub Codespaces, Coder                                 │   │
│   │                                                                             │   │
│   └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
│   ══════════════════════════════════════════════════════════════════════════════    │
│                                                                                     │
│   OPTION B: Monaco Editor (Build custom IDE)                                        │
│   ┌─────────────────────────────────────────────────────────────────────────────┐   │
│   │                                                                             │   │
│   │   What is it?                                                               │   │
│   │   → Just the CODE EDITOR component from VS Code                             │   │
│   │   → A JavaScript library you embed in your React app                        │   │
│   │                                                                             │   │
│   │   What you get:                                                             │   │
│   │   ✅ Syntax highlighting                                                    │   │
│   │   ✅ IntelliSense (autocomplete)                                            │   │
│   │   ✅ Multiple cursors, Find/Replace                                         │   │
│   │                                                                             │   │
│   │   What YOU have to build yourself:                                          │   │
│   │   ❌ File explorer (file tree)                                              │   │
│   │   ❌ Terminal (use xterm.js)                                                │   │
│   │   ❌ Tabs management                                                        │   │
│   │   ❌ Git UI                                                                 │   │
│   │   ❌ Settings UI                                                            │   │
│   │   ❌ Extension system                                                       │   │
│   │                                                                             │   │
│   │   Used by: Replit, CodeSandbox (partially)                                  │   │
│   │                                                                             │   │
│   │   Much more work, but full control over UI.                                 │   │
│   │                                                                             │   │
│   └─────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Final Decisions

| Decision | Choice | Reason |
|----------|--------|--------|
| **Development Approach** | Docker Compose → Kubernetes | Faster iteration in Phase 1, then K8s |
| **Cloud Provider** | AWS (EKS) | Industry standard, good Terraform support |
| **Editor** | code-server | Full VS Code experience, less custom code |
| **Backend Language** | Go | Performance, K8s-native, professional standard |

---

## Development Phases

```
PHASE 1 (Weeks 1-2): Docker Compose
├── Frontend (Next.js)
├── API Gateway (Go) ◀── Starting here!
├── PostgreSQL + Redis
├── Single code-server container for testing
└── NO Kubernetes yet!

PHASE 2 (Weeks 3-4): Kubernetes (Minikube)
├── Convert to Helm charts
├── Add Workspace Manager (K8s Operator)
├── Dynamic workspace creation
└── PVC for persistent storage

PHASE 3+: Production (AWS EKS)
├── Terraform for infrastructure
├── ArgoCD for GitOps
└── Full production deployment
```

