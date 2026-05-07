// =============================================================================
// TypeScript Types for DevOpsee Frontend
// =============================================================================

// -----------------------------------------------------------------------------
// User Types
// -----------------------------------------------------------------------------

export interface User {
  id: string;
  email: string;
  name: string;
  role: "user" | "admin";
  plan: "free" | "pro" | "team" | "enterprise";
  avatar_url?: string;
  created_at: string;
  updated_at: string;
}

// -----------------------------------------------------------------------------
// Workspace Types
// -----------------------------------------------------------------------------

export type WorkspaceStatus =
  | "creating"
  | "running"
  | "stopped"
  | "stopping"
  | "error"
  | "deleted";

export type WorkspaceTemplate =
  | "nodejs"
  | "python"
  | "go"
  | "rust"
  | "java"
  | "react";

export interface Workspace {
  id: string;
  user_id: string;
  name: string;
  description?: string;
  template: WorkspaceTemplate;
  source_type: "template" | "github";
  source_url?: string;
  source_branch?: string;
  status: WorkspaceStatus;
  pod_name?: string;
  pod_ip?: string;
  ingress_url?: string;
  cpu_limit: string;
  memory_limit: string;
  storage_limit: string;
  created_at: string;
  updated_at: string;
  last_accessed?: string;
}

// -----------------------------------------------------------------------------
// API Response Types
// -----------------------------------------------------------------------------

export interface ApiResponse<T = unknown> {
  success: boolean;
  message: string;
  data?: T;
  errors?: Record<string, string>;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

// -----------------------------------------------------------------------------
// Auth Types
// -----------------------------------------------------------------------------

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  name: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
  expires_at: string;
}

export interface RefreshTokenResponse {
  access_token: string;
  refresh_token: string;
  expires_at: string;
}

// -----------------------------------------------------------------------------
// Workspace Request Types
// -----------------------------------------------------------------------------

export interface CreateWorkspaceRequest {
  name: string;
  description?: string;
  template: WorkspaceTemplate;
  source_type: "template" | "github";
  source_url?: string;
  source_branch?: string;
}

export interface UpdateWorkspaceRequest {
  name?: string;
  description?: string;
}

export interface WorkspaceListResponse {
  workspaces: Workspace[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}
