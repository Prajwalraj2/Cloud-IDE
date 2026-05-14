#!/bin/bash
# =============================================================================
# DevOpsee Workspace - Entrypoint Script (Lightweight)
# =============================================================================
#
# PURPOSE:
# This script runs when the container starts. It:
# 1. Sets up the environment
# 2. Runs any initialization tasks
# 3. Keeps the container running (sleep infinity)
#
# The custom IDE frontend interacts via kubectl exec for:
# - Terminal sessions (WebSocket)
# - File operations (REST API)
#
# =============================================================================

set -e

# -----------------------------------------------------------------------------
# COLORS FOR OUTPUT
# -----------------------------------------------------------------------------
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

# -----------------------------------------------------------------------------
# LOGGING FUNCTIONS
# -----------------------------------------------------------------------------
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# -----------------------------------------------------------------------------
# BANNER
# -----------------------------------------------------------------------------
echo ""
echo "╔═══════════════════════════════════════════════════════════════════════╗"
echo "║                                                                       ║"
echo "║     ____              ___                                             ║"
echo "║    |  _ \  _____   __/ _ \ _ __  ___  ___  ___                        ║"
echo "║    | | | |/ _ \ \ / / | | | '_ \/ __|/ _ \/ _ \                       ║"
echo "║    | |_| |  __/\ V /| |_| | |_) \__ \  __/  __/                       ║"
echo "║    |____/ \___| \_/  \___/| .__/|___/\___|\___|                       ║"
echo "║                           |_|                                         ║"
echo "║                                                                       ║"
echo "║           Cloud Development Environment (Lite)                        ║"
echo "║                                                                       ║"
echo "╚═══════════════════════════════════════════════════════════════════════╝"
echo ""

# -----------------------------------------------------------------------------
# ENVIRONMENT INFO
# -----------------------------------------------------------------------------
log_info "Starting DevOpsee Workspace (Lightweight)..."
log_info "User: $(whoami)"
log_info "Home: $HOME"
log_info "Workspace: ${WORKSPACE_DIR:-/home/coder/workspace}"

# -----------------------------------------------------------------------------
# GIT CONFIGURATION
# -----------------------------------------------------------------------------
if [ -z "$(git config --global user.email 2>/dev/null)" ]; then
    log_info "Setting up default git configuration..."
    git config --global init.defaultBranch main
    git config --global pull.rebase false
    git config --global core.autocrlf input
fi

# -----------------------------------------------------------------------------
# WORKSPACE DIRECTORY SETUP
# -----------------------------------------------------------------------------
WORKSPACE_DIR="${WORKSPACE_DIR:-/home/coder/workspace}"

if [ ! -d "$WORKSPACE_DIR" ]; then
    log_info "Creating workspace directory..."
    mkdir -p "$WORKSPACE_DIR"
fi

cd "$WORKSPACE_DIR"

# -----------------------------------------------------------------------------
# CLONE REPO IF GIT_URL IS SET
# -----------------------------------------------------------------------------
if [ -n "$GIT_URL" ]; then
    log_info "Git repository URL detected: $GIT_URL"
    
    if [ -z "$(ls -A $WORKSPACE_DIR 2>/dev/null)" ]; then
        log_info "Cloning repository..."
        BRANCH="${GIT_BRANCH:-main}"
        
        if git clone --branch "$BRANCH" "$GIT_URL" "$WORKSPACE_DIR" 2>/dev/null; then
            log_success "Repository cloned successfully!"
        else
            log_warn "Failed to clone repository. Starting with empty workspace."
        fi
    else
        log_info "Workspace not empty, skipping clone."
    fi
fi

# -----------------------------------------------------------------------------
# INSTALL DEPENDENCIES (if package.json exists and AUTO_INSTALL is set)
# -----------------------------------------------------------------------------
if [ -f "$WORKSPACE_DIR/package.json" ] && [ -n "$AUTO_INSTALL" ]; then
    log_info "package.json found, installing dependencies..."
    
    if command -v npm &> /dev/null; then
        npm install --silent 2>/dev/null || log_warn "npm install failed"
    fi
fi

# -----------------------------------------------------------------------------
# RUN CUSTOM INIT SCRIPT
# -----------------------------------------------------------------------------
INIT_SCRIPT="$WORKSPACE_DIR/.devopsee/init.sh"
if [ -f "$INIT_SCRIPT" ]; then
    log_info "Running custom init script..."
    chmod +x "$INIT_SCRIPT"
    source "$INIT_SCRIPT" || log_warn "Custom init script failed"
fi

# -----------------------------------------------------------------------------
# SIGNAL HANDLING
# -----------------------------------------------------------------------------
cleanup() {
    log_info "Received shutdown signal, cleaning up..."
    exit 0
}

trap cleanup SIGTERM SIGINT

# -----------------------------------------------------------------------------
# START MAIN PROCESS
# -----------------------------------------------------------------------------
log_success "Workspace ready!"
echo ""
log_info "This workspace is managed by DevOpsee Custom IDE"
log_info "Terminal and file access via the web interface"
echo ""

# Execute the command passed to the container (default: sleep infinity)
exec "$@"
