# =============================================================================
# DevOpsee - Node.js Workspace Image
# =============================================================================
#
# PURPOSE:
# Node.js development environment for DevOpsee workspaces.
# Extends workspace-base with Node.js, npm, yarn, and common tools.
#
# INCLUDES:
# - Node.js 20 LTS (via nvm for flexibility)
# - npm (latest)
# - yarn
# - pnpm
# - TypeScript (global)
# - Common Node.js development tools
#
# DEVOPS CONCEPTS:
# - Image inheritance (FROM workspace-base)
# - Build arguments for version flexibility
# - Layer optimization
#
# =============================================================================

# -----------------------------------------------------------------------------
# EXTEND BASE IMAGE
# -----------------------------------------------------------------------------
# In production, this would be: FROM devopsee/workspace-base:latest
# For local development, we'll use the local build
# -----------------------------------------------------------------------------
ARG BASE_IMAGE=devopsee/workspace-base:latest
FROM ${BASE_IMAGE}

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
ARG NODE_VERSION=20
ARG NVM_VERSION=0.40.1

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL org.opencontainers.image.title="DevOpsee Workspace - Node.js"
LABEL org.opencontainers.image.description="Node.js development environment for DevOpsee"
LABEL devopsee.workspace.template="nodejs"
LABEL devopsee.workspace.language="javascript,typescript"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV NODE_VERSION=${NODE_VERSION} \
    NVM_DIR=/home/coder/.nvm \
    # Add nvm managed node to PATH (nvm doesn't like NPM_CONFIG_PREFIX, so we skip it)
    PATH=/home/coder/.nvm/versions/node/v20/bin:/home/coder/.local/bin:$PATH

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR INSTALLATIONS
# -----------------------------------------------------------------------------
# Need root to install system packages
# We'll switch back to coder user after
# -----------------------------------------------------------------------------
USER root

# -----------------------------------------------------------------------------
# INSTALL NODE.JS DEPENDENCIES
# -----------------------------------------------------------------------------
# Some npm packages need these for building native modules
# -----------------------------------------------------------------------------
RUN apt-get update && apt-get install -y --no-install-recommends \
    # For node-gyp (native modules)
    python3 \
    python3-pip \
    # Cleanup
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# -----------------------------------------------------------------------------
# SWITCH BACK TO CODER USER
# -----------------------------------------------------------------------------
USER coder

# -----------------------------------------------------------------------------
# INSTALL NVM (Node Version Manager)
# -----------------------------------------------------------------------------
# NVM allows users to switch Node.js versions easily
# This is helpful when working with different projects
#
# Why NVM over direct Node.js installation?
# - Users can switch versions: nvm use 18, nvm use 20
# - Doesn't require root to install new versions
# - Industry standard for Node.js development
# -----------------------------------------------------------------------------
RUN curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v${NVM_VERSION}/install.sh | bash

# -----------------------------------------------------------------------------
# INSTALL NODE.JS
# -----------------------------------------------------------------------------
# Source nvm and install Node.js
# The complex command is needed because nvm is a shell function
# We unset NPM_CONFIG_PREFIX as nvm doesn't like it
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    nvm install ${NODE_VERSION} && \
    nvm alias default ${NODE_VERSION}"

# -----------------------------------------------------------------------------
# INSTALL GLOBAL NPM PACKAGES
# -----------------------------------------------------------------------------
# These are commonly used tools that should be available globally
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    # Update npm to latest
    npm install -g npm@latest && \
    # Package managers
    npm install -g yarn pnpm && \
    # TypeScript
    npm install -g typescript ts-node && \
    # Development tools
    npm install -g nodemon && \
    # Linting & Formatting
    npm install -g eslint prettier && \
    # Process manager (useful for running multiple services)
    npm install -g pm2 && \
    # HTTP client for testing APIs
    npm install -g http-server"

