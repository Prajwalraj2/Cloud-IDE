#!/bin/bash
# =============================================================================
# DevOpsee React Workspace - Entrypoint Script
# =============================================================================
#
# PURPOSE:
# Runs when the React container starts. Unlike the base entrypoint (which does
# "sleep infinity"), this one:
#   1. Sets up the environment (git config, workspace dir)
#   2. Optionally clones a git repo
#   3. Installs npm dependencies if node_modules is missing
#   4. Starts the Vite dev server on port 5173
#   5. Restarts the server if it crashes (keeps the preview alive)
#
# WHY AUTO-START?
# The whole point of the React workspace is "open it and see your app".
# The preview pane will detect port 5173 within 15 seconds of pod start.
# No manual "npm run dev" needed.
#
# =============================================================================

set -e

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info()    { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[SUCCESS]${NC} $1"; }
log_warn()    { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error()   { echo -e "${RED}[ERROR]${NC} $1"; }

# -----------------------------------------------------------------------------
# BANNER
# -----------------------------------------------------------------------------
echo ""
echo "╔═══════════════════════════════════════════════════════════╗"
echo "║                                                           ║"
echo "║     DevOpsee — React + TypeScript Workspace              ║"
echo "║     Powered by Vite                                      ║"
echo "║                                                           ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""

# -----------------------------------------------------------------------------
# ENVIRONMENT INFO
# -----------------------------------------------------------------------------
log_info "User: $(whoami)"
log_info "Workspace: ${WORKSPACE_DIR:-/home/coder/workspace}"

# -----------------------------------------------------------------------------
# LOAD NVM SO NODE/NPM ARE AVAILABLE
# -----------------------------------------------------------------------------
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"

# Verify node is available
if ! command -v node &>/dev/null; then
    log_error "Node.js not found. Check NVM installation."
    exit 1
fi

log_info "Node: $(node --version)  npm: $(npm --version)"

# -----------------------------------------------------------------------------
# GIT CONFIGURATION
# -----------------------------------------------------------------------------
if [ -z "$(git config --global user.email 2>/dev/null)" ]; then
    git config --global init.defaultBranch main
    git config --global pull.rebase false
    git config --global core.autocrlf input
fi

# -----------------------------------------------------------------------------
# WORKSPACE DIRECTORY
# -----------------------------------------------------------------------------
WORKSPACE_DIR="${WORKSPACE_DIR:-/home/coder/workspace}"
mkdir -p "$WORKSPACE_DIR"
cd "$WORKSPACE_DIR"

# -----------------------------------------------------------------------------
# CLONE REPO IF GIT_URL IS SET
# (User imported from GitHub instead of using the template)
# -----------------------------------------------------------------------------
if [ -n "$GIT_URL" ]; then
    log_info "Git URL detected: $GIT_URL"

    if [ -z "$(ls -A $WORKSPACE_DIR 2>/dev/null)" ]; then
        log_info "Cloning repository..."
        BRANCH="${GIT_BRANCH:-main}"

        if git clone --branch "$BRANCH" "$GIT_URL" "$WORKSPACE_DIR" 2>/dev/null; then
            log_success "Repository cloned successfully."
        else
            log_warn "Clone failed. Starting with template project."
        fi
    else
        log_info "Workspace not empty, skipping clone."
    fi
fi

# -----------------------------------------------------------------------------
# INSTALL DEPENDENCIES IF MISSING
#
# node_modules is baked into the image for the template project.
# But if a git repo was cloned, node_modules won't be there.
# Also handles the case where someone deleted node_modules.
# -----------------------------------------------------------------------------
if [ ! -d "$WORKSPACE_DIR/node_modules" ] && [ -f "$WORKSPACE_DIR/package.json" ]; then
    log_info "Installing npm dependencies..."
    npm install --silent
    log_success "Dependencies installed."
else
    log_info "node_modules found, skipping install."
fi

# Check vite.config.ts exists (for cloned repos that might not have our config)
if [ ! -f "$WORKSPACE_DIR/vite.config.ts" ] && [ ! -f "$WORKSPACE_DIR/vite.config.js" ]; then
    log_warn "No vite.config found. Vite may not listen on 0.0.0.0."
    log_warn "Add server.host='0.0.0.0' to your vite.config.ts for the preview to work."
fi

# -----------------------------------------------------------------------------
# SIGNAL HANDLING
# For clean shutdown when Kubernetes stops the pod (SIGTERM)
# -----------------------------------------------------------------------------
VITE_PID=""

cleanup() {
    log_info "Shutting down..."
    if [ -n "$VITE_PID" ] && kill -0 "$VITE_PID" 2>/dev/null; then
        kill "$VITE_PID"
    fi
    exit 0
}

trap cleanup SIGTERM SIGINT

# -----------------------------------------------------------------------------
# START VITE DEV SERVER WITH AUTO-RESTART
#
# We run Vite in a loop so that if the user does something like
# "npm install some-package" which briefly stops the server, or if
# Vite crashes, it automatically comes back up.
#
# The loop waits 3 seconds between restarts to avoid a tight crash loop.
# After 5 consecutive crashes within 10 seconds, it gives up and keeps
# sleeping (the terminal is still available for debugging).
# -----------------------------------------------------------------------------
log_success "Starting Vite dev server on port 5173..."
echo ""

CRASH_COUNT=0
MAX_CRASHES=5
LAST_CRASH_TIME=0

while true; do
    NOW=$(date +%s)

    # Reset crash counter if last crash was more than 30 seconds ago
    if [ $((NOW - LAST_CRASH_TIME)) -gt 30 ]; then
        CRASH_COUNT=0
    fi

    if [ $CRASH_COUNT -ge $MAX_CRASHES ]; then
        log_error "Vite crashed $MAX_CRASHES times in a row. Stopping auto-restart."
        log_error "Check the terminal for errors. Run 'npm run dev' manually to restart."
        # Don't exit — keep the pod alive so terminal still works
        sleep infinity &
        wait $!
        break
    fi

    # Start Vite
    # --host 0.0.0.0 → accept connections from outside the container
    # --port 5173    → use our expected port
    npm run dev -- --host 0.0.0.0 --port 5173 &
    VITE_PID=$!

    # Wait for Vite to exit
    wait $VITE_PID
    EXIT_CODE=$?

    # If exit code is 0, it was a clean exit (unlikely during dev, but possible)
    if [ $EXIT_CODE -eq 0 ]; then
        log_info "Vite exited cleanly. Restarting..."
    else
        CRASH_COUNT=$((CRASH_COUNT + 1))
        LAST_CRASH_TIME=$(date +%s)
        log_warn "Vite exited with code $EXIT_CODE (crash $CRASH_COUNT/$MAX_CRASHES). Restarting in 3s..."
        sleep 3
    fi
done