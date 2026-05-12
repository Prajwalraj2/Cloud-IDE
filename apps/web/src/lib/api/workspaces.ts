// =============================================================================
// Workspaces API Functions
// =============================================================================

/**
 * This file defines an API client for the workspaces API.
 * 
 * The purpose of the workspaces API client is to interact with the backend workspaces API.
 * 
 * - It imports `apiClient` from the `@/lib/api/client` file to make the request to the API. -> This is the client to make the request to the API.
 * - It imports `ApiResponse`, `Workspace`, `WorkspaceListResponse`, `CreateWorkspaceRequest`, `UpdateWorkspaceRequest` from the `@/types` file to define the types of the response.
 * - It exports a function `listWorkspaces` to list the workspaces.
 * - It exports a function `getWorkspace` to get a single workspace.
 * - It exports a function `createWorkspace` to create a workspace.
 * - It exports a function `updateWorkspace` to update a workspace.
 * - It exports a function `deleteWorkspace` to delete a workspace.
 * - It exports a function `startWorkspace` to start a workspace.
 * - It exports a function `stopWorkspace` to stop a workspace.
 */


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
