#!/bin/bash
# =============================================================================
# DevOpsee React Workspace Entrypoint
# =============================================================================
#
# This script:
# 1. Starts the Vite dev server in background
# 2. Starts code-server
#
# =============================================================================

set -e

# Source NVM
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"

# Workspace directory
WORKSPACE_DIR="/home/coder/workspace"

echo "🚀 Starting DevOpsee React Workspace..."

# Start Vite dev server in background
cd "$WORKSPACE_DIR"
echo "📦 Starting Vite dev server on port 5173..."
npm run dev > /tmp/vite.log 2>&1 &
VITE_PID=$!
echo "   Vite started with PID: $VITE_PID"

# Wait a moment for Vite to start
sleep 2

# Start code-server
echo "💻 Starting code-server on port 8080..."
exec code-server \
    --bind-addr 0.0.0.0:8080 \
    --auth none \
    --disable-telemetry \
    "$WORKSPACE_DIR"

