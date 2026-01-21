# =============================================================================
# DevOpsee - Workspace Base Image
# =============================================================================
#
# PURPOSE:
# This is the BASE IMAGE for all DevOpsee workspaces. It contains:
# - code-server (VS Code in the browser)
# - Common development tools (git, curl, etc.)
# - User setup (non-root user for security)
#
# WHY IS THIS IMPORTANT?
# - All language-specific images (Node.js, Python, Go) extend this
# - Ensures consistency across all workspace types
# - Follows Docker best practices (non-root, minimal layers)
#
# DEVOPS CONCEPTS:
# - Multi-stage builds (not used here, but in production you might)
# - Layer caching optimization (order matters!)
# - Non-root containers (security best practice)
# - HEALTHCHECK for container orchestration
#
# =============================================================================

# -----------------------------------------------------------------------------
# BASE IMAGE SELECTION
# -----------------------------------------------------------------------------
# Using Ubuntu 22.04 LTS (Jammy Jellyfish)
# Why Ubuntu over Alpine?
# - Better compatibility with development tools
# - glibc instead of musl (some npm packages need glibc)
# - More familiar for developers
# - code-server officially supports Ubuntu
#
# Alpine would be smaller (~5MB vs ~70MB) but causes issues with:
# - Native npm modules (node-gyp)
# - Some Python packages
# - VS Code extensions
# -----------------------------------------------------------------------------
FROM ubuntu:22.04

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
# ARG allows passing values at build time: docker build --build-arg VERSION=4.96.4
# These can be overridden when building the image
# -----------------------------------------------------------------------------
ARG CODE_SERVER_VERSION=4.96.4
ARG USER_NAME=coder
ARG USER_UID=1000
ARG USER_GID=1000

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
# Labels provide metadata about the image
# Used by registries, Kubernetes, and monitoring tools
# Follow OCI (Open Container Initiative) label conventions
# -----------------------------------------------------------------------------
LABEL maintainer="DevOpsee Team <team@devopsee.io>"
LABEL org.opencontainers.image.title="DevOpsee Workspace Base"
LABEL org.opencontainers.image.description="Base image for DevOpsee cloud workspaces with code-server"
LABEL org.opencontainers.image.version="${CODE_SERVER_VERSION}"
LABEL org.opencontainers.image.source="https://github.com/devopsee/workspace-images"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
# ENV sets environment variables that persist in the running container
# These are available to all processes in the container
# -----------------------------------------------------------------------------
ENV DEBIAN_FRONTEND=noninteractive \
    LANG=en_US.UTF-8 \
    LANGUAGE=en_US:en \
    LC_ALL=en_US.UTF-8 \
    # code-server configuration
    CODE_SERVER_VERSION=${CODE_SERVER_VERSION} \
    # Workspace directory
    WORKSPACE_DIR=/home/${USER_NAME}/workspace \
    # Don't generate .pyc files (keeps things clean)
    PYTHONDONTWRITEBYTECODE=1 \
    # Ensures Python output is sent straight to terminal
    PYTHONUNBUFFERED=1

