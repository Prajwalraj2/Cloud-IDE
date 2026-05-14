# =============================================================================
# DevOpsee - Python Workspace Image (Lightweight)
# =============================================================================
#
# PURPOSE:
# Python development environment for DevOpsee workspaces.
# Extends lightweight workspace-base with Python and tools.
#
# SIZE: ~400MB (vs ~1GB with code-server + pyenv)
#
# INCLUDES:
# - Python 3.12 (system package - faster than pyenv)
# - pip, poetry, pipenv
# - Common Python development tools
# - FastAPI, Flask, Django pre-installed
#
# =============================================================================

ARG BASE_IMAGE=prajwal270/workspace-base:latest
FROM ${BASE_IMAGE}

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL org.opencontainers.image.title="DevOpsee Workspace - Python (Lite)"
LABEL org.opencontainers.image.description="Lightweight Python development environment"
LABEL devopsee.workspace.template="python"
LABEL devopsee.workspace.language="python"
LABEL devopsee.workspace.version="2.0.0"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_DEFAULT_TIMEOUT=100 \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1 \
    POETRY_HOME=/home/coder/.poetry \
    POETRY_VIRTUALENVS_IN_PROJECT=true \
    PATH=/home/coder/.local/bin:$PATH

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR SYSTEM PACKAGES
# -----------------------------------------------------------------------------
USER root

# -----------------------------------------------------------------------------
# ADD DEADSNAKES PPA AND INSTALL PYTHON 3.12
# -----------------------------------------------------------------------------
RUN apt-get update && apt-get install -y --no-install-recommends \
    software-properties-common \
    curl \
    && add-apt-repository -y ppa:deadsnakes/ppa \
    && apt-get update \
    && apt-get install -y --no-install-recommends \
    python3.12 \
    python3.12-venv \
    python3.12-dev \
    # For scientific computing packages
    libopenblas-dev \
    libssl-dev \
    libffi-dev \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* \
    # Make python3.12 the default python
    && update-alternatives --install /usr/bin/python python /usr/bin/python3.12 1 \
    && update-alternatives --install /usr/bin/python3 python3 /usr/bin/python3.12 1

# -----------------------------------------------------------------------------
# INSTALL PIP FOR PYTHON 3.12 (using get-pip.py - doesn't need distutils)
# -----------------------------------------------------------------------------
RUN curl -sS https://bootstrap.pypa.io/get-pip.py | python3.12

# -----------------------------------------------------------------------------
# SWITCH BACK TO CODER USER
# -----------------------------------------------------------------------------
USER coder

# -----------------------------------------------------------------------------
# UPGRADE PIP AND INSTALL TOOLS
# -----------------------------------------------------------------------------
RUN python3.12 -m pip install --user --upgrade pip setuptools wheel && \
    # Package managers
    python3.12 -m pip install --user poetry pipenv && \
    # Linting & Formatting
    python3.12 -m pip install --user black flake8 pylint mypy isort && \
    # Testing
    python3.12 -m pip install --user pytest pytest-cov && \
    # Development tools
    python3.12 -m pip install --user ipython && \
    # HTTP clients
    python3.12 -m pip install --user requests httpx && \
    # Web frameworks
    python3.12 -m pip install --user fastapi uvicorn flask

# -----------------------------------------------------------------------------
# CONFIGURE SHELL
# -----------------------------------------------------------------------------
RUN echo '' >> /home/coder/.bashrc && \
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
    echo '# DevOpsee Workspace\n\nWelcome to your Python development environment!\n\n## Quick Start\n\n```bash\npython -m venv .venv\nsource .venv/bin/activate\npip install -r requirements.txt\npython main.py\n```\n\n## For FastAPI\n\n```bash\nuvicorn main:app --reload --host 0.0.0.0 --port 8000\n```\n\n## Available Tools\n\n- Python 3.12\n- pip, poetry, pipenv\n- black, flake8, pylint, mypy\n- pytest\n- FastAPI, Flask\n\nHappy coding! 🐍' > /home/coder/workspace/README.md && \
    echo '# Welcome to DevOpsee! 🐍\n\ndef main():\n    print("Hello from DevOpsee!")\n\nif __name__ == "__main__":\n    main()' > /home/coder/workspace/main.py && \
    echo '# Dependencies\nfastapi>=0.100.0\nuvicorn>=0.23.0\nrequests>=2.31.0' > /home/coder/workspace/requirements.txt

# -----------------------------------------------------------------------------
# VERIFY INSTALLATION
# -----------------------------------------------------------------------------
RUN echo '=== Python Installation Verification ===' && \
    python --version && \
    python -m pip --version && \
    poetry --version && \
    echo '=== Verification Complete ==='

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
EXPOSE 8000 8080 8888 5000 5001

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD pgrep -x "sleep" > /dev/null || exit 1
