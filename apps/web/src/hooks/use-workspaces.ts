// =============================================================================
// Workspace Hooks - React Query hooks for workspaces
// =============================================================================

/**
 * This file defines hooks for workspaces.
 * 
 * The purpose of the workspace hooks is to interact with the workspaces API.
 * 
 * - It imports `useMutation`, `useQuery`, `useQueryClient` from `@tanstack/react-query` to use the query client.
 * - It imports `listWorkspaces`, `getWorkspace`, `createWorkspace`, `updateWorkspace`, `deleteWorkspace`, `startWorkspace`, `stopWorkspace` from `@/lib/api/workspaces` to use the workspaces API.
 * - It imports `CreateWorkspaceRequest`, `UpdateWorkspaceRequest` from `@/types` to use the types of the request.
 * - It imports `toast` from `sonner` to use the toast notification.
 * - It exports a constant `workspaceKeys` to define the query keys for the workspaces.
 * - It exports a function `useWorkspaces` to list the workspaces.
 * - It exports a function `useWorkspace` to get a single workspace.
 * - It exports a function `useCreateWorkspace` to create a workspace.
 * - It exports a function `useUpdateWorkspace` to update a workspace.
 * - It exports a function `useDeleteWorkspace` to delete a workspace.
 * - It exports a function `useStartWorkspace` to start a workspace.
 * - It exports a function `useStopWorkspace` to stop a workspace.
 */

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  listWorkspaces,
  getWorkspace,
  createWorkspace,
  updateWorkspace,
  deleteWorkspace,
  startWorkspace,
  stopWorkspace,
} from "@/lib/api/workspaces";
import type { CreateWorkspaceRequest, UpdateWorkspaceRequest } from "@/types";
import { toast } from "sonner";

// Query keys
export const workspaceKeys = {
  all: ["workspaces"] as const,
  lists: () => [...workspaceKeys.all, "list"] as const,
  list: (page: number, pageSize: number) =>
    [...workspaceKeys.lists(), { page, pageSize }] as const,
  details: () => [...workspaceKeys.all, "detail"] as const,
  detail: (id: string) => [...workspaceKeys.details(), id] as const,
};

// List workspaces with auto-refresh for transitional states
export function useWorkspaces(page = 1, pageSize = 20, enablePolling = true) {
  return useQuery({
    queryKey: workspaceKeys.list(page, pageSize),
    queryFn: () => listWorkspaces(page, pageSize),
    // Auto-refresh every 3 seconds - will be smart about when to poll
    refetchInterval: enablePolling
      ? (query) => {
          // Access data from query state
          const data = query.state.data;
          // Check if any workspace is in a transitional state
          const hasTransitional = data?.workspaces?.some(
            (w) => w.status === "creating" || w.status === "stopping"
          );
          // Poll every 3 seconds if transitional, otherwise stop polling
          return hasTransitional ? 3000 : false;
        }
      : false,
  });
}

// Get single workspace
export function useWorkspace(id: string) {
  return useQuery({
    queryKey: workspaceKeys.detail(id),
    queryFn: () => getWorkspace(id),
    enabled: !!id,
  });
}

// Create workspace
export function useCreateWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateWorkspaceRequest) => createWorkspace(data),
    onSuccess: (workspace) => {
      queryClient.invalidateQueries({ queryKey: workspaceKeys.lists() });
      toast.success(`Workspace "${workspace.name}" created!`);
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Failed to create workspace";
      toast.error(message);
    },
  });
}

// Update workspace
export function useUpdateWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateWorkspaceRequest }) =>
      updateWorkspace(id, data),
    onSuccess: (workspace) => {
      queryClient.invalidateQueries({ queryKey: workspaceKeys.lists() });
      queryClient.setQueryData(workspaceKeys.detail(workspace.id), workspace);
      toast.success("Workspace updated!");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Failed to update workspace";
      toast.error(message);
    },
  });
}

// Delete workspace
export function useDeleteWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteWorkspace(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: workspaceKeys.lists() });
      toast.success("Workspace deleted!");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Failed to delete workspace";
      toast.error(message);
    },
  });
}

// Start workspace
export function useStartWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => startWorkspace(id),
    onSuccess: (workspace) => {
      queryClient.invalidateQueries({ queryKey: workspaceKeys.lists() });
      queryClient.setQueryData(workspaceKeys.detail(workspace.id), workspace);
      toast.success("Workspace starting...");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Failed to start workspace";
      toast.error(message);
    },
  });
}

// Stop workspace
export function useStopWorkspace() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => stopWorkspace(id),
    onSuccess: (workspace) => {
      queryClient.invalidateQueries({ queryKey: workspaceKeys.lists() });
      queryClient.setQueryData(workspaceKeys.detail(workspace.id), workspace);
      toast.success("Workspace stopped");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Failed to stop workspace";
      toast.error(message);
    },
  });
}
