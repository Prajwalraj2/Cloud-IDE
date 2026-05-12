// =============================================================================
// File System API Client
// =============================================================================
// Functions to interact with the backend File System API
// =============================================================================


/**
 * This file defines an API client for the file system API.
 * 
 * The purpose of the file system API client is to interact with the backend file system API.
 * 
 * - It imports `getAuthToken` from the `@/lib/auth` file to get the authentication token.
 * - It defines an interface `FileInfo` to define the file information.
 * - It defines an interface `FileContent` to define the file content.
 * - It defines an interface `FileTreeNode` to define the file tree node.
 * - It defines a function `fetchWithAuth` to fetch the data with the authentication token.
 * - It defines a function `listFiles` to list the files in a workspace.
 * - It defines a function `readFile` to read the content of a file.
 * - It defines a function `writeFile` to write the content of a file.
 * - It defines a function `createDirectory` to create a directory in a workspace.
 * - It defines a function `deleteFile` to delete a file in a workspace.
 * - It defines a function `moveFile` to move a file in a workspace.
 * - It defines a function `getFileIcon` to get the icon of a file.
 * - It defines a function `sortFiles` to sort the files in a workspace.
 */

import { getAuthToken } from "@/lib/auth";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api/v1";


// =============================================================================
// FILE INFO INTERFACE
// =============================================================================
// This interface defines the file information.
// =============================================================================
export interface FileInfo {
  name: string;
  path: string;
  type: "file" | "directory";
  size: number;
  modified: string;
  permissions: string;
}

// =============================================================================
// FILE CONTENT INTERFACE
// =============================================================================
// This interface defines the file content.
// =============================================================================
export interface FileContent {
  path: string;
  content: string;
  encoding: string;
  size: number;
}

// =============================================================================
// FILE TREE NODE INTERFACE
// =============================================================================
// This interface defines the file tree node.
// =============================================================================
export interface FileTreeNode extends FileInfo {
  children?: FileTreeNode[];
  isExpanded?: boolean;
  isLoading?: boolean;
}

// =============================================================================
// FETCH WITH AUTH FUNCTION
// =============================================================================
// This function fetches the data with the authentication token.
// =============================================================================
// This is a helper function to fetch the data with the authentication token. -> 
// It is used by all the other functions in this file to make the request to the API with the authentication token.
async function fetchWithAuth(url: string, options: RequestInit = {}) {
  // Get the authentication token from the local storage.
  const token = getAuthToken();
  // If the token is not found, throw an error.
  if (!token) {
    throw new Error("Not authenticated");
  }

  // Make the request to the API with the authentication token.
  const response = await fetch(url, {
    ...options,
    headers: {
      ...options.headers,
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
    },
  });

  // Parse the response data.
  const data = await response.json();


  // If the response is not ok, throw an error.
  if (!response.ok) {
    throw new Error(data.error?.message || "API request failed");
  }

  return data.data;
}


// =============================================================================
// LIST FILES FUNCTION
// =============================================================================
// This function lists the files in a workspace.
// =============================================================================
export async function listFiles(
  workspaceId: string,
  path: string = "/home/coder/workspace"
): Promise<FileInfo[]> {
  // Encode the path.
  const encodedPath = encodeURIComponent(path);
  // Make the request to the API with the encoded path.
  const result = await fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files?path=${encodedPath}`
  );
  // Return the files.
  return result?.files || [];
}



// =============================================================================
// READ FILE FUNCTION
// =============================================================================
// This function reads the content of a file.
// =============================================================================
export async function readFile(
  workspaceId: string,
  path: string
): Promise<FileContent> {
  const cleanPath = path.startsWith("/") ? path.slice(1) : path;
  return fetchWithAuth(
    `${API_URL}/workspaces/${workspaceId}/files/${cleanPath}`
  );
}


// =============================================================================
// WRITE FILE FUNCTION
// =============================================================================
// This function writes the content of a file.
// =============================================================================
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


// =============================================================================
// CREATE DIRECTORY FUNCTION
// =============================================================================
// This function creates a directory in a workspace.
// =============================================================================
export async function createDirectory(
  workspaceId: string,
  path: string
): Promise<{ message: string; path: string }> {
  return fetchWithAuth(`${API_URL}/workspaces/${workspaceId}/files/mkdir`, {
    method: "POST",
    body: JSON.stringify({ path }),
  });
}


// =============================================================================
// DELETE FILE FUNCTION
// =============================================================================
// This function deletes a file in a workspace.
// =============================================================================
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


// =============================================================================
// MOVE FILE FUNCTION
// =============================================================================
// This function moves a file in a workspace.
// =============================================================================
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