# -----------------------------------------------------------------------------
# INSTALL SYSTEM PACKAGES
# -----------------------------------------------------------------------------
# DEVOPS TIP: Combine RUN commands to reduce image layers
# Each RUN creates a new layer. Fewer layers = smaller image
#
# The && \ pattern chains commands and continues on next line
# apt-get clean && rm -rf /var/lib/apt/lists/* removes package cache
# This is CRITICAL for keeping image size down
# -----------------------------------------------------------------------------
RUN apt-get update && apt-get install -y --no-install-recommends \
    # Essential tools
    curl \
    wget \
    ca-certificates \
    gnupg \
    # Version control
    git \
    git-lfs \
    # Build essentials (needed for many dev tools)
    build-essential \
    # Text editors
    vim \
    nano \
    # Process management
    htop \
    # Networking tools
    net-tools \
    iputils-ping \
    dnsutils \
    # SSH client (for git operations)
    openssh-client \
    # Compression tools
    zip \
    unzip \
    # Locales for proper encoding
    locales \
    # sudo for user to install packages
    sudo \
    # jq for JSON processing (useful in scripts)
    jq \
    # Shell
    zsh \
    # For code-server
    libatomic1 \
    # Cleanup - IMPORTANT: Remove apt cache to reduce image size
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/*

# -----------------------------------------------------------------------------
# CONFIGURE LOCALES
# -----------------------------------------------------------------------------
# Proper locale settings prevent encoding issues with special characters
# -----------------------------------------------------------------------------
RUN sed -i '/en_US.UTF-8/s/^# //g' /etc/locale.gen && \
    locale-gen en_US.UTF-8

# -----------------------------------------------------------------------------
# CREATE NON-ROOT USER
# -----------------------------------------------------------------------------
# SECURITY BEST PRACTICE: Never run containers as root!
#
# Why non-root?
# - Limits damage if container is compromised
# - Follows principle of least privilege
# - Required by many Kubernetes security policies (PodSecurityPolicy)
# - Matches how real development environments work
#
# We give the user passwordless sudo so they can install packages if needed
# -----------------------------------------------------------------------------
RUN groupadd --gid ${USER_GID} ${USER_NAME} \
    && useradd --uid ${USER_UID} --gid ${USER_GID} -m ${USER_NAME} \
    # Add user to sudo group
    && usermod -aG sudo ${USER_NAME} \
    # Allow passwordless sudo (convenient for development)
    && echo "${USER_NAME} ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers.d/${USER_NAME} \
    && chmod 0440 /etc/sudoers.d/${USER_NAME}

# -----------------------------------------------------------------------------
# INSTALL CODE-SERVER
# -----------------------------------------------------------------------------
# code-server is VS Code running on a remote server, accessible via browser
# https://github.com/coder/code-server
#
# Installation method: Official install script
# This handles architecture detection (amd64, arm64)
# -----------------------------------------------------------------------------
RUN curl -fsSL https://code-server.dev/install.sh | sh -s -- --version=${CODE_SERVER_VERSION}

# -----------------------------------------------------------------------------
# CREATE WORKSPACE DIRECTORY
# -----------------------------------------------------------------------------
# This is where user's code will live
# Mounted as a PersistentVolume in Kubernetes for persistence
# -----------------------------------------------------------------------------
RUN mkdir -p ${WORKSPACE_DIR} \
    && chown -R ${USER_NAME}:${USER_NAME} ${WORKSPACE_DIR}

# -----------------------------------------------------------------------------
# COPY SCRIPTS
# -----------------------------------------------------------------------------
# Copy our custom scripts into the image
# COPY --chown sets ownership as files are copied (more efficient)
# -----------------------------------------------------------------------------
COPY --chown=${USER_NAME}:${USER_NAME} scripts/ /opt/devopsee/scripts/

# Make scripts executable
RUN chmod +x /opt/devopsee/scripts/*.sh

# -----------------------------------------------------------------------------
# SWITCH TO NON-ROOT USER
# -----------------------------------------------------------------------------
# From this point on, everything runs as the 'coder' user
# This is the user that will run code-server and user's applications
# -----------------------------------------------------------------------------
USER ${USER_NAME}

# -----------------------------------------------------------------------------
# CONFIGURE USER ENVIRONMENT
# -----------------------------------------------------------------------------
# Set up zsh with a nice prompt
# Create .bashrc and .zshrc with useful aliases
# -----------------------------------------------------------------------------
RUN mkdir -p /home/${USER_NAME}/.config/code-server \
    && mkdir -p /home/${USER_NAME}/.local/share/code-server

# Create a simple but nice shell config
RUN echo 'export PS1="\[\033[01;32m\]\u@devopsee\[\033[00m\]:\[\033[01;34m\]\w\[\033[00m\]\$ "' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias ll="ls -la"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias la="ls -A"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias l="ls -CF"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias gs="git status"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias gc="git commit"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias gp="git push"' >> /home/${USER_NAME}/.bashrc \
    && echo 'alias gl="git pull"' >> /home/${USER_NAME}/.bashrc \
    && echo 'export PATH=$PATH:/home/coder/.local/bin' >> /home/${USER_NAME}/.bashrc

# -----------------------------------------------------------------------------
# SET WORKING DIRECTORY
# -----------------------------------------------------------------------------
# This is the default directory when container starts
# Also the default directory when opening terminal in code-server
# -----------------------------------------------------------------------------
WORKDIR ${WORKSPACE_DIR}

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
# EXPOSE documents which ports the container listens on
# It doesn't actually publish the port - that's done at runtime
#
# Port 8080: code-server web UI
# Ports 3000-3010: Reserved for user's development servers
# -----------------------------------------------------------------------------
EXPOSE 8080
EXPOSE 3000 3001 3002 3003 3004 3005 3006 3007 3008 3009 3010

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
# HEALTHCHECK tells Docker/Kubernetes how to check if container is healthy
#
# --interval=30s: Check every 30 seconds
# --timeout=10s: Wait up to 10 seconds for response
# --start-period=10s: Wait 10 seconds before first check (startup time)
# --retries=3: Mark unhealthy after 3 consecutive failures
#
# curl -f: Fail silently on HTTP errors (returns non-zero exit code)
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/healthz || exit 1

# -----------------------------------------------------------------------------
# ENTRYPOINT AND CMD
# -----------------------------------------------------------------------------
# ENTRYPOINT: The main command that always runs
# CMD: Default arguments to ENTRYPOINT (can be overridden)
#
# We use our entrypoint script which:
# 1. Sets up any necessary environment
# 2. Starts code-server with appropriate configuration
#
# The --bind-addr 0.0.0.0:8080 makes code-server accessible from outside
# The --auth none disables password (we handle auth at ingress level)
# -----------------------------------------------------------------------------
ENTRYPOINT ["/opt/devopsee/scripts/entrypoint.sh"]
CMD ["--bind-addr", "0.0.0.0:8080", "--auth", "none", "--disable-telemetry"]

