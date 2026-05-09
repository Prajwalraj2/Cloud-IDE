"use client";

// =============================================================================
// IDE Page - /workspace/[id]
// =============================================================================
// This is the main entry point for the custom IDE experience.
// It fetches workspace data and renders the IDE layout.
// =============================================================================

import { useParams, useRouter } from "next/navigation";
import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { IDELayout } from "@/components/ide/ide-layout";
import { getAuthToken } from "@/lib/auth";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api/v1";

async function fetchWorkspace(id: string) {
  const token = getAuthToken();
  if (!token) {
    throw new Error("Not authenticated");
  }

  const response = await fetch(`${API_URL}/workspaces/${id}`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error("Failed to fetch workspace");
  }

  const data = await response.json();
  return data.data;
}

export default function WorkspacePage() {
  const params = useParams();
  const router = useRouter();
  const workspaceId = params.id as string;

  const {
    data: workspace,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["workspace", workspaceId],
    queryFn: () => fetchWorkspace(workspaceId),
    enabled: !!workspaceId,
    refetchInterval: (query) => {
      // Poll if workspace is not running yet
      const data = query.state.data;
      if (data?.status === "creating" || data?.status === "stopping") {
        return 3000;
      }
      return false;
    },
  });

  // Redirect to login if not authenticated
  useEffect(() => {
    const token = getAuthToken();
    if (!token) {
      router.push("/login");
    }
  }, [router]);

  // Loading state
  if (isLoading) {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-[#1e1e1e]">
        <div className="flex flex-col items-center gap-4">
          <Loader2 className="h-8 w-8 animate-spin text-blue-500" />
          <p className="text-gray-400">Loading workspace...</p>
        </div>
      </div>
    );
  }

  // Error state
  if (error) {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-[#1e1e1e]">
        <div className="flex flex-col items-center gap-4 text-center">
          <p className="text-red-400">Failed to load workspace</p>
          <p className="text-gray-500 text-sm">{(error as Error).message}</p>
          <button
            onClick={() => router.push("/dashboard")}
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            Back to Dashboard
          </button>
        </div>
      </div>
    );
  }

  // Workspace not running
  if (workspace?.status !== "running") {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-[#1e1e1e]">
        <div className="flex flex-col items-center gap-4 text-center">
          {workspace?.status === "creating" ? (
            <>
              <Loader2 className="h-8 w-8 animate-spin text-yellow-500" />
              <p className="text-yellow-400">Workspace is starting...</p>
              <p className="text-gray-500 text-sm">This may take a few moments</p>
            </>
          ) : (
            <>
              <p className="text-gray-400">Workspace is not running</p>
              <p className="text-gray-500 text-sm">Status: {workspace?.status}</p>
              <button
                onClick={() => router.push("/dashboard")}
                className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
              >
                Back to Dashboard
              </button>
            </>
          )}
        </div>
      </div>
    );
  }

  // Render IDE
  return <IDELayout workspace={workspace} />;
}
