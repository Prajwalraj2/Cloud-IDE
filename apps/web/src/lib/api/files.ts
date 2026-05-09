// =============================================================================
// File System API Client
// =============================================================================
// Functions to interact with the backend File System API
// =============================================================================

import { getAuthToken } from "@/lib/auth";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api/v1";

export interface FileInfo {
  name: string;
  path: string;
  type: "file" | "directory";
  size: number;
  modified: string;
  permissions: string;
}

export interface FileContent {
  path: string;
  content: string;
  encoding: string;
  size: number;
}

export interface FileTreeNode extends FileInfo {
  children?: FileTreeNode[];
  isExpanded?: boolean;
  isLoading?: boolean;
}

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

export async function listFiles(
  workspaceId: string,
  path: string = "/home/coder/workspace"
): Promise<FileInfo[]> {
  const encodedPath = encodeURIComponent(path);
  const result = await fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files?path=${encodedPath}`
  );
  // API returns { path: "...", files: [...] }
  return result?.files || [];
}

export async function readFile(
  workspaceId: string,
  path: string
): Promise<FileContent> {
  const cleanPath = path.startsWith("/") ? path.slice(1) : path;
  return fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files/${cleanPath}`
  );
}

export async function writeFile(
  workspaceId: string,
  path: string,
  content: string
): Promise<{ message: string; path: string }> {
  const cleanPath = path.startsWith("/") ? path.slice(1) : path;
  return fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files/${cleanPath}`,
    {
      method: "PUT",
      body: JSON.stringify({ content }),
    }
  );
}

export async function createDirectory(
  workspaceId: string,
  path: string
): Promise<{ message: string; path: string }> {
  return fetchWithAuth(`${API_URL}/workspaces/${workspaceId}/files/mkdir`, {
    method: "POST",
    body: JSON.stringify({ path }),
  });
}

export async function deleteFile(
  workspaceId: string,
  path: string
): Promise<{ message: string }> {
  const cleanPath = path.startsWith("/") ? path.slice(1) : path;
  return fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files/${cleanPath}`,
    {
      method: "DELETE",
    }
  );
}

export async function moveFile(
  workspaceId: string,
  sourcePath: string,
  destinationPath: string
): Promise<{ message: string; path: string }> {
  return fetchWithAuth(`${API_URL}/workspaces/${workspaceId}/files/move`, {
    method: "POST",
    body: JSON.stringify({
      source: sourcePath,
      destination: destinationPath,
    }),
  });
}

export function getFileIcon(fileName: string, isDirectory: boolean): string {
  if (isDirectory) return "folder";

  const ext = fileName.split(".").pop()?.toLowerCase();
  
  const iconMap: Record<string, string> = {
    js: "javascript",
    jsx: "javascript",
    ts: "typescript",
    tsx: "typescript",
    json: "json",
    md: "markdown",
    html: "html",
    css: "css",
    scss: "css",
    py: "python",
    go: "go",
    rs: "rust",
    java: "java",
    rb: "ruby",
    php: "php",
    yml: "yaml",
    yaml: "yaml",
    xml: "xml",
    svg: "image",
    png: "image",
    jpg: "image",
    jpeg: "image",
    gif: "image",
    ico: "image",
    txt: "text",
    env: "env",
    gitignore: "git",
    dockerfile: "docker",
    lock: "lock",
  };

  return iconMap[ext || ""] || "file";
}

export function sortFiles(files: FileInfo[] | undefined | null): FileInfo[] {
  if (!files || !Array.isArray(files)) {
    return [];
  }
  return [...files].sort((a, b) => {
    if (a.type === "directory" && b.type !== "directory") return -1;
    if (a.type !== "directory" && b.type === "directory") return 1;
    return a.name.localeCompare(b.name);
  });
}
