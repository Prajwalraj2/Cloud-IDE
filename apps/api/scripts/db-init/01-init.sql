-- =============================================================================
-- DevOpsee API - Database Initialization Script
-- =============================================================================
--
-- This script runs automatically when the PostgreSQL container starts
-- for the first time. It sets up the initial database structure.
--
-- =============================================================================

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =============================================================================
-- USERS TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    avatar_url VARCHAR(500),
    github_id VARCHAR(100) UNIQUE,
    google_id VARCHAR(100) UNIQUE,
    role VARCHAR(20) DEFAULT 'user',
    status VARCHAR(20) DEFAULT 'active',
    plan VARCHAR(20) DEFAULT 'free',
    plan_expires_at TIMESTAMP,
    email_verified BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP
);

-- Index for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_github_id ON users(github_id);
CREATE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- =============================================================================
-- WORKSPACES TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS workspaces (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    slug VARCHAR(100),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    template VARCHAR(50) DEFAULT 'nodejs',
    status VARCHAR(20) DEFAULT 'stopped',
    -- Source configuration
    source_type VARCHAR(20) DEFAULT 'template',
    source_url VARCHAR(500),
    source_branch VARCHAR(100) DEFAULT 'main',
    -- Legacy columns (kept for backward compatibility)
    git_url VARCHAR(500),
    git_branch VARCHAR(100) DEFAULT 'main',
    -- Docker/Environment
    docker_image VARCHAR(255),
    env_vars TEXT,
    -- Resource limits
    cpu_limit VARCHAR(20) DEFAULT '1000m',
    memory_limit VARCHAR(20) DEFAULT '1Gi',
    storage_limit VARCHAR(20) DEFAULT '5Gi',
    -- Visibility
    is_public BOOLEAN DEFAULT FALSE,
    -- Kubernetes state
    pod_name VARCHAR(255),
    pod_ip VARCHAR(50),
    ingress_url VARCHAR(500),
    service_url VARCHAR(500),
    -- Timestamps
    last_accessed_at TIMESTAMP,
    hibernated_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Index for faster lookups
CREATE INDEX IF NOT EXISTS idx_workspaces_user_id ON workspaces(user_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_status ON workspaces(status);
CREATE INDEX IF NOT EXISTS idx_workspaces_slug ON workspaces(slug);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspaces_user_slug ON workspaces(user_id, slug);

-- =============================================================================
-- SESSIONS TABLE (for refresh tokens)
-- =============================================================================

CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    user_agent VARCHAR(500),
    ip_address VARCHAR(50),
    is_valid BOOLEAN DEFAULT TRUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions(token_hash);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

-- =============================================================================
-- WORKSPACE TEMPLATES TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS workspace_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    image VARCHAR(255) NOT NULL,
    language VARCHAR(50),
    default_cpu VARCHAR(10) DEFAULT '1',
    default_memory VARCHAR(10) DEFAULT '2Gi',
    default_storage VARCHAR(10) DEFAULT '10Gi',
    icon_url VARCHAR(500),
    is_active BOOLEAN DEFAULT TRUE,
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default templates
INSERT INTO workspace_templates (name, slug, description, image, language, icon_url, sort_order) VALUES
    ('Blank', 'blank', 'Start from scratch', 'devopsee/workspace-base:latest', NULL, NULL, 0),
    ('Node.js', 'nodejs', 'Node.js 20 LTS with npm', 'devopsee/workspace-node:latest', 'javascript', NULL, 1),
    ('Python', 'python', 'Python 3.12 with pip', 'devopsee/workspace-python:latest', 'python', NULL, 2),
    ('Go', 'go', 'Go 1.22 with standard tooling', 'devopsee/workspace-go:latest', 'go', NULL, 3),
    ('Rust', 'rust', 'Rust with Cargo', 'devopsee/workspace-rust:latest', 'rust', NULL, 4)
ON CONFLICT (slug) DO NOTHING;

-- =============================================================================
-- AUDIT LOG TABLE (for compliance and debugging)
-- =============================================================================

CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50),
    resource_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address VARCHAR(50),
    user_agent VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

-- =============================================================================
-- FUNCTIONS
-- =============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspaces_updated_at BEFORE UPDATE ON workspaces
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =============================================================================
-- GRANTS
-- =============================================================================

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO devopsee;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO devopsee;


