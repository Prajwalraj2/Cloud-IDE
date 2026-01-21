#!/bin/bash
# =============================================================================
# DevOpsee Workspace - Entrypoint Script
# =============================================================================
#
# PURPOSE:
# This script runs when the container starts. It:
# 1. Sets up the environment
# 2. Runs any initialization tasks
# 3. Starts code-server
#
# WHY ENTRYPOINT SCRIPT?
# - Allows dynamic configuration at startup
# - Can run initialization logic before main process
# - Handles signals properly for graceful shutdown
#
# =============================================================================

set -e  # Exit on error

# -----------------------------------------------------------------------------
# COLORS FOR OUTPUT
# -----------------------------------------------------------------------------
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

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
echo "║           Cloud Development Environment                               ║"
echo "║                                                                       ║"
echo "╚═══════════════════════════════════════════════════════════════════════╝"
echo ""

# -----------------------------------------------------------------------------
# ENVIRONMENT INFO
# -----------------------------------------------------------------------------
log_info "Starting DevOpsee Workspace..."
log_info "User: $(whoami)"
log_info "Home: $HOME"
log_info "Workspace: ${WORKSPACE_DIR:-/home/coder/workspace}"
log_info "code-server version: $(code-server --version 2>/dev/null | head -n1 || echo 'unknown')"

# -----------------------------------------------------------------------------
# GIT CONFIGURATION
# -----------------------------------------------------------------------------
# Set up basic git config if not already set
if [ -z "$(git config --global user.email 2>/dev/null)" ]; then
    log_info "Setting up default git configuration..."
    git config --global init.defaultBranch main
    git config --global core.editor "code-server --wait"
    git config --global pull.rebase false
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
# CODE-SERVER CONFIGURATION
# -----------------------------------------------------------------------------
# Create code-server config if it doesn't exist
CONFIG_DIR="$HOME/.config/code-server"
CONFIG_FILE="$CONFIG_DIR/config.yaml"

if [ ! -f "$CONFIG_FILE" ]; then
    log_info "Creating code-server configuration..."
    mkdir -p "$CONFIG_DIR"
    cat > "$CONFIG_FILE" << EOF
# DevOpsee code-server configuration
# This file is auto-generated on first start

bind-addr: 0.0.0.0:8080
auth: none
cert: false
disable-telemetry: true
disable-update-check: true

# User data directory
user-data-dir: /home/coder/.local/share/code-server

# Extensions directory
extensions-dir: /home/coder/.local/share/code-server/extensions
EOF
fi

# -----------------------------------------------------------------------------
# CLONE REPO IF GIT_URL IS SET
# -----------------------------------------------------------------------------
# If GIT_URL environment variable is set, clone the repository
if [ -n "$GIT_URL" ]; then
    log_info "Git repository URL detected: $GIT_URL"
    
    # Only clone if workspace is empty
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
# INSTALL DEPENDENCIES (if package.json exists)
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
# If user provides a .devopsee/init.sh script, run it
INIT_SCRIPT="$WORKSPACE_DIR/.devopsee/init.sh"
if [ -f "$INIT_SCRIPT" ]; then
    log_info "Running custom init script..."
    chmod +x "$INIT_SCRIPT"
    source "$INIT_SCRIPT" || log_warn "Custom init script failed"
fi

# -----------------------------------------------------------------------------
# SIGNAL HANDLING
# -----------------------------------------------------------------------------
# Trap SIGTERM and SIGINT for graceful shutdown
# This is important for Kubernetes pod termination
cleanup() {
    log_info "Received shutdown signal, cleaning up..."
    # Add any cleanup tasks here
    exit 0
}

trap cleanup SIGTERM SIGINT

# -----------------------------------------------------------------------------
# START CODE-SERVER
# -----------------------------------------------------------------------------
log_success "Starting code-server..."
echo ""
log_info "Access your workspace at: http://localhost:8080"
log_info "In Kubernetes: https://your-workspace-url.devopsee.io"
echo ""

# exec replaces the shell with code-server
# This makes code-server PID 1, which properly handles signals
# "$@" passes all arguments from CMD in Dockerfile
exec code-server "$WORKSPACE_DIR" "$@"

