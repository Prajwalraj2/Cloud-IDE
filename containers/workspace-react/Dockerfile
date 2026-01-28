# =============================================================================
# DevOpsee Workspace - React.js (Pre-baked)
# =============================================================================
#
# Ready-to-use React project - just open and code!
#
# BUILD: docker build -t devopsee/workspace-react:latest .
#
# =============================================================================

FROM devopsee/workspace-node:latest

LABEL maintainer="DevOpsee Team"
LABEL description="React.js workspace with pre-configured project"

USER coder

# =============================================================================
# CLEAR EXISTING WORKSPACE & CREATE REACT PROJECT
# =============================================================================

# Remove the default Node.js starter files and create React project
RUN bash -c 'source $HOME/.nvm/nvm.sh && \
    rm -rf /home/coder/workspace/* && \
    rm -rf /home/coder/workspace/.* 2>/dev/null || true && \
    cd /home/coder && \
    rm -rf workspace && \
    npm create vite@latest workspace -- --template react && \
    cd workspace && \
    npm install'

# =============================================================================
# CONFIGURE VITE FOR CONTAINER
# =============================================================================

# Create vite.config.js with proper formatting using printf
RUN printf '%s\n' \
    'import { defineConfig } from "vite"' \
    'import react from "@vitejs/plugin-react"' \
    '' \
    'export default defineConfig({' \
    '  plugins: [react()],' \
    '  server: {' \
    '    host: "0.0.0.0",' \
    '    port: 5173' \
    '  }' \
    '})' > /home/coder/workspace/vite.config.js

# =============================================================================
# CUSTOM ENTRYPOINT
# =============================================================================

USER root
COPY entrypoint.sh /usr/local/bin/react-entrypoint.sh
RUN chmod +x /usr/local/bin/react-entrypoint.sh
USER coder

# =============================================================================
# ENVIRONMENT & STARTUP
# =============================================================================

ENV WORKSPACE_TYPE="react"
WORKDIR /home/coder/workspace
EXPOSE 8080 5173

ENTRYPOINT ["/usr/local/bin/react-entrypoint.sh"]
