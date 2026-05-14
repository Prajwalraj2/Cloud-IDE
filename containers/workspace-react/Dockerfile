# =============================================================================
# DevOpsee - React Workspace Image
# =============================================================================
#
# PURPOSE:
# React + TypeScript development environment using Vite.
# Extends workspace-base, installs Node.js, scaffolds a Vite+React+TS project,
# and auto-starts the dev server on container boot.
#
# SIZE: ~450MB
#
# INCLUDES:
# - Node.js 20 LTS (via nvm)
# - npm, yarn, pnpm
# - TypeScript
# - Vite + React + TypeScript (pre-scaffolded project)
# - Dev server auto-starts on port 5173
#
# PREVIEW:
# The dev server starts automatically. The preview pane will detect
# port 5173 and show the running React app without any user action.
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
LABEL org.opencontainers.image.title="DevOpsee Workspace - React (Vite)"
LABEL org.opencontainers.image.description="React + TypeScript workspace with Vite, auto-starts dev server"
LABEL devopsee.workspace.template="react"
LABEL devopsee.workspace.language="javascript,typescript,react"
LABEL devopsee.workspace.version="1.0.0"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV NODE_VERSION=${NODE_VERSION} \
    NVM_DIR=/home/coder/.nvm \
    PATH=/home/coder/.local/bin:$PATH \
    # Vite needs this to accept connections from outside the container
    VITE_HOST=0.0.0.0 \
    VITE_PORT=5173

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR SYSTEM PACKAGES
# -----------------------------------------------------------------------------
USER root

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
# INSTALL NVM
# -----------------------------------------------------------------------------
RUN curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v${NVM_VERSION}/install.sh | bash

# -----------------------------------------------------------------------------
# INSTALL NODE.JS AND CREATE SYMLINKS
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    nvm install ${NODE_VERSION} && \
    nvm alias default ${NODE_VERSION}" && \
    mkdir -p /home/coder/.local/bin && \
    NODE_PATH=$(find /home/coder/.nvm/versions/node -maxdepth 1 -type d -name "v${NODE_VERSION}*" | head -1) && \
    ln -sf $NODE_PATH/bin/node /home/coder/.local/bin/node && \
    ln -sf $NODE_PATH/bin/npm  /home/coder/.local/bin/npm  && \
    ln -sf $NODE_PATH/bin/npx  /home/coder/.local/bin/npx

# -----------------------------------------------------------------------------
# INSTALL GLOBAL PACKAGES AND SYMLINKS
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    npm install -g npm@latest && \
    npm install -g yarn pnpm && \
    npm install -g typescript && \
    npm install -g eslint prettier" && \
    NODE_PATH=$(find /home/coder/.nvm/versions/node -maxdepth 1 -type d -name "v${NODE_VERSION}*" | head -1) && \
    for cmd in yarn pnpm tsc eslint prettier; do \
        [ -f "$NODE_PATH/bin/$cmd" ] && ln -sf "$NODE_PATH/bin/$cmd" /home/coder/.local/bin/$cmd; \
    done

# -----------------------------------------------------------------------------
# SCAFFOLD VITE + REACT + TYPESCRIPT PROJECT
#
# We scaffold into a temp dir, then move to /home/coder/workspace.
# This is done at IMAGE BUILD TIME so the user gets a ready project
# immediately on pod start — no scaffolding delay at runtime.
# -----------------------------------------------------------------------------
RUN bash -c "unset NPM_CONFIG_PREFIX && source $NVM_DIR/nvm.sh && \
    cd /home/coder && \
    # Scaffold into a temp directory
    npm create vite@latest workspace-scaffold -- --template react-ts && \
    # Move scaffolded files into the workspace directory
    cp -r workspace-scaffold/. workspace/ && \
    rm -rf workspace-scaffold && \
    # Install all dependencies (this bakes node_modules into the image)
    # Much faster startup - no npm install needed at runtime
    cd workspace && \
    npm install"

# -----------------------------------------------------------------------------
# COPY vite.config.ts
#
# Overrides the scaffolded config with our version that:
#   - Binds to 0.0.0.0 (reachable from outside the container)
#   - Uses port 5173 with strictPort
#   - Sets allowedHosts: 'all' (accepts nip.io ingress domains)
#   - Disables HMR overlay for cleaner iframe preview
#
# NOTE: We COPY this file instead of using a heredoc (<<EOF) because
# heredoc inside RUN commands causes Docker parse errors on Windows.
# -----------------------------------------------------------------------------
COPY --chown=coder:coder vite.config.ts /home/coder/workspace/vite.config.ts

# -----------------------------------------------------------------------------
# CONFIGURE SHELL FOR NVM + REACT ALIASES
# -----------------------------------------------------------------------------
RUN echo '' >> /home/coder/.bashrc && \
    echo '# NVM Configuration' >> /home/coder/.bashrc && \
    echo 'export NVM_DIR="$HOME/.nvm"' >> /home/coder/.bashrc && \
    echo '[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"' >> /home/coder/.bashrc && \
    echo '[ -s "$NVM_DIR/bash_completion" ] && \. "$NVM_DIR/bash_completion"' >> /home/coder/.bashrc && \
    echo '' >> /home/coder/.bashrc && \
    echo '# React / Vite aliases' >> /home/coder/.bashrc && \
    echo 'alias dev="npm run dev"' >> /home/coder/.bashrc && \
    echo 'alias build="npm run build"' >> /home/coder/.bashrc && \
    echo 'alias preview="npm run preview"' >> /home/coder/.bashrc && \
    echo 'alias ni="npm install"' >> /home/coder/.bashrc

# -----------------------------------------------------------------------------
# COPY ENTRYPOINT SCRIPT
# -----------------------------------------------------------------------------
COPY --chown=coder:coder scripts/entrypoint.sh /opt/devopsee/scripts/entrypoint-react.sh
RUN chmod +x /opt/devopsee/scripts/entrypoint-react.sh

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
# 5173 = Vite dev server (primary)
# 4173 = Vite preview (npm run preview)
# 3000, 4000, 8000, 8080 = in case user runs other services
EXPOSE 5173 4173 3000 4000 8000 8080

# -----------------------------------------------------------------------------
# HEALTHCHECK
# Vite is running when port 5173 accepts connections.
# We use bash /dev/tcp which is always available.
# start-period is generous because npm install might run on first boot.
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=15s --timeout=5s --start-period=60s --retries=5 \
    CMD bash -c "echo > /dev/tcp/localhost/5173" 2>/dev/null || exit 1

# -----------------------------------------------------------------------------
# ENTRYPOINT
# Override the base image entrypoint with our React-specific one.
# This auto-starts the Vite dev server instead of sleeping forever.
# -----------------------------------------------------------------------------
ENTRYPOINT ["/opt/devopsee/scripts/entrypoint-react.sh"]