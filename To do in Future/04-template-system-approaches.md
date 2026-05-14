# Template System - Approaches to Decide

> **Status**: Decision Pending
> **Priority**: High
> **Date Added**: May 14, 2026

---

## Overview

The template system allows users to create workspaces with pre-configured projects (React, Express, Flask, etc.) instead of empty containers.

**Goal**: User creates workspace → Opens IDE → Sees running app immediately

---

## Approach A: Files in Git Repository (Copy on Startup)

### How it works

```
containers/
└── templates/
    ├── react-vite/
    │   ├── template.json      # Metadata
    │   └── files/             # Starter files
    │       ├── package.json
    │       ├── src/
    │       │   ├── App.tsx
    │       │   └── main.tsx
    │       ├── vite.config.ts
    │       └── index.html
    │
    ├── node-express/
    │   ├── template.json
    │   └── files/
    │
    └── python-flask/
        ├── template.json
        └── files/
```

### Implementation

1. Templates stored as files in Git repo
2. On workspace creation, operator uses an InitContainer to copy files
3. Then runs `npm install` on first startup

### Pros
- Simple, version controlled
- Single base image (smaller total storage)
- Easy to add new templates (just add files)
- No need to rebuild images

### Cons
- **Slow first startup** (npm install takes 30-60 seconds)
- User waits before seeing running app
- More complex operator logic

### First Startup Time
```
Pod starts → Copy files → npm install → Start server → Ready
   ~5s          ~2s         ~30-60s        ~5s         = 45-70s
```

---

## Approach B: Baked into Container Images (Current Choice)

### How it works

```
containers/
├── workspace-base/           # Ubuntu + common tools
├── workspace-node/           # Node.js (no starter files)
├── workspace-python/         # Python (no starter files)
│
└── workspace-react/          # TEMPLATE IMAGE
    ├── Dockerfile            # FROM workspace-base
    ├── vite.config.ts        # Vite configuration
    ├── scripts/
    │   └── entrypoint.sh     # Auto-starts dev server
    └── (React app created during build)
```

### Implementation

1. Each template has its own Docker image
2. Image includes pre-created project + node_modules pre-installed
3. Entrypoint script auto-starts dev server
4. Pod just starts - everything ready!

### Pros
- **Instant startup** - no npm install needed
- User sees running app in ~10 seconds
- Better UX
- Simpler operator (just change image name)

### Cons
- More images to maintain (one per template)
- Larger images (node_modules included)
- Need to rebuild image to update template
- More Docker Hub storage

### First Startup Time
```
Pod starts → Entrypoint runs → Start server → Ready
   ~5s           ~2s              ~3s        = ~10s
```

---

## Approach C: Hybrid (Future Enhancement)

### How it works

- Template **files** stored in Git (for version control)
- Template **metadata** stored in database (for UI listing)
- Template **images** built from files (for fast startup)

### Implementation

1. Add templates as files in `containers/templates/`
2. CI/CD pipeline builds images automatically
3. Metadata synced to database for API/UI
4. Users get fast startup

### Pros
- Best of both worlds
- Version controlled templates
- Fast startup
- Easy to add templates (add files, CI builds image)

### Cons
- More complex CI/CD setup
- Need to manage image versions

---

## Comparison Table

| Aspect | Approach A (Copy) | Approach B (Baked) | Approach C (Hybrid) |
|--------|-------------------|--------------------|--------------------|
| First startup | 45-70s | **~10s** | ~10s |
| User experience | Waiting | **Instant** | Instant |
| Image count | 1-3 base | 1 per template | 1 per template |
| Template updates | Instant | Rebuild image | CI rebuilds |
| Complexity | Medium | **Simple** | High |
| Maintenance | Low | Medium | Medium |

---

## Recommended Decision

**For MVP**: Approach B (Baked Images)
- Best user experience (instant startup)
- Simplest to implement
- Can migrate to Hybrid later

**For Production**: Approach C (Hybrid)
- Automated image building
- Version controlled templates
- Easy to add new templates

---

## Templates to Start With

| Template | Based On | Default Port | Start Command |
|----------|----------|--------------|---------------|
| React + Vite | workspace-node | 5173 | `npm run dev` |
| Node + Express | workspace-node | 3000 | `node index.js` |
| Python + Flask | workspace-python | 5000 | `python app.py` |

---

## Auto-Start Options

### Option A: Background Process
```bash
# Entrypoint runs server in background
npm run dev &
sleep infinity  # Keep container alive
```
**Pros**: Container doesn't die when server crashes
**Cons**: Server output not visible, hard to restart

### Option B: Foreground Process (Current)
```bash
# Entrypoint runs server in foreground
exec npm run dev
```
**Pros**: Server output visible, easy to see logs
**Cons**: Container dies if server crashes

### Option C: Process Manager (Recommended for Production)
```bash
# Use supervisord or similar
supervisord -c /etc/supervisor/supervisord.conf
```
**Pros**: Multiple processes, auto-restart, logging
**Cons**: More complex setup

---

## Decision Checklist

- [ ] Which approach? (A, B, or C)
- [ ] Which templates to start with?
- [ ] How should auto-start work?
- [ ] Should container die if server crashes?

---

## Current Status

You've already started implementing **Approach B** with the React template:
- ✅ Created `workspace-react` Dockerfile
- ✅ Built and pushed image to Docker Hub
- ✅ Added to CRD and operator
- ⚠️ Having issues with Kubernetes probes (being debugged)
