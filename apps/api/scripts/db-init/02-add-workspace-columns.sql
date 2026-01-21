-- =============================================================================
-- Migration: Add missing columns to workspaces table
-- =============================================================================
-- Run this migration to add columns needed for the workspace API
-- =============================================================================

-- Add source_type column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS source_type VARCHAR(20) DEFAULT 'template';

-- Add source_url column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS source_url VARCHAR(500);

-- Add source_branch column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS source_branch VARCHAR(100) DEFAULT 'main';

-- Add docker_image column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS docker_image VARCHAR(255);

-- Add env_vars column (for encrypted environment variables)
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS env_vars TEXT;

-- Add pod_ip column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS pod_ip VARCHAR(50);

-- Add ingress_url column
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS ingress_url VARCHAR(500);

-- Add deleted_at column for soft deletes
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- Create index on deleted_at for performance
CREATE INDEX IF NOT EXISTS idx_workspaces_deleted_at ON workspaces(deleted_at);

-- Update existing rows to have default values
UPDATE workspaces SET source_type = 'template' WHERE source_type IS NULL;
UPDATE workspaces SET source_branch = 'main' WHERE source_branch IS NULL;

-- Make slug nullable (we're using source_type instead)
ALTER TABLE workspaces ALTER COLUMN slug DROP NOT NULL;

