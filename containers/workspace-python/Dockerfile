# =============================================================================
# DevOpsee - Python Workspace Image
# =============================================================================
#
# PURPOSE:
# Python development environment for DevOpsee workspaces.
# Extends workspace-base with Python 3.12, pip, and common tools.
#
# INCLUDES:
# - Python 3.12 (via pyenv for flexibility)
# - pip (latest)
# - Poetry (modern dependency management)
# - pipenv
# - Common Python development tools
#
# =============================================================================

# -----------------------------------------------------------------------------
# EXTEND BASE IMAGE
# -----------------------------------------------------------------------------
ARG BASE_IMAGE=devopsee/workspace-base:latest
FROM ${BASE_IMAGE}

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
ARG PYTHON_VERSION=3.12.4
ARG PYENV_VERSION=v2.4.22

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL org.opencontainers.image.title="DevOpsee Workspace - Python"
LABEL org.opencontainers.image.description="Python development environment for DevOpsee"
LABEL devopsee.workspace.template="python"
LABEL devopsee.workspace.language="python"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV PYTHON_VERSION=${PYTHON_VERSION} \
    PYENV_ROOT=/home/coder/.pyenv \
    PATH=/home/coder/.pyenv/bin:/home/coder/.pyenv/shims:/home/coder/.local/bin:$PATH \
    # Poetry configuration
    POETRY_HOME=/home/coder/.poetry \
    POETRY_VIRTUALENVS_IN_PROJECT=true \
    # pip configuration
    PIP_DEFAULT_TIMEOUT=100 \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR SYSTEM PACKAGES
# -----------------------------------------------------------------------------
USER root

# -----------------------------------------------------------------------------
# INSTALL PYTHON BUILD DEPENDENCIES
# -----------------------------------------------------------------------------
# pyenv builds Python from source, so we need these dependencies
# -----------------------------------------------------------------------------
RUN apt-get update && apt-get install -y --no-install-recommends \
    # Python build dependencies
    libssl-dev \
    zlib1g-dev \
    libbz2-dev \
    libreadline-dev \
    libsqlite3-dev \
    libncursesw5-dev \
    xz-utils \
    tk-dev \
    libxml2-dev \
    libxmlsec1-dev \
    libffi-dev \
    liblzma-dev \
    # For scientific computing packages
    libopenblas-dev \
    # Cleanup
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# -----------------------------------------------------------------------------
# SWITCH BACK TO CODER USER
# -----------------------------------------------------------------------------
USER coder

# -----------------------------------------------------------------------------
# INSTALL PYENV
# -----------------------------------------------------------------------------
# pyenv allows users to switch Python versions easily
# Similar to nvm for Node.js
# -----------------------------------------------------------------------------
RUN curl -L https://github.com/pyenv/pyenv-installer/raw/master/bin/pyenv-installer | bash

# -----------------------------------------------------------------------------
# INSTALL PYTHON
# -----------------------------------------------------------------------------
RUN pyenv install ${PYTHON_VERSION} && \
    pyenv global ${PYTHON_VERSION} && \
    pyenv rehash

# -----------------------------------------------------------------------------
# UPGRADE PIP AND INSTALL TOOLS
# -----------------------------------------------------------------------------
RUN pip install --upgrade pip setuptools wheel && \
    # Package managers
    pip install poetry pipenv && \
    # Linting & Formatting
    pip install black flake8 pylint mypy isort && \
    # Testing
    pip install pytest pytest-cov pytest-asyncio && \
    # Development tools
    pip install ipython jupyter && \
    # HTTP clients
    pip install requests httpx && \
    # Web frameworks (commonly used)
    pip install fastapi uvicorn flask django && \
    # Data science basics
    pip install numpy pandas

# -----------------------------------------------------------------------------
# CONFIGURE SHELL FOR PYENV
# -----------------------------------------------------------------------------
RUN echo '' >> /home/coder/.bashrc && \
    echo '# Pyenv Configuration' >> /home/coder/.bashrc && \
    echo 'export PYENV_ROOT="$HOME/.pyenv"' >> /home/coder/.bashrc && \
    echo 'command -v pyenv >/dev/null || export PATH="$PYENV_ROOT/bin:$PATH"' >> /home/coder/.bashrc && \
    echo 'eval "$(pyenv init -)"' >> /home/coder/.bashrc && \
    echo '' >> /home/coder/.bashrc && \
    echo '# Python aliases' >> /home/coder/.bashrc && \
    echo 'alias py="python"' >> /home/coder/.bashrc && \
    echo 'alias pip="python -m pip"' >> /home/coder/.bashrc && \
    echo 'alias serve="python -m http.server"' >> /home/coder/.bashrc && \
    echo 'alias venv="python -m venv .venv && source .venv/bin/activate"' >> /home/coder/.bashrc && \
    echo 'alias activate="source .venv/bin/activate"' >> /home/coder/.bashrc

# -----------------------------------------------------------------------------
# CREATE SAMPLE PROJECT STRUCTURE
# -----------------------------------------------------------------------------
RUN mkdir -p /home/coder/workspace && \
    echo '# DevOpsee Workspace\n\nWelcome to your Python development environment!\n\n## Quick Start\n\n```bash\n# Create a virtual environment\npython -m venv .venv\nsource .venv/bin/activate\n\n# Install dependencies (if requirements.txt exists)\npip install -r requirements.txt\n\n# Run your application\npython main.py\n```\n\n## Available Tools\n\n- Python 3.12\n- pip, poetry, pipenv\n- black, flake8, pylint, mypy\n- pytest\n- FastAPI, Flask, Django\n- numpy, pandas\n- Jupyter\n\nHappy coding! 🐍' > /home/coder/workspace/README.md && \
    echo '# Welcome to DevOpsee! 🐍\n# Start coding below:\n\ndef main():\n    print("Hello from DevOpsee!")\n\nif __name__ == "__main__":\n    main()' > /home/coder/workspace/main.py && \
    echo '# Add your dependencies here\nfastapi>=0.100.0\nuvicorn>=0.23.0\nrequests>=2.31.0' > /home/coder/workspace/requirements.txt

# -----------------------------------------------------------------------------
# VERIFY INSTALLATION
# -----------------------------------------------------------------------------
RUN echo '=== Python Installation Verification ===' && \
    echo 'Python version:' && python --version && \
    echo 'pip version:' && pip --version && \
    echo 'Poetry version:' && poetry --version && \
    echo '=== Verification Complete ==='

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
EXPOSE 8080
EXPOSE 8000 8888 5000 5001

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD curl -f http://localhost:8080/healthz || exit 1

