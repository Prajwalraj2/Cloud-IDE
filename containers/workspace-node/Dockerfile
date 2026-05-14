# =============================================================================
# DevOpsee - Node.js Workspace Image (Lightweight)
# =============================================================================
#
# PURPOSE:
# Node.js development environment for DevOpsee workspaces.
# Extends lightweight workspace-base with Node.js, npm, yarn, and tools.
#
# SIZE: ~350MB (vs ~900MB with code-server)
#
# INCLUDES:
# - Node.js 20 LTS (via nvm)
# - npm, yarn, pnpm
# - TypeScript
# - Common Node.js development tools
#
# =============================================================================

ARG BASE_IMAGE=prajwal270/workspace-base:latest
FROM ${BASE_IMAGE}

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
ARG NODE_VERSION=20
ARG NVM_VERSION=0.40.1

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL org.opencontainers.image.title="DevOpsee Workspace - Node.js (Lite)"
LABEL org.opencontainers.image.description="Lightweight Node.js development environment"
LABEL devopsee.workspace.template="nodejs"
LABEL devopsee.workspace.language="javascript,typescript"
LABEL devopsee.workspace.version="2.0.0"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV NODE_VERSION=${NODE_VERSION} \
    NVM_DIR=/home/coder/.nvm \
    PATH=/home/coder/.local/bin:$PATH

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR INSTALLATIONS
# -----------------------------------------------------------------------------
USER root

# -----------------------------------------------------------------------------
# INSTALL NODE.JS BUILD DEPENDENCIES
# -----------------------------------------------------------------------------
RUN apt-get update && apt-get install -y --no-install-recommends \
    python3 \
    python3-pip \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# -----------------------------------------------------------------------------
# SWITCH BACK TO CODER USER
# -----------------------------------------------------------------------------
USER coder

# -----------------------------------------------------------------------------
# INSTALL NVM (Node Version Manager)
# -----------------------------------------------------------------------------
RUN curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v${NVM_VERSION}/install.sh | bash

# -----------------------------------------------------------------------------
# INSTALL NODE.JS AND CREATE SYMLINKS FOR PATH ACCESS
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    nvm install ${NODE_VERSION} && \
    nvm alias default ${NODE_VERSION}" && \
    # Create symlinks in .local/bin for PATH access (works in any shell)
    mkdir -p /home/coder/.local/bin && \
    NODE_PATH=$(find /home/coder/.nvm/versions/node -maxdepth 1 -type d -name "v${NODE_VERSION}*" | head -1) && \
    ln -sf $NODE_PATH/bin/node /home/coder/.local/bin/node && \
    ln -sf $NODE_PATH/bin/npm /home/coder/.local/bin/npm && \
    ln -sf $NODE_PATH/bin/npx /home/coder/.local/bin/npx

# -----------------------------------------------------------------------------
# INSTALL GLOBAL NPM PACKAGES AND CREATE SYMLINKS
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    npm install -g npm@latest && \
    npm install -g yarn pnpm && \
    npm install -g typescript ts-node && \
    npm install -g nodemon && \
    npm install -g eslint prettier && \
    npm install -g http-server" && \
    # Create symlinks for global packages
    NODE_PATH=$(find /home/coder/.nvm/versions/node -maxdepth 1 -type d -name "v${NODE_VERSION}*" | head -1) && \
    for cmd in yarn pnpm tsc ts-node nodemon eslint prettier http-server; do \
        [ -f "$NODE_PATH/bin/$cmd" ] && ln -sf "$NODE_PATH/bin/$cmd" /home/coder/.local/bin/$cmd; \
    done

# -----------------------------------------------------------------------------
# CONFIGURE SHELL FOR NVM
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
    echo 'alias ni="npm install"' >> /home/coder/.bashrc

# -----------------------------------------------------------------------------
# CREATE SAMPLE PROJECT STRUCTURE
# -----------------------------------------------------------------------------
RUN mkdir -p /home/coder/workspace && \
    echo '{\n  "name": "devopsee-workspace",\n  "version": "1.0.0",\n  "description": "DevOpsee Node.js Workspace",\n  "main": "index.js",\n  "scripts": {\n    "start": "node index.js",\n    "dev": "nodemon index.js",\n    "test": "echo \\"No tests specified\\" && exit 0"\n  },\n  "keywords": [],\n  "author": "",\n  "license": "MIT"\n}' > /home/coder/workspace/package.json && \
    echo '// Welcome to DevOpsee! 🚀\n// Start coding below:\n\nconsole.log("Hello from DevOpsee!");\n' > /home/coder/workspace/index.js && \
    echo '# DevOpsee Workspace\n\nWelcome to your Node.js development environment!\n\n## Quick Start\n\n```bash\nnpm install\nnpm run dev\n```\n\n## Available Tools\n\n- Node.js 20 LTS\n- npm, yarn, pnpm\n- TypeScript\n- ESLint, Prettier\n- nodemon\n\nHappy coding! 🎉' > /home/coder/workspace/README.md

# -----------------------------------------------------------------------------
# VERIFY INSTALLATION
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    echo '=== Node.js Installation Verification ===' && \
    node --version && \
    npm --version && \
    yarn --version && \
    echo '=== Verification Complete ==='"

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
EXPOSE 3000 4000 5000 5173 8000 8080

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD pgrep -x "sleep" > /dev/null || exit 1
