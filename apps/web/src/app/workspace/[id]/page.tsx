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

// This function fetches the workspace from the API.
async function fetchWorkspace(id: string) {

  // First get the token from the auth store.
  const token = getAuthToken();

  // If the token is not found, throw an error.
  if (!token) {
    throw new Error("Not authenticated");
  }


  // Then fetch the workspace from the API. With the token in the headers. And id as the param.
  const response = await fetch(`${API_URL}/workspaces/${id}`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  // If the response is not ok, throw an error.
  if (!response.ok) {
    throw new Error("Failed to fetch workspace");
  }


  // Then parse the response as json.
  const data = await response.json();
  return data.data;
}

export default function WorkspacePage() {

  // Use the useParams hook to get the id from the url.
  const params = useParams();

  // Use the useRouter hook to get the router.
  const router = useRouter();

  // Then get the workspace id from the params.
  const workspaceId = params.id as string;



  // Then use the useQuery hook to fetch the workspace from the API.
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

  console.log(workspace);
//   {
//     "id": "25f25706-abcf-49e0-b455-bbada58bcc7a",
//     "name": "My Python Dev Env",
//     "template": "python",
//     "status": "running",
//     "source_type": "template",
//     "source_branch": "main",
//     "ingress_url": "http://ws-ws-25f25706-my-python-dev-env.127.0.0.1.nip.io",
//     "cpu_limit": "500m",
//     "memory_limit": "512Mi",
//     "storage_limit": "2Gi",
//     "created_at": "2026-05-12T10:22:07.784944Z",
//     "last_accessed_at": "2026-05-12T11:07:59.113581Z"
// }

  // Loading state - Show a loading skeleton while the workspace is being fetched.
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

  // Error state - Show an error message if the workspace fails to load.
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


  // Workspace not running or creating - Show a message and a button to go back to the dashboard.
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

  // Render IDE - Render the IDE layout with the workspace data.
  //   {
//     "id": "25f25706-abcf-49e0-b455-bbada58bcc7a",
//     "name": "My Python Dev Env",
//     "template": "python",
//     "status": "running",
//     "source_type": "template",
//     "source_branch": "main",
//     "ingress_url": "http://ws-ws-25f25706-my-python-dev-env.127.0.0.1.nip.io",
//     "cpu_limit": "500m",
//     "memory_limit": "512Mi",
//     "storage_limit": "2Gi",
//     "created_at": "2026-05-12T10:22:07.784944Z",
//     "last_accessed_at": "2026-05-12T11:07:59.113581Z"
// }
  return <IDELayout workspace={workspace} />;
}
