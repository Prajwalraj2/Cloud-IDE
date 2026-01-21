# =============================================================================
# DevOpsee API - Production Dockerfile
# =============================================================================
#
# This is a MULTI-STAGE build for producing a minimal, secure production image.
#
# WHY MULTI-STAGE?
# 1. Smaller image size (~15MB vs ~800MB with full Go)
# 2. No build tools in production (security)
# 3. Faster container startup
# 4. Reduced attack surface
#
# =============================================================================

# -----------------------------------------------------------------------------
# STAGE 1: BUILD
# -----------------------------------------------------------------------------
# We use the official Go image to compile our application.
# The compiled binary will be extracted for the final stage.

FROM golang:1.25-alpine AS builder

# Install build dependencies
# - git: for fetching Go modules
# - ca-certificates: for HTTPS requests
# - tzdata: for timezone support
RUN apk add --no-cache git ca-certificates tzdata

# Create non-root user for security
# This user will own the files and run the app
RUN adduser -D -g '' appuser

# Set working directory
WORKDIR /build

# Copy go.mod and go.sum first (for better caching)
# Docker caches layers - if these don't change, dependencies won't be re-downloaded
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download
RUN go mod verify

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0: Pure Go build (no C dependencies)
# GOOS=linux: Target Linux
# -ldflags: Linker flags for smaller binary
#   -w: Omit debug info
#   -s: Omit symbol table
#   -extldflags "-static": Static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a \
    -o /build/api \
    ./cmd/server

# -----------------------------------------------------------------------------
# STAGE 2: PRODUCTION
# -----------------------------------------------------------------------------
# We use a minimal scratch image for production.
# This contains ONLY our binary and essential files.

FROM scratch

# Import from builder
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Copy the binary
COPY --from=builder /build/api /api

# Use non-root user
USER appuser:appuser

# Expose the API port
EXPOSE 8080

# Health check
# Kubernetes will use this to determine if the container is healthy
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/api", "healthcheck"] || exit 1

# Set environment variables
ENV APP_ENV=production
ENV APP_PORT=8080

# Run the binary
ENTRYPOINT ["/api"]


