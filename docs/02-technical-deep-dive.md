# DevOpsee - Technical Deep Dive
## Complete Technology & Implementation Guide

> This document provides exhaustive technical details about every component, library, and implementation decision for building a production-ready Cloud IDE.

---

## Table of Contents
1. [System Architecture Deep Dive](#system-architecture-deep-dive)
2. [Complete Tech Stack](#complete-tech-stack)
3. [User Flow & Journey](#user-flow--journey)
4. [Component Breakdown](#component-breakdown)
5. [Feature Specifications](#feature-specifications)
6. [Data Flow & Communication](#data-flow--communication)
7. [Security Architecture](#security-architecture)
8. [Scaling Strategy](#scaling-strategy)

---

## System Architecture Deep Dive

### Multi-Layer Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                                    LAYER 1: EDGE                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │                              Cloudflare / CDN                                    │ │
│  │  • DDoS Protection          • WAF (Web Application Firewall)                     │ │
│  │  • SSL/TLS Termination      • Geographic load balancing                          │ │
│  │  • Static asset caching     • WebSocket proxying                                 │ │
│  │  • Bot protection           • Rate limiting                                      │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                  LAYER 2: INGRESS                                    │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │                            Kubernetes Ingress                                    │ │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────────────────┐   │ │
│  │  │  Nginx Ingress  │  │  Cert-Manager   │  │  External-DNS                   │   │ │
│  │  │  Controller     │  │                 │  │                                 │   │ │
│  │  │                 │  │  • Let's Encrypt│  │  • Auto DNS records             │   │ │
│  │  │  • Path routing │  │  • Auto renewal │  │  • workspace-xyz.devopsee.io    │   │ │
│  │  │  • Load balance │  │  • Wildcard TLS │  │  • Dynamic subdomain creation   │   │ │
│  │  │  • Rate limiting│  │                 │  │                                 │   │ │
│  │  └─────────────────┘  └─────────────────┘  └─────────────────────────────────┘   │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                LAYER 3: APPLICATION                                  │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │                              Core Services                                       │ │
│  │                                                                                  │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │ │
│  │  │   Frontend   │  │  API Gateway │  │   Auth Svc   │  │  Workspace Manager   │  │ │
│  │  │   (Next.js)  │  │  (Go + gRPC) │  │  (Keycloak)  │  │  (Go + K8s Client)   │  │ │
│  │  │              │  │              │  │              │  │                      │  │ │
│  │  │  • React 18  │  │  • REST API  │  │  • OAuth2    │  │  • Pod lifecycle     │  │ │
│  │  │  • Monaco    │  │  • WebSocket │  │  • OIDC      │  │  • CRD management    │  │ │
│  │  │  • xterm.js  │  │  • gRPC      │  │  • SAML      │  │  • Resource quotas   │  │ │
│  │  │  • TailwindCSS│ │  • Auth      │  │  • MFA       │  │  • Auto-scaling      │  │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────────────┘  │ │
│  │                                                                                  │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │ │
│  │  │ File Service │  │Terminal Svc  │  │  Git Service │  │   Billing Service    │  │ │
│  │  │              │  │              │  │              │  │                      │  │ │
│  │  │  • File CRUD │  │  • PTY       │  │  • Clone     │  │  • Stripe            │  │ │
│  │  │  • Upload    │  │  • WebSocket │  │  • Commit    │  │  • Usage tracking    │  │ │
│  │  │  • Download  │  │  • Session   │  │  • Push/Pull │  │  • Invoicing         │  │ │
│  │  │  • Watch     │  │  • Resize    │  │  • OAuth     │  │  • Plan limits       │  │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────────────┘  │ │
│  │                                                                                  │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                LAYER 4: WORKSPACE                                    │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │                          User Workspace Pods                                     │ │
│  │                                                                                  │ │
│  │  ┌──────────────────────────────────────────────────────────────────────────┐   │ │
│  │  │  WORKSPACE POD (One per user/project)                                    │   │ │
│  │  │  ┌─────────────────────────────────────────────────────────────────────┐ │   │ │
│  │  │  │  INIT CONTAINERS                                                    │ │   │ │
│  │  │  │  • git-clone: Clone user's repository                               │ │   │ │
│  │  │  │  • setup: Install dependencies, restore state                       │ │   │ │
│  │  │  │  • permissions: Set correct file ownership                          │ │   │ │
│  │  │  └─────────────────────────────────────────────────────────────────────┘ │   │ │
│  │  │  ┌─────────────────────────────────────────────────────────────────────┐ │   │ │
│  │  │  │  MAIN CONTAINERS                                                    │ │   │ │
│  │  │  │  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────┐  │ │   │ │
│  │  │  │  │  code-server    │  │  Language LSP   │  │  Dev Server         │  │ │   │ │
│  │  │  │  │  (VS Code Web)  │  │  (Node/Python)  │  │  (User's app)       │  │ │   │ │
│  │  │  │  │  Port: 8080     │  │  Port: 3000     │  │  Port: 3001-3010    │  │ │   │ │
│  │  │  │  └─────────────────┘  └─────────────────┘  └─────────────────────┘  │ │   │ │
│  │  │  └─────────────────────────────────────────────────────────────────────┘ │   │ │
│  │  │  ┌─────────────────────────────────────────────────────────────────────┐ │   │ │
│  │  │  │  SIDECAR CONTAINERS                                                 │ │   │ │
│  │  │  │  • metrics-exporter: Prometheus metrics                             │ │   │ │
│  │  │  │  • log-forwarder: Send logs to Loki                                 │ │   │ │
│  │  │  │  • file-watcher: Sync files to object storage                       │ │   │ │
│  │  │  └─────────────────────────────────────────────────────────────────────┘ │   │ │
│  │  │  ┌─────────────────────────────────────────────────────────────────────┐ │   │ │
│  │  │  │  VOLUMES                                                            │ │   │ │
│  │  │  │  • /home/coder (PVC) - User's files, persistent                     │ │   │ │
│  │  │  │  • /tmp (emptyDir) - Temporary files                                │ │   │ │
│  │  │  │  • /secrets (secret) - Git credentials, env vars                    │ │   │ │
│  │  │  └─────────────────────────────────────────────────────────────────────┘ │   │ │
│  │  └──────────────────────────────────────────────────────────────────────────┘   │ │
│  │                                                                                  │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                  LAYER 5: DATA                                       │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │ │
│  │  │  PostgreSQL  │  │    Redis     │  │    MinIO     │  │  HashiCorp Vault     │  │ │
│  │  │              │  │              │  │              │  │                      │  │ │
│  │  │  • Users     │  │  • Sessions  │  │  • Files     │  │  • DB credentials    │  │ │
│  │  │  • Workspaces│  │  • Cache     │  │  • Backups   │  │  • API keys          │  │ │
│  │  │  • Projects  │  │  • Pub/Sub   │  │  • Artifacts │  │  • Git tokens        │  │ │
│  │  │  • Billing   │  │  • Locks     │  │  • Images    │  │  • Encryption keys   │  │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────────────┘  │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              LAYER 6: OBSERVABILITY                                  │
│  ┌─────────────────────────────────────────────────────────────────────────────────┐ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │ │
│  │  │  Prometheus  │  │   Grafana    │  │    Loki      │  │      Jaeger          │  │ │
│  │  │              │  │              │  │              │  │                      │  │ │
│  │  │  • Metrics   │  │  • Dashboards│  │  • Logs      │  │  • Traces            │  │ │
│  │  │  • Alerts    │  │  • Explore   │  │  • Labels    │  │  • Spans             │  │ │
│  │  │  • Rules     │  │  • Alerts    │  │  • Queries   │  │  • Dependencies      │  │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────────────┘  │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Complete Tech Stack

### Frontend Technologies

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Next.js** | 14.x | React Framework | SSR, App Router, excellent DX, Vercel integration |
| **React** | 18.x | UI Library | Industry standard, huge ecosystem |
| **TypeScript** | 5.x | Type Safety | Catch errors early, better DX |
| **TailwindCSS** | 3.x | Styling | Rapid development, consistent design |
| **shadcn/ui** | Latest | Component Library | Beautiful, accessible, customizable |
| **Monaco Editor** | Latest | Code Editor | Same engine as VS Code |
| **xterm.js** | 5.x | Terminal Emulator | Full terminal in browser |
| **Zustand** | 4.x | State Management | Simple, performant, TypeScript-first |
| **React Query** | 5.x | Server State | Caching, background updates, optimistic updates |
| **Socket.io Client** | 4.x | Real-time | WebSocket with fallbacks |
| **Framer Motion** | 10.x | Animations | Smooth, declarative animations |

### Backend Technologies

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Go** | 1.21+ | Primary Backend | Performance, concurrency, K8s native |
| **Fiber** | 2.x | HTTP Framework | Fast, Express-like API |
| **gRPC** | Latest | Internal Communication | Efficient, type-safe, streaming |
| **client-go** | Latest | K8s Client | Official Kubernetes Go client |
| **GORM** | 2.x | ORM | Full-featured, PostgreSQL support |
| **golang-jwt** | 5.x | JWT Handling | Token validation |
| **gorilla/websocket** | Latest | WebSocket | Real-time terminal, file sync |
| **creack/pty** | Latest | PTY | Terminal session management |

### Workspace Technologies

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **code-server** | 4.x | VS Code in Browser | Full VS Code experience |
| **Docker** | 24.x | Containerization | Industry standard |
| **containerd** | 1.7.x | Container Runtime | K8s default runtime |
| **Ubuntu** | 22.04 | Base Image | Stable, well-supported |
| **Nix** | 2.x | Package Management | Reproducible environments (optional) |

### Infrastructure Technologies

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Kubernetes** | 1.28+ | Orchestration | Industry standard, scalable |
| **Helm** | 3.x | Package Manager | K8s native deployment |
| **Terraform** | 1.6+ | IaC | Multi-cloud, mature |
| **ArgoCD** | 2.x | GitOps | Declarative CD |
| **Nginx Ingress** | 1.x | Ingress Controller | Battle-tested, flexible |
| **Cert-Manager** | 1.x | TLS Certificates | Automatic cert renewal |
| **External-DNS** | Latest | DNS Management | Automatic DNS records |

### Database & Storage

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **PostgreSQL** | 15.x | Primary Database | Reliable, feature-rich |
| **Redis** | 7.x | Cache/Pub-Sub | Fast, versatile |
| **MinIO** | Latest | Object Storage | S3-compatible, self-hosted |
| **etcd** | 3.x | K8s State | K8s uses internally |

### Security

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Keycloak** | 22.x | Identity Provider | Full-featured, OIDC/SAML |
| **HashiCorp Vault** | 1.x | Secrets Management | Enterprise-grade |
| **Trivy** | Latest | Security Scanning | Container vulnerability scan |
| **Falco** | Latest | Runtime Security | Threat detection |
| **OPA/Gatekeeper** | Latest | Policy Engine | K8s admission control |

### Observability

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **Prometheus** | 2.x | Metrics | De-facto standard |
| **Grafana** | 10.x | Visualization | Beautiful dashboards |
| **Loki** | 2.x | Log Aggregation | Prometheus for logs |
| **Jaeger** | 1.x | Distributed Tracing | CNCF project |
| **OpenTelemetry** | Latest | Instrumentation | Vendor-neutral |

### CI/CD

| Technology | Version | Purpose | Why This Choice |
|------------|---------|---------|-----------------|
| **GitHub Actions** | - | CI Pipeline | Integrated with GitHub |
| **ArgoCD** | 2.x | CD Pipeline | GitOps, K8s native |
| **Kaniko** | Latest | Image Building | Build in K8s, no Docker daemon |
| **Cosign** | Latest | Image Signing | Supply chain security |

---

## User Flow & Journey

### Complete User Journey

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              COMPLETE USER JOURNEY                                   │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 1: DISCOVERY & SIGNUP                                                │    │
│  │                                                                             │    │
│  │  User lands on devopsee.io                                                  │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Views landing page (features, pricing, demos)                              │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Clicks "Get Started" or "Try Free"                                         │    │
│  │       │                                                                     │    │
│  │       ├──────────────────┬────────────────────┐                             │    │
│  │       ▼                  ▼                    ▼                             │    │
│  │  ┌─────────────┐  ┌─────────────┐  ┌──────────────────┐                     │    │
│  │  │Sign up with │  │Sign up with │  │ Sign up with     │                     │    │
│  │  │GitHub OAuth │  │Google OAuth │  │ Email/Password   │                     │    │
│  │  └─────────────┘  └─────────────┘  └──────────────────┘                     │    │
│  │       │                  │                    │                             │    │
│  │       └──────────────────┴────────────────────┘                             │    │
│  │                          │                                                  │    │
│  │                          ▼                                                  │    │
│  │                 Account Created in DB                                       │    │
│  │                 JWT Token Issued                                            │    │
│  │                 Redirected to Dashboard                                     │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 2: WORKSPACE CREATION                                                │    │
│  │                                                                             │    │
│  │  User on Dashboard                                                          │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Clicks "New Workspace"                                                     │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  WORKSPACE CREATION MODAL                                           │    │    │
│  │  │                                                                     │    │    │
│  │  │  Option A: Start from Template                                      │    │    │
│  │  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐        │    │    │
│  │  │  │  React  │ │  Node   │ │ Python  │ │   Go    │ │  Rust   │        │    │    │
│  │  │  │  Next.js│ │ Express │ │ Django  │ │   Gin   │ │  Actix  │        │    │    │
│  │  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘        │    │    │
│  │  │                                                                     │    │    │
│  │  │  Option B: Import from Git                                          │    │    │
│  │  │  ┌─────────────────────────────────────────────────────────────┐    │    │    │
│  │  │  │  https://github.com/username/repo.git                       │    │    │    │
│  │  │  └─────────────────────────────────────────────────────────────┘    │    │    │
│  │  │                                                                     │    │    │
│  │  │  Option C: Upload Files                                             │    │    │
│  │  │  ┌─────────────────────────────────────────────────────────────┐    │    │    │
│  │  │  │  📁 Drag and drop files or click to upload                  │    │    │    │
│  │  │  └─────────────────────────────────────────────────────────────┘    │    │    │
│  │  │                                                                     │    │    │
│  │  │  Workspace Settings:                                                │    │    │
│  │  │  • Name: my-awesome-project                                         │    │    │
│  │  │  • Environment: Node.js 20 / Python 3.12 / Go 1.21                  │    │    │
│  │  │  • Resources: 2 CPU, 4GB RAM (based on plan)                        │    │    │
│  │  │                                                                     │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  User clicks "Create Workspace"                                             │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  BACKEND WORKFLOW (Workspace Manager)                               │    │    │
│  │  │                                                                     │    │    │
│  │  │  1. Create Workspace record in PostgreSQL                           │    │    │
│  │  │  2. Create PersistentVolumeClaim (10GB)                             │    │    │
│  │  │  3. Create Kubernetes Pod with:                                     │    │    │
│  │  │     - Init container: git clone / setup                             │    │    │
│  │  │     - Main container: code-server                                   │    │    │
│  │  │     - Sidecar: metrics exporter                                     │    │    │
│  │  │  4. Create Service for the Pod                                      │    │    │
│  │  │  5. Create Ingress rule: ws-abc123.devopsee.io                      │    │    │
│  │  │  6. Wait for Pod to be Ready                                        │    │    │
│  │  │  7. Return workspace URL to frontend                                │    │    │
│  │  │                                                                     │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  User sees "Workspace is starting..." with progress                         │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Workspace ready → Auto-redirect to IDE                                     │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 3: DEVELOPMENT                                                       │    │
│  │                                                                             │    │
│  │  User in IDE at ws-abc123.devopsee.io                                       │    │
│  │                                                                             │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  IDE INTERFACE                                                      │    │    │
│  │  │  ┌───────────────────────────────────────────────────────────────┐  │    │    │
│  │  │  │  📁 Explorer │ 🔍 Search │ 🔀 Git │ 🐛 Debug │ 📦 Extensions │  │    │    │
│  │  │  ├───────────────────────────────────────────────────────────────┤  │    │    │
│  │  │  │  ┌─────────┐  ┌───────────────────────────────────────────┐   │  │    │    │
│  │  │  │  │ Files   │  │              Code Editor                  │   │  │    │    │
│  │  │  │  │         │  │                                           │   │  │    │    │
│  │  │  │  │ 📄 src/ │  │  import express from 'express';           │   │  │    │    │
│  │  │  │  │ 📄 pkg/ │  │                                           │   │  │    │    │
│  │  │  │  │ 📄 ...  │  │  const app = express();                   │   │  │    │    │
│  │  │  │  │         │  │                                           │   │  │    │    │
│  │  │  │  │         │  │  app.get('/', (req, res) => {             │   │  │    │    │
│  │  │  │  │         │  │    res.send('Hello World!');              │   │  │    │    │
│  │  │  │  │         │  │  });                                      │   │  │    │    │
│  │  │  │  │         │  │                                           │   │  │    │    │
│  │  │  │  └─────────┘  └───────────────────────────────────────────┘   │  │    │    │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐  │  │    │    │
│  │  │  │  │  TERMINAL                                               │  │  │    │    │
│  │  │  │  │  coder@workspace:~/project$ npm run dev                 │  │    │    │    │
│  │  │  │  │  > dev@1.0.0 dev                                        │  │    │    │    │
│  │  │  │  │  > nodemon src/index.js                                 │  │    │    │    │
│  │  │  │  │  Server running on port 3000                            │  │    │    │    │
│  │  │  │  └─────────────────────────────────────────────────────────┘  │  │    │    │
│  │  │  └───────────────────────────────────────────────────────────────┘  │    │    │
│  │  │                                                                     │    │    │
│  │  │  ┌───────────────────────────────────────────────────────────────┐  │    │    │
│  │  │  │  PREVIEW PANE (Port Forwarding)                              │  │    │    │
│  │  │  │  🌐 Preview: https://3000-ws-abc123.devopsee.io              │  │    │    │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │    │    │
│  │  │  │  │                    Hello World!                         │ │  │    │    │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │    │    │
│  │  │  └───────────────────────────────────────────────────────────────┘  │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 4: COLLABORATION (Optional)                                          │    │
│  │                                                                             │    │
│  │  User clicks "Share" button                                                 │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  SHARE OPTIONS                                                      │    │    │
│  │  │                                                                     │    │    │
│  │  │  • 🔗 Copy public URL (read-only)                                   │    │    │
│  │  │  • 👥 Invite collaborator (email/username)                          │    │    │
│  │  │  • 🔒 Make workspace private/public                                 │    │    │
│  │  │  • 📺 Start live coding session                                     │    │    │
│  │  │                                                                     │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Collaborator joins → Real-time cursor sync, chat                           │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 5: DEPLOYMENT (Future Feature)                                       │    │
│  │                                                                             │    │
│  │  User clicks "Deploy" button                                                │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  Select deployment target:                                                  │    │
│  │  • Vercel / Netlify (static sites)                                          │    │
│  │  • Railway / Render (full-stack)                                            │    │
│  │  • Custom K8s cluster                                                       │    │
│  │       │                                                                     │    │
│  │       ▼                                                                     │    │
│  │  One-click deploy → App live at custom-domain.com                           │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  PHASE 6: WORKSPACE LIFECYCLE                                               │    │
│  │                                                                             │    │
│  │  User closes browser / goes idle                                            │    │
│  │       │                                                                     │    │
│  │       ▼ (after 30 min idle)                                                 │    │
│  │  Workspace hibernates (pod scaled to 0, PVC retained)                       │    │
│  │       │                                                                     │    │
│  │       ▼ (user returns)                                                      │    │
│  │  Workspace wakes up (pod recreated, state restored)                         │    │
│  │       │                                                                     │    │
│  │       ▼ (after 7 days inactive)                                             │    │
│  │  Email notification: "Your workspace will be archived"                      │    │
│  │       │                                                                     │    │
│  │       ▼ (after 30 days inactive)                                            │    │
│  │  Workspace archived (PVC backed up to MinIO, deleted from cluster)          │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Component Breakdown

### 1. Frontend Application (Next.js)

```
apps/web/
├── src/
│   ├── app/                      # Next.js 14 App Router
│   │   ├── (auth)/               # Auth routes (login, signup)
│   │   │   ├── login/
│   │   │   ├── signup/
│   │   │   └── layout.tsx
│   │   ├── (dashboard)/          # Protected dashboard routes
│   │   │   ├── workspaces/
│   │   │   ├── settings/
│   │   │   ├── billing/
│   │   │   └── layout.tsx
│   │   ├── (workspace)/          # IDE routes
│   │   │   └── [workspaceId]/
│   │   ├── api/                  # API routes (NextAuth, webhooks)
│   │   ├── layout.tsx
│   │   └── page.tsx              # Landing page
│   │
│   ├── components/
│   │   ├── ui/                   # shadcn/ui components
│   │   ├── editor/               # Monaco editor wrapper
│   │   │   ├── Editor.tsx
│   │   │   ├── EditorTabs.tsx
│   │   │   └── EditorSettings.tsx
│   │   ├── terminal/             # Terminal components
│   │   │   ├── Terminal.tsx
│   │   │   ├── TerminalTabs.tsx
│   │   │   └── TerminalResize.tsx
│   │   ├── file-tree/            # File explorer
│   │   │   ├── FileTree.tsx
│   │   │   ├── FileNode.tsx
│   │   │   └── FileActions.tsx
│   │   ├── workspace/            # Workspace UI
│   │   │   ├── WorkspaceCard.tsx
│   │   │   ├── WorkspaceCreate.tsx
│   │   │   └── WorkspaceSettings.tsx
│   │   └── layout/               # Layout components
│   │       ├── Sidebar.tsx
│   │       ├── Header.tsx
│   │       └── Footer.tsx
│   │
│   ├── hooks/                    # Custom React hooks
│   │   ├── useWorkspace.ts
│   │   ├── useTerminal.ts
│   │   ├── useFileSystem.ts
│   │   └── useWebSocket.ts
│   │
│   ├── lib/                      # Utilities
│   │   ├── api.ts                # API client
│   │   ├── socket.ts             # WebSocket client
│   │   ├── auth.ts               # Auth utilities
│   │   └── utils.ts              # General utilities
│   │
│   ├── stores/                   # Zustand stores
│   │   ├── workspaceStore.ts
│   │   ├── editorStore.ts
│   │   ├── terminalStore.ts
│   │   └── userStore.ts
│   │
│   └── types/                    # TypeScript types
│       ├── workspace.ts
│       ├── user.ts
│       └── api.ts
│
├── public/                       # Static assets
├── tailwind.config.ts
├── next.config.mjs
├── package.json
└── Dockerfile
```

### 2. API Gateway (Go)

```
apps/api/
├── cmd/
│   └── server/
│       └── main.go               # Entry point
│
├── internal/
│   ├── config/                   # Configuration
│   │   └── config.go
│   │
│   ├── handlers/                 # HTTP handlers
│   │   ├── auth.go
│   │   ├── workspace.go
│   │   ├── file.go
│   │   ├── terminal.go
│   │   └── user.go
│   │
│   ├── middleware/               # Middleware
│   │   ├── auth.go               # JWT validation
│   │   ├── cors.go
│   │   ├── ratelimit.go
│   │   └── logging.go
│   │
│   ├── models/                   # Data models
│   │   ├── user.go
│   │   ├── workspace.go
│   │   └── session.go
│   │
│   ├── repository/               # Database layer
│   │   ├── postgres/
│   │   │   ├── user.go
│   │   │   └── workspace.go
│   │   └── redis/
│   │       ├── session.go
│   │       └── cache.go
│   │
│   ├── services/                 # Business logic
│   │   ├── auth.go
│   │   ├── workspace.go
│   │   ├── kubernetes.go
│   │   └── billing.go
│   │
│   └── websocket/                # WebSocket handlers
│       ├── terminal.go
│       └── file_sync.go
│
├── pkg/                          # Shared packages
│   ├── logger/
│   ├── errors/
│   └── validator/
│
├── go.mod
├── go.sum
├── Makefile
└── Dockerfile
```

### 3. Workspace Manager (Kubernetes Operator)

```
apps/workspace-manager/
├── cmd/
│   └── manager/
│       └── main.go
│
├── api/
│   └── v1alpha1/                 # Custom Resource Definitions
│       ├── workspace_types.go
│       ├── groupversion_info.go
│       └── zz_generated.deepcopy.go
│
├── internal/
│   ├── controller/               # Kubernetes controllers
│   │   ├── workspace_controller.go
│   │   └── hibernation_controller.go
│   │
│   ├── resources/                # K8s resource builders
│   │   ├── pod.go
│   │   ├── service.go
│   │   ├── pvc.go
│   │   └── ingress.go
│   │
│   └── webhooks/                 # Admission webhooks
│       └── workspace_webhook.go
│
├── config/
│   ├── crd/                      # CRD manifests
│   ├── rbac/                     # RBAC rules
│   └── manager/                  # Manager deployment
│
├── go.mod
├── go.sum
└── Dockerfile
```

### 4. Workspace Container Images

```
containers/
├── workspace-base/
│   ├── Dockerfile
│   └── scripts/
│       ├── entrypoint.sh
│       └── install-common.sh
│
├── workspace-node/
│   ├── Dockerfile
│   └── scripts/
│       └── install-node.sh
│
├── workspace-python/
│   ├── Dockerfile
│   └── scripts/
│       └── install-python.sh
│
├── workspace-go/
│   ├── Dockerfile
│   └── scripts/
│       └── install-go.sh
│
└── workspace-rust/
    ├── Dockerfile
    └── scripts/
        └── install-rust.sh
```

---

## Feature Specifications

### Core Features (MVP)

| Feature | Description | Priority |
|---------|-------------|----------|
| **User Authentication** | OAuth (GitHub, Google), Email/Password | P0 |
| **Workspace CRUD** | Create, list, update, delete workspaces | P0 |
| **Code Editor** | Monaco-based editor with syntax highlighting | P0 |
| **File Explorer** | Browse, create, edit, delete files | P0 |
| **Terminal** | Full PTY terminal with WebSocket | P0 |
| **Port Forwarding** | Access running apps via subdomain | P0 |
| **Git Integration** | Clone, commit, push, pull | P1 |
| **Multiple Templates** | Node.js, Python, Go, Rust | P1 |
| **Workspace Hibernation** | Auto-sleep inactive workspaces | P1 |

### Advanced Features (Post-MVP)

| Feature | Description | Priority |
|---------|-------------|----------|
| **Real-time Collaboration** | Multiple users editing same workspace | P2 |
| **Live Share Terminal** | Share terminal sessions | P2 |
| **Extensions** | VS Code extension support | P2 |
| **Custom Docker Images** | User-provided Dockerfiles | P2 |
| **Secrets Management** | Encrypted environment variables | P2 |
| **Database Add-ons** | One-click PostgreSQL, Redis, MongoDB | P2 |
| **Deployment Integration** | Deploy to Vercel, Railway, etc. | P3 |
| **AI Code Assistance** | Copilot-like features | P3 |
| **Team Workspaces** | Shared team environments | P3 |
| **Audit Logs** | Track all user actions | P3 |

### Billing & Limits

| Plan | Workspaces | CPU | RAM | Storage | Price |
|------|------------|-----|-----|---------|-------|
| **Free** | 2 | 1 core | 1 GB | 5 GB | $0/mo |
| **Pro** | 10 | 2 cores | 4 GB | 20 GB | $20/mo |
| **Team** | 50 | 4 cores | 8 GB | 50 GB | $50/user/mo |
| **Enterprise** | Unlimited | Custom | Custom | Custom | Contact |

---

## Data Flow & Communication

### Authentication Flow

```
┌─────────┐     ┌──────────┐     ┌───────────┐     ┌────────────┐
│ Browser │────▶│  Next.js │────▶│  Keycloak │────▶│  GitHub    │
│         │     │  (Auth)  │     │  (OIDC)   │     │  (OAuth)   │
└─────────┘     └──────────┘     └───────────┘     └────────────┘
     │                                  │
     │     ┌────────────────────────────┘
     │     │
     │     ▼
     │  ┌───────────────────────────────────────────┐
     │  │  JWT Token (Access + Refresh)             │
     │  │  Contains: user_id, email, roles, exp     │
     │  └───────────────────────────────────────────┘
     │     │
     │     ▼
     │  ┌──────────┐     ┌──────────┐     ┌────────────┐
     └──│ API Call │────▶│ API GW   │────▶│ Workspace  │
        │ + JWT    │     │ Validate │     │ Manager    │
        └──────────┘     └──────────┘     └────────────┘
```

### Workspace Creation Flow

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           WORKSPACE CREATION FLOW                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────┐                                                                        │
│  │ Browser │                                                                        │
│  └────┬────┘                                                                        │
│       │ 1. POST /api/workspaces                                                     │
│       │    {template: "nodejs", name: "my-app"}                                     │
│       ▼                                                                             │
│  ┌─────────┐                                                                        │
│  │ API GW  │                                                                        │
│  └────┬────┘                                                                        │
│       │ 2. Validate JWT, check quota                                                │
│       │ 3. Insert into PostgreSQL (status: creating)                                │
│       ▼                                                                             │
│  ┌───────────────┐                                                                  │
│  │ PostgreSQL    │                                                                  │
│  │ workspaces    │                                                                  │
│  │ table         │                                                                  │
│  └───────────────┘                                                                  │
│       │                                                                             │
│       │ 4. Publish event to Redis                                                   │
│       ▼                                                                             │
│  ┌─────────┐                                                                        │
│  │  Redis  │─────────────────────────────────────┐                                  │
│  │ Pub/Sub │                                     │                                  │
│  └─────────┘                                     │                                  │
│                                                  │ 5. Event received                │
│                                                  ▼                                  │
│                                          ┌───────────────┐                          │
│                                          │   Workspace   │                          │
│                                          │   Manager     │                          │
│                                          └───────┬───────┘                          │
│                                                  │                                  │
│       ┌──────────────────────────────────────────┼──────────────────────────────┐   │
│       │ 6. Create Kubernetes Resources           │                              │   │
│       │                                          ▼                              │   │
│       │  ┌─────────────────────────────────────────────────────────────────┐    │   │
│       │  │  a) PersistentVolumeClaim                                       │    │   │
│       │  │     apiVersion: v1                                              │    │   │
│       │  │     kind: PersistentVolumeClaim                                 │    │   │
│       │  │     spec:                                                       │    │   │
│       │  │       accessModes: [ReadWriteOnce]                              │    │   │
│       │  │       resources:                                                │    │   │
│       │  │         requests:                                               │    │   │
│       │  │           storage: 10Gi                                         │    │   │
│       │  └─────────────────────────────────────────────────────────────────┘    │   │
│       │                                          │                              │   │
│       │                                          ▼                              │   │
│       │  ┌─────────────────────────────────────────────────────────────────┐    │   │
│       │  │  b) Pod                                                         │    │   │
│       │  │     - Init Container: git clone, setup                          │    │   │
│       │  │     - Main Container: code-server:4.x                           │    │   │
│       │  │     - Sidecar: metrics-exporter                                 │    │   │
│       │  │     - Volume Mounts: PVC, secrets                               │    │   │
│       │  └─────────────────────────────────────────────────────────────────┘    │   │
│       │                                          │                              │   │
│       │                                          ▼                              │   │
│       │  ┌─────────────────────────────────────────────────────────────────┐    │   │
│       │  │  c) Service (ClusterIP)                                         │    │   │
│       │  │     ports: 8080 (code-server), 3000-3010 (dev servers)          │    │   │
│       │  └─────────────────────────────────────────────────────────────────┘    │   │
│       │                                          │                              │   │
│       │                                          ▼                              │   │
│       │  ┌─────────────────────────────────────────────────────────────────┐    │   │
│       │  │  d) Ingress                                                     │    │   │
│       │  │     host: ws-abc123.devopsee.io                                 │    │   │
│       │  │     tls: cert-manager wildcard                                  │    │   │
│       │  └─────────────────────────────────────────────────────────────────┘    │   │
│       │                                                                         │   │
│       └─────────────────────────────────────────────────────────────────────────┘   │
│                                                  │                                  │
│                                                  │ 7. Watch Pod status              │
│                                                  ▼                                  │
│                                          ┌───────────────┐                          │
│                                          │  Pod Ready    │                          │
│                                          └───────┬───────┘                          │
│                                                  │                                  │
│                                                  │ 8. Update PostgreSQL             │
│                                                  │    status: running               │
│                                                  │    url: ws-abc123.devopsee.io    │
│                                                  ▼                                  │
│  ┌─────────┐                             ┌───────────────┐                          │
│  │ Browser │◀────────────────────────────│   Webhook/    │                          │
│  │(polling │     9. Return workspace     │   SSE Push    │                          │
│  │ or SSE) │        URL to user          └───────────────┘                          │
│  └─────────┘                                                                        │
│       │                                                                             │
│       │ 10. Redirect to IDE                                                         │
│       ▼                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  https://ws-abc123.devopsee.io                                              │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │                        VS Code (code-server)                        │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Terminal WebSocket Flow

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           TERMINAL WEBSOCKET FLOW                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌───────────────────┐                                                              │
│  │  Browser (xterm.js)│                                                              │
│  └─────────┬─────────┘                                                              │
│            │                                                                        │
│            │ 1. WebSocket: wss://api.devopsee.io/ws/terminal/{workspaceId}          │
│            │    Headers: Authorization: Bearer {jwt}                                │
│            ▼                                                                        │
│  ┌───────────────────┐                                                              │
│  │     API Gateway   │                                                              │
│  │  (WebSocket Proxy)│                                                              │
│  └─────────┬─────────┘                                                              │
│            │                                                                        │
│            │ 2. Validate JWT, lookup workspace                                      │
│            │ 3. Get Pod IP from Kubernetes                                          │
│            ▼                                                                        │
│  ┌───────────────────┐                                                              │
│  │  Workspace Pod    │                                                              │
│  │  (code-server)    │                                                              │
│  └─────────┬─────────┘                                                              │
│            │                                                                        │
│            │ 4. Create PTY session (creack/pty)                                     │
│            │    pty.Start(&exec.Cmd{Path: "/bin/bash"})                             │
│            ▼                                                                        │
│  ┌───────────────────────────────────────────────────────────────────────────────┐  │
│  │                           BIDIRECTIONAL STREAM                                │  │
│  │                                                                               │  │
│  │  Browser ◀──────────────────────────────────────────────────────────▶ PTY     │  │
│  │                                                                               │  │
│  │  User types: "ls -la\n"                                                       │  │
│  │       │                                                                       │  │
│  │       ├────▶ WebSocket message ────▶ Write to PTY stdin                       │  │
│  │       │                                                                       │  │
│  │       │                              PTY stdout/stderr ──▶ WebSocket ──┐      │  │
│  │       │                                                                │      │  │
│  │       ◀────────────────────────────────────────────────────────────────┘      │  │
│  │                                                                               │  │
│  │  User sees: "total 24\ndrwxr-xr-x 4 coder coder 4096 Jan 12 10:00 .\n..."     │  │
│  │                                                                               │  │
│  └───────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                     │
│  Special Messages:                                                                  │
│  • Resize: {"type": "resize", "cols": 120, "rows": 40}                              │
│  • Ping/Pong: Keep connection alive                                                 │
│  • Close: Graceful shutdown                                                         │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Security Architecture

### Multi-Layer Security

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              SECURITY LAYERS                                         │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  LAYER 1: EDGE SECURITY                                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • Cloudflare WAF (SQL injection, XSS prevention)                           │    │
│  │  • DDoS protection (Layer 3, 4, 7)                                          │    │
│  │  • Rate limiting (per IP, per user)                                         │    │
│  │  • Bot detection and blocking                                               │    │
│  │  • SSL/TLS termination (TLS 1.3)                                            │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  LAYER 2: APPLICATION SECURITY                                                      │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • JWT validation (RS256 asymmetric)                                        │    │
│  │  • OAuth 2.0 / OIDC authentication                                          │    │
│  │  • RBAC (Role-based access control)                                         │    │
│  │  • CSRF protection                                                          │    │
│  │  • Input validation and sanitization                                        │    │
│  │  • Secure headers (HSTS, CSP, X-Frame-Options)                              │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  LAYER 3: KUBERNETES SECURITY                                                       │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • Network Policies (namespace isolation)                                   │    │
│  │  • Pod Security Standards (restricted)                                      │    │
│  │  • Service Account tokens (least privilege)                                 │    │
│  │  • Resource Quotas (prevent DoS)                                            │    │
│  │  • OPA Gatekeeper (admission control)                                       │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  LAYER 4: CONTAINER SECURITY                                                        │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • Non-root containers                                                      │    │
│  │  • Read-only root filesystem                                                │    │
│  │  • Dropped capabilities (no SYS_ADMIN)                                      │    │
│  │  • Seccomp profiles                                                         │    │
│  │  • AppArmor/SELinux                                                         │    │
│  │  • Image vulnerability scanning (Trivy)                                     │    │
│  │  • Signed images (Cosign)                                                   │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  LAYER 5: DATA SECURITY                                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • Encryption at rest (AES-256)                                             │    │
│  │  • Encryption in transit (TLS 1.3)                                          │    │
│  │  • HashiCorp Vault for secrets                                              │    │
│  │  • Database encryption                                                      │    │
│  │  • Backup encryption                                                        │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  LAYER 6: RUNTIME SECURITY                                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  • Falco (runtime threat detection)                                         │    │
│  │  • Audit logging (all API calls)                                            │    │
│  │  • Anomaly detection                                                        │    │
│  │  • Automated incident response                                              │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Workspace Isolation

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           WORKSPACE ISOLATION MODEL                                  │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  Each workspace runs in complete isolation:                                         │
│                                                                                     │
│  ┌───────────────────────────────────────────────────────────────────────────────┐  │
│  │  NAMESPACE: user-{userId}                                                     │  │
│  │                                                                               │  │
│  │  ┌─────────────────────────────────────────────────────────────────────────┐  │  │
│  │  │  POD: workspace-{workspaceId}                                           │  │  │
│  │  │                                                                         │  │  │
│  │  │  Security Context:                                                      │  │  │
│  │  │  ┌───────────────────────────────────────────────────────────────────┐  │  │  │
│  │  │  │  runAsNonRoot: true                                               │  │  │  │
│  │  │  │  runAsUser: 1000                                                  │  │  │  │
│  │  │  │  runAsGroup: 1000                                                 │  │  │  │
│  │  │  │  fsGroup: 1000                                                    │  │  │  │
│  │  │  │  readOnlyRootFilesystem: true                                     │  │  │  │
│  │  │  │  allowPrivilegeEscalation: false                                  │  │  │  │
│  │  │  │  capabilities:                                                    │  │  │  │
│  │  │  │    drop: [ALL]                                                    │  │  │  │
│  │  │  │  seccompProfile:                                                  │  │  │  │
│  │  │  │    type: RuntimeDefault                                           │  │  │  │
│  │  │  └───────────────────────────────────────────────────────────────────┘  │  │  │
│  │  │                                                                         │  │  │
│  │  │  Resource Limits:                                                       │  │  │
│  │  │  ┌───────────────────────────────────────────────────────────────────┐  │  │  │
│  │  │  │  cpu: "2000m" (2 cores max)                                       │  │  │  │
│  │  │  │  memory: "4Gi" (4GB max)                                          │  │  │  │
│  │  │  │  ephemeral-storage: "5Gi"                                         │  │  │  │
│  │  │  └───────────────────────────────────────────────────────────────────┘  │  │  │
│  │  │                                                                         │  │  │
│  │  └─────────────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                               │  │
│  │  NETWORK POLICY:                                                              │  │
│  │  ┌─────────────────────────────────────────────────────────────────────────┐  │  │
│  │  │  ingress:                                                               │  │  │
│  │  │    - from:                                                              │  │  │
│  │  │        - namespaceSelector:                                             │  │  │
│  │  │            matchLabels:                                                 │  │  │
│  │  │              name: ingress-nginx   # Only from ingress                  │  │  │
│  │  │                                                                         │  │  │
│  │  │  egress:                                                                │  │  │
│  │  │    - to:                                                                │  │  │
│  │  │        - ipBlock:                                                       │  │  │
│  │  │            cidr: 0.0.0.0/0        # Allow internet                      │  │  │
│  │  │            except:                                                      │  │  │
│  │  │              - 10.0.0.0/8         # Block internal network              │  │  │
│  │  │              - 172.16.0.0/12      # Block internal network              │  │  │
│  │  │              - 192.168.0.0/16     # Block internal network              │  │  │
│  │  │    - to:                                                                │  │  │
│  │  │        - namespaceSelector:                                             │  │  │
│  │  │            matchLabels:                                                 │  │  │
│  │  │              name: kube-dns       # Allow DNS                           │  │  │
│  │  └─────────────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                               │  │
│  └───────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                     │
│  User A's workspace CANNOT:                                                         │
│  ❌ Access User B's files                                                           │
│  ❌ Access internal Kubernetes services                                             │
│  ❌ Access the Kubernetes API                                                       │
│  ❌ Access other pods/namespaces                                                    │
│  ❌ Escalate privileges                                                             │
│  ❌ Access host filesystem                                                          │
│                                                                                     │
│  User A's workspace CAN:                                                            │
│  ✅ Access the internet (npm, pip, etc.)                                            │
│  ✅ Access their own files (PVC)                                                    │
│  ✅ Run processes inside their container                                            │
│  ✅ Listen on ports (via ingress proxy)                                             │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Scaling Strategy

### Horizontal Pod Autoscaling

```yaml
# Workspace Manager HPA
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: workspace-manager-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: workspace-manager
  minReplicas: 2
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

### Cluster Autoscaling

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           CLUSTER AUTOSCALING                                        │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │                         Kubernetes Cluster                                   │    │
│  │                                                                             │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  System Node Pool (2-4 nodes, always on)                            │    │    │
│  │  │  • Core services (API, Auth, Monitoring)                            │    │    │
│  │  │  • Cannot scale to 0                                                │    │    │
│  │  │  • Instance: t3.medium / e2-medium                                  │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │                                                                             │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  Workspace Node Pool (0-100 nodes, auto-scaling)                    │    │    │
│  │  │  • User workspace pods only                                         │    │    │
│  │  │  • Scales based on pending pods                                     │    │    │
│  │  │  • Instance: t3.large / e2-standard-4                               │    │    │
│  │  │  • Spot/Preemptible instances for cost saving                       │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │                                                                             │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │  GPU Node Pool (0-10 nodes, optional)                               │    │    │
│  │  │  • ML/AI workspaces                                                 │    │    │
│  │  │  • Instance: g4dn.xlarge / n1-standard-4 + T4                       │    │    │
│  │  └─────────────────────────────────────────────────────────────────────┘    │    │
│  │                                                                             │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
│  Cluster Autoscaler Configuration:                                                  │
│  • scale-down-delay-after-add: 10m                                                  │
│  • scale-down-unneeded-time: 10m                                                    │
│  • scale-down-utilization-threshold: 0.5                                            │
│  • max-node-provision-time: 15m                                                     │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Cost Optimization: Workspace Hibernation

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           HIBERNATION STRATEGY                                       │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ACTIVE STATE (User working)                                                        │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  Pod: Running                                                               │    │
│  │  PVC: Bound                                                                 │    │
│  │  Ingress: Active                                                            │    │
│  │  Cost: $$$ (CPU + Memory billed)                                            │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│       │                                                                             │
│       │ User idle for 30 minutes                                                    │
│       ▼                                                                             │
│  HIBERNATED STATE                                                                   │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  Pod: Deleted (0 replicas)                                                  │    │
│  │  PVC: Retained (files safe)                                                 │    │
│  │  Ingress: Points to "wake-up" service                                       │    │
│  │  Cost: $ (only storage billed)                                              │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│       │                                                                             │
│       │ User visits workspace URL                                                   │
│       ▼                                                                             │
│  WAKING UP                                                                          │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  1. Ingress intercepts request                                              │    │
│  │  2. "Wake-up" service triggers workspace manager                            │    │
│  │  3. Pod is recreated with same PVC                                          │    │
│  │  4. User sees "Waking up..." loading screen                                 │    │
│  │  5. Pod ready → User redirected to IDE                                      │    │
│  │  6. All files exactly as they left them                                     │    │
│  │                                                                             │    │
│  │  Wake-up time: ~5-10 seconds                                                │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│       │                                                                             │
│       ▼                                                                             │
│  ACTIVE STATE (User working again)                                                  │
│                                                                                     │
│  ═══════════════════════════════════════════════════════════════════════════════    │
│                                                                                     │
│  ARCHIVED STATE (After 30 days inactive)                                            │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │  Pod: Deleted                                                               │    │
│  │  PVC: Backed up to MinIO, then deleted                                      │    │
│  │  Cost: ¢ (only cold storage)                                                │    │
│  │  Restore time: ~1-2 minutes                                                 │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Next Steps

1. **Read `03-project-setup.md`** - Initial project structure and Docker Compose setup
2. **Read `04-kubernetes-manifests.md`** - Complete K8s configurations
3. **Read `05-cicd-pipeline.md`** - GitHub Actions and ArgoCD setup

