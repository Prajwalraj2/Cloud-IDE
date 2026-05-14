// =============================================================================
// Ports API Client
// =============================================================================
// Functions to interact with the backend Port Detection API
// =============================================================================

import { getAuthToken } from "@/lib/auth";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api/v1";

// =============================================================================
// PORT INFO INTERFACE
// =============================================================================
export interface PortInfo {
  port: number;
  url: string;
  process: string;
  state: string;
}

export interface PortsResponse {
  ports: PortInfo[];
  total: number;
}

// =============================================================================
// FETCH WITH AUTH FUNCTION
// =============================================================================
async function fetchWithAuth(url: string, options: RequestInit = {}) {
  const token = getAuthToken();
  if (!token) {
    throw new Error("Not authenticated");
  }

  const response = await fetch(url, {
    ...options,
    headers: {
      ...options.headers,
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
    },
  });

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error?.message || "API request failed");
  }

  return data.data;
}

// =============================================================================
// DETECT PORTS FUNCTION
// =============================================================================
// Fetches the list of ports listening in a workspace container
// =============================================================================
export async function detectPorts(workspaceId: string): Promise<PortsResponse> {
  const result = await fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/ports`
  );
  return {
    ports: result?.ports || [],
    total: result?.total || 0,
  };
}

// =============================================================================
// BUILD PORT URL FUNCTION
// =============================================================================
// Constructs a preview URL for a given port based on workspace name and domain
// =============================================================================
export function buildPortUrl(
  workspaceName: string,
  port: number,
  baseDomain: string = "127.0.0.1.nip.io"
): string {
  const normalizedName = workspaceName.startsWith("ws-")
    ? workspaceName
    : `ws-${workspaceName}`;

  if (port === 3000) {
    return `http://${normalizedName}.${baseDomain}`;
  }
  return `http://${port}-${normalizedName}.${baseDomain}`;
}
