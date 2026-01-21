# 🚀 DevOpsee Workspace - Kubernetes Deployment

This folder contains Kubernetes manifests to deploy a sample workspace.

## Files Explained

| File | What it does |
|------|--------------|
| `namespace.yaml` | Creates isolated namespace `devopsee-workspaces` |
| `workspace-pod.yaml` | Runs the actual container with code-server |
| `workspace-service.yaml` | Creates internal networking to the pod |
| `workspace-ingress.yaml` | Routes external traffic via URL to the pod |
| `kustomization.yaml` | Groups all files for easy deployment |

## Quick Start

### Step 1: Start Minikube Tunnel (in a separate terminal)

```powershell
minikube tunnel
```

Keep this running! It creates a route from your PC to the cluster.

### Step 2: Deploy the Workspace

```powershell
kubectl apply -k k8s/workspace-sample/
```

### Step 3: Check Pod Status

```powershell
kubectl get pods -n devopsee-workspaces -w
```

Wait until STATUS shows `Running`.

### Step 4: Access the Workspace

Open in browser: http://workspace-demo.127.0.0.1.nip.io

## Useful Commands

```powershell
# View all resources
kubectl get all -n devopsee-workspaces

# View pod logs
kubectl logs workspace-demo -n devopsee-workspaces

# Shell into the pod
kubectl exec -it workspace-demo -n devopsee-workspaces -- bash

# Delete everything
kubectl delete -k k8s/workspace-sample/
```

## Architecture

```
Browser
   │
   ▼
http://workspace-demo.127.0.0.1.nip.io
   │
   ▼ (minikube tunnel routes traffic)
┌─────────────────────────────────────────┐
│  Minikube Cluster                       │
│  ┌───────────────────────────────────┐  │
│  │  Ingress Controller (nginx)       │  │
│  │  Matches: workspace-demo.*.nip.io │  │
│  └───────────────┬───────────────────┘  │
│                  │                      │
│                  ▼                      │
│  ┌───────────────────────────────────┐  │
│  │  Service: workspace-demo-svc      │  │
│  │  Routes to pod with label         │  │
│  │  workspace-id: demo               │  │
│  └───────────────┬───────────────────┘  │
│                  │                      │
│                  ▼                      │
│  ┌───────────────────────────────────┐  │
│  │  Pod: workspace-demo              │  │
│  │  ┌─────────────────────────────┐  │  │
│  │  │  Container: code-server     │  │  │
│  │  │  Image: workspace-node      │  │  │
│  │  │  Port: 8080 (VS Code UI)    │  │  │
│  │  └─────────────────────────────┘  │  │
│  └───────────────────────────────────┘  │
│                                         │
└─────────────────────────────────────────┘
```

