# =============================================================================
# DevOpsee - Workspace Base Image (Lightweight - No code-server)
# =============================================================================
#
# PURPOSE:
# Lightweight base image for DevOpsee workspaces.
# Contains common development tools but NO code-server.
# The custom IDE frontend handles editing via API calls.
#
# WHY LIGHTWEIGHT?
# - Faster startup time (~5s vs ~15s)
# - Smaller image size (~200MB vs ~800MB)
# - Less memory usage per workspace
# - Full control via custom IDE frontend
#
# =============================================================================

FROM ubuntu:22.04

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
ARG USER_NAME=coder
ARG USER_UID=1000
ARG USER_GID=1000

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL maintainer="DevOpsee Team <team@devopsee.io>"
LABEL org.opencontainers.image.title="DevOpsee Workspace Base (Lite)"
LABEL org.opencontainers.image.description="Lightweight base image for DevOpsee cloud workspaces"
LABEL org.opencontainers.image.version="2.0.0"
LABEL org.opencontainers.image.source="https://github.com/devopsee/workspace-images"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV DEBIAN_FRONTEND=noninteractive \
    LANG=en_US.UTF-8 \
    LANGUAGE=en_US:en \
    LC_ALL=en_US.UTF-8 \
    WORKSPACE_DIR=/home/${USER_NAME}/workspace \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    TERM=xterm-256color

# -----------------------------------------------------------------------------
# INSTALL SYSTEM PACKAGES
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
    # Text editors (for terminal use)
    vim \
    nano \
    # Process management
    htop \
    procps \
    # Networking tools
    net-tools \
    iputils-ping \
    dnsutils \
    iproute2 \
    # SSH client (for git operations)
    openssh-client \
    # Compression tools
    zip \
    unzip \
    # Locales for proper encoding
    locales \
    # sudo for user to install packages
    sudo \
    # jq for JSON processing
    jq \
    # Shell
    bash \
    zsh \
    # Cleanup
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* /tmp/* /var/tmp/*

# -----------------------------------------------------------------------------
# CONFIGURE LOCALES
# -----------------------------------------------------------------------------
RUN sed -i '/en_US.UTF-8/s/^# //g' /etc/locale.gen && \
    locale-gen en_US.UTF-8

# -----------------------------------------------------------------------------
# CREATE NON-ROOT USER
# -----------------------------------------------------------------------------
RUN groupadd --gid ${USER_GID} ${USER_NAME} \
    && useradd --uid ${USER_UID} --gid ${USER_GID} -m ${USER_NAME} \
    && usermod -aG sudo ${USER_NAME} \
    && echo "${USER_NAME} ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers.d/${USER_NAME} \
    && chmod 0440 /etc/sudoers.d/${USER_NAME}

# -----------------------------------------------------------------------------
# CREATE WORKSPACE DIRECTORY
# -----------------------------------------------------------------------------
RUN mkdir -p ${WORKSPACE_DIR} \
    && chown -R ${USER_NAME}:${USER_NAME} ${WORKSPACE_DIR}

# -----------------------------------------------------------------------------
# COPY SCRIPTS
# -----------------------------------------------------------------------------
COPY --chown=${USER_NAME}:${USER_NAME} scripts/ /opt/devopsee/scripts/
RUN chmod +x /opt/devopsee/scripts/*.sh

# -----------------------------------------------------------------------------
# SWITCH TO NON-ROOT USER
# -----------------------------------------------------------------------------
USER ${USER_NAME}

# -----------------------------------------------------------------------------
# CONFIGURE USER ENVIRONMENT
# -----------------------------------------------------------------------------
RUN mkdir -p /home/${USER_NAME}/.config \
    && mkdir -p /home/${USER_NAME}/.local/bin

# Shell configuration with nice prompt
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
WORKDIR ${WORKSPACE_DIR}

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
# Ports for user's development servers (no code-server port needed)
EXPOSE 3000 3001 3002 3003 3004 3005
EXPOSE 4000 5000 5173 8000 8080 8888

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
# Simple healthcheck - just verify the main process is running
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD pgrep -x "sleep" > /dev/null || exit 1

# -----------------------------------------------------------------------------
# ENTRYPOINT AND CMD
# -----------------------------------------------------------------------------
# Keep container running indefinitely
# The custom IDE frontend will interact via kubectl exec
ENTRYPOINT ["/opt/devopsee/scripts/entrypoint.sh"]
CMD ["sleep", "infinity"]
