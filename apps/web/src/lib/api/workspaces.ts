// =============================================================================
// Workspaces API Functions
// =============================================================================

import apiClient from "./client";
import type {
  ApiResponse,
  Workspace,
  WorkspaceListResponse,
  CreateWorkspaceRequest,
  UpdateWorkspaceRequest,
} from "@/types";

// List workspaces
export async function listWorkspaces(
  page = 1,
  pageSize = 20
): Promise<WorkspaceListResponse> {
  const response = await apiClient.get<ApiResponse<WorkspaceListResponse>>(
    "/workspaces",
    {
      params: { page, page_size: pageSize },
    }
  );
  return response.data.data!;
}

// Get single workspace
export async function getWorkspace(id: string): Promise<Workspace> {
  const response = await apiClient.get<ApiResponse<Workspace>>(
    `/workspaces/${id}`
  );
  return response.data.data!;
}

// Create workspace
export async function createWorkspace(
  data: CreateWorkspaceRequest
): Promise<Workspace> {
  const response = await apiClient.post<ApiResponse<Workspace>>(
    "/workspaces",
    data
  );
  return response.data.data!;
}

// Update workspace
export async function updateWorkspace(
  id: string,
  data: UpdateWorkspaceRequest
): Promise<Workspace> {
  const response = await apiClient.patch<ApiResponse<Workspace>>(
    `/workspaces/${id}`,
    data
  );
  return response.data.data!;
}

// Delete workspace
export async function deleteWorkspace(id: string): Promise<void> {
  await apiClient.delete(`/workspaces/${id}`);
}

// Start workspace
export async function startWorkspace(id: string): Promise<Workspace> {
  const response = await apiClient.post<ApiResponse<Workspace>>(
    `/workspaces/${id}/start`
  );
  return response.data.data!;
}

// Stop workspace
export async function stopWorkspace(id: string): Promise<Workspace> {
  const response = await apiClient.post<ApiResponse<Workspace>>(
    `/workspaces/${id}/stop`
  );
  return response.data.data!;
}