# -----------------------------------------------------------------------------
# CONFIGURE SHELL FOR NVM
# -----------------------------------------------------------------------------
# Add nvm initialization to .bashrc so it's available in all terminals
# -----------------------------------------------------------------------------
RUN echo '' >> /home/coder/.bashrc && \
    echo '# NVM Configuration' >> /home/coder/.bashrc && \
    echo 'export NVM_DIR="$HOME/.nvm"' >> /home/coder/.bashrc && \
    echo '[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"' >> /home/coder/.bashrc && \
    echo '[ -s "$NVM_DIR/bash_completion" ] && \. "$NVM_DIR/bash_completion"' >> /home/coder/.bashrc && \
    echo '' >> /home/coder/.bashrc && \
    echo '# Node.js aliases' >> /home/coder/.bashrc && \
    echo 'alias nrd="npm run dev"' >> /home/coder/.bashrc && \
    echo 'alias nrs="npm run start"' >> /home/coder/.bashrc && \
    echo 'alias nrb="npm run build"' >> /home/coder/.bashrc && \
    echo 'alias nrt="npm run test"' >> /home/coder/.bashrc && \
    echo 'alias ni="npm install"' >> /home/coder/.bashrc && \
    echo 'alias ya="yarn add"' >> /home/coder/.bashrc && \
    echo 'alias yr="yarn remove"' >> /home/coder/.bashrc

# -----------------------------------------------------------------------------
# COPY NODE-SPECIFIC SCRIPTS
# -----------------------------------------------------------------------------
COPY --chown=coder:coder scripts/ /opt/devopsee/scripts/

# Make scripts executable
USER root
RUN chmod +x /opt/devopsee/scripts/*.sh 2>/dev/null || true
USER coder

# -----------------------------------------------------------------------------
# CREATE SAMPLE PROJECT STRUCTURE
# -----------------------------------------------------------------------------
# Create a minimal package.json so users have something to start with
# This can be overwritten when they clone a repo or upload files
# -----------------------------------------------------------------------------
RUN mkdir -p /home/coder/workspace && \
    echo '{\n  "name": "devopsee-workspace",\n  "version": "1.0.0",\n  "description": "DevOpsee Node.js Workspace",\n  "main": "index.js",\n  "scripts": {\n    "start": "node index.js",\n    "dev": "nodemon index.js",\n    "test": "echo \\"No tests specified\\" && exit 0"\n  },\n  "keywords": [],\n  "author": "",\n  "license": "MIT"\n}' > /home/coder/workspace/package.json && \
    echo '// Welcome to DevOpsee! 🚀\n// Start coding below:\n\nconsole.log("Hello from DevOpsee!");\n' > /home/coder/workspace/index.js && \
    echo '# DevOpsee Workspace\n\nWelcome to your Node.js development environment!\n\n## Quick Start\n\n```bash\n# Install dependencies\nnpm install\n\n# Run in development mode\nnpm run dev\n\n# Or start directly\nnpm start\n```\n\n## Available Tools\n\n- Node.js 20 LTS\n- npm, yarn, pnpm\n- TypeScript\n- ESLint, Prettier\n- nodemon\n- PM2\n\nHappy coding! 🎉' > /home/coder/workspace/README.md

# -----------------------------------------------------------------------------
# VERIFY INSTALLATION
# -----------------------------------------------------------------------------
# This runs during build to verify everything installed correctly
# If any command fails, the build will fail (good for CI/CD)
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    echo '=== Node.js Installation Verification ===' && \
    echo 'Node.js version:' && node --version && \
    echo 'npm version:' && npm --version && \
    echo 'yarn version:' && yarn --version && \
    echo 'pnpm version:' && pnpm --version && \
    echo 'TypeScript version:' && tsc --version && \
    echo '=== Verification Complete ==='"

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
# Additional ports commonly used in Node.js development
# 8080: code-server (inherited from base)
# 3000: React, Next.js, Create React App
# 4000: GraphQL, Apollo
# 5000: Flask (if using Python alongside)
# 5173: Vite
# 8000: Common API port
# -----------------------------------------------------------------------------
EXPOSE 8080
EXPOSE 3000 4000 5000 5173 8000

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
# Inherit from base image, but we can override if needed
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD curl -f http://localhost:8080/healthz || exit 1

# -----------------------------------------------------------------------------
# ENTRYPOINT AND CMD
# -----------------------------------------------------------------------------
# Inherit from base image
# The entrypoint script will start code-server
# -----------------------------------------------------------------------------
# ENTRYPOINT is inherited from base
# CMD is inherited from base

