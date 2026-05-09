"use client";

// =============================================================================
// File Explorer Component
// =============================================================================
// Real file explorer connected to the File System API
// =============================================================================

import { useState, useEffect, useCallback } from "react";
import {
  Folder,
  FolderOpen,
  File,
  FileCode,
  FileJson,
  FileText,
  ChevronRight,
  ChevronDown,
  RefreshCw,
  Plus,
  FilePlus,
  FolderPlus,
  Trash2,
  Loader2,
  AlertCircle,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import { listFiles, sortFiles, type FileInfo } from "@/lib/api/files";
import { cn } from "@/lib/utils";

interface FileExplorerProps {
  workspaceId: string;
  onFileSelect?: (path: string, fileName: string) => void;
  selectedFile?: string;
}

interface FileTreeNode extends FileInfo {
  children?: FileTreeNode[];
  isExpanded?: boolean;
  isLoading?: boolean;
}

const BASE_PATH = "/home/coder/workspace";

export function FileExplorer({
  workspaceId,
  onFileSelect,
  selectedFile,
}: FileExplorerProps) {
  const [files, setFiles] = useState<FileTreeNode[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [expandedPaths, setExpandedPaths] = useState<Set<string>>(new Set());

  const fetchFiles = useCallback(
    async (path: string = BASE_PATH): Promise<FileTreeNode[]> => {
      try {
        const fileList = await listFiles(workspaceId, path);
        const sortedFiles = sortFiles(fileList);
        if (sortedFiles.length === 0) {
          console.log("No files found at path:", path);
        }
        return sortedFiles.map((f) => ({
          ...f,
          isExpanded: false,
          isLoading: false,
          children: f.type === "directory" ? undefined : undefined,
        }));
      } catch (err) {
        console.error("Failed to fetch files:", err);
        throw err;
      }
    },
    [workspaceId]
  );

  const loadRootFiles = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const rootFiles = await fetchFiles(BASE_PATH);
      setFiles(rootFiles);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }, [fetchFiles]);

  useEffect(() => {
    loadRootFiles();
  }, [loadRootFiles]);

  const toggleFolder = async (path: string) => {
    const isCurrentlyExpanded = expandedPaths.has(path);

    if (isCurrentlyExpanded) {
      setExpandedPaths((prev) => {
        const next = new Set(prev);
        next.delete(path);
        return next;
      });
    } else {
      setExpandedPaths((prev) => new Set(prev).add(path));

      setFiles((prevFiles) => {
        const updateNode = (nodes: FileTreeNode[]): FileTreeNode[] => {
          return nodes.map((node) => {
            if (node.path === path && node.type === "directory") {
              return { ...node, isLoading: true };
            }
            if (node.children) {
              return { ...node, children: updateNode(node.children) };
            }
            return node;
          });
        };
        return updateNode(prevFiles);
      });

      try {
        const children = await fetchFiles(path);

        setFiles((prevFiles) => {
          const updateNode = (nodes: FileTreeNode[]): FileTreeNode[] => {
            return nodes.map((node) => {
              if (node.path === path && node.type === "directory") {
                return { ...node, children, isLoading: false, isExpanded: true };
              }
              if (node.children) {
                return { ...node, children: updateNode(node.children) };
              }
              return node;
            });
          };
          return updateNode(prevFiles);
        });
      } catch (err) {
        console.error("Failed to load folder:", err);
        setExpandedPaths((prev) => {
          const next = new Set(prev);
          next.delete(path);
          return next;
        });
        setFiles((prevFiles) => {
          const updateNode = (nodes: FileTreeNode[]): FileTreeNode[] => {
            return nodes.map((node) => {
              if (node.path === path) {
                return { ...node, isLoading: false };
              }
              if (node.children) {
                return { ...node, children: updateNode(node.children) };
              }
              return node;
            });
          };
          return updateNode(prevFiles);
        });
      }
    }
  };

  const handleFileClick = (file: FileTreeNode) => {
    if (file.type === "directory") {
      toggleFolder(file.path);
    } else {
      onFileSelect?.(file.path, file.name);
    }
  };

  const getFileIcon = (file: FileTreeNode, isExpanded: boolean) => {
    if (file.type === "directory") {
      return isExpanded ? (
        <FolderOpen className="h-4 w-4 text-yellow-500" />
      ) : (
        <Folder className="h-4 w-4 text-yellow-500" />
      );
    }

    const ext = file.name.split(".").pop()?.toLowerCase();

    switch (ext) {
      case "js":
      case "jsx":
        return <FileCode className="h-4 w-4 text-yellow-400" />;
      case "ts":
      case "tsx":
        return <FileCode className="h-4 w-4 text-blue-400" />;
      case "json":
        return <FileJson className="h-4 w-4 text-yellow-300" />;
      case "md":
        return <FileText className="h-4 w-4 text-blue-300" />;
      case "py":
        return <FileCode className="h-4 w-4 text-green-400" />;
      case "go":
        return <FileCode className="h-4 w-4 text-cyan-400" />;
      case "html":
        return <FileCode className="h-4 w-4 text-orange-400" />;
      case "css":
      case "scss":
        return <FileCode className="h-4 w-4 text-purple-400" />;
      default:
        return <File className="h-4 w-4 text-gray-400" />;
    }
  };

  const renderFileTree = (nodes: FileTreeNode[], depth: number = 0) => {
    return nodes.map((file) => {
      const isExpanded = expandedPaths.has(file.path);
      const isSelected = selectedFile === file.path;

      return (
        <div key={file.path}>
          <div
            className={cn(
              "flex items-center gap-1 py-1 px-2 cursor-pointer hover:bg-[#2a2d2e] rounded text-sm",
              isSelected && "bg-[#094771] hover:bg-[#094771]"
            )}
            style={{ paddingLeft: `${depth * 12 + 8}px` }}
            onClick={() => handleFileClick(file)}
          >
            {file.type === "directory" ? (
              file.isLoading ? (
                <Loader2 className="h-4 w-4 text-gray-500 animate-spin" />
              ) : isExpanded ? (
                <ChevronDown className="h-4 w-4 text-gray-500" />
              ) : (
                <ChevronRight className="h-4 w-4 text-gray-500" />
              )
            ) : (
              <span className="w-4" />
            )}
            {getFileIcon(file, isExpanded)}
            <span className="truncate text-gray-300">{file.name}</span>
          </div>

          {file.type === "directory" && isExpanded && file.children && (
            <div>{renderFileTree(file.children, depth + 1)}</div>
          )}
        </div>
      );
    });
  };

  return (
    <div className="h-full flex flex-col text-gray-300">
      {/* Header */}
      <div className="h-9 px-4 flex items-center justify-between border-b border-[#3c3c3c]">
        <span className="text-xs font-semibold uppercase tracking-wider text-gray-400">
          Explorer
        </span>
        <div className="flex items-center gap-1">
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="h-6 w-6 text-gray-400 hover:text-white"
              >
                <Plus className="h-3 w-3" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-40">
              <DropdownMenuItem disabled>
                <FilePlus className="h-4 w-4 mr-2" />
                New File
              </DropdownMenuItem>
              <DropdownMenuItem disabled>
                <FolderPlus className="h-4 w-4 mr-2" />
                New Folder
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 text-gray-400 hover:text-white"
            onClick={loadRootFiles}
            disabled={loading}
          >
            <RefreshCw className={cn("h-3 w-3", loading && "animate-spin")} />
          </Button>
        </div>
      </div>

      {/* Project Header */}
      <div className="px-4 py-2 text-xs text-gray-500 uppercase tracking-wider border-b border-[#3c3c3c]">
        Project
      </div>

      {/* File Tree */}
      <div className="flex-1 overflow-auto py-1">
        {loading && files.length === 0 ? (
          <div className="flex items-center justify-center h-32">
            <Loader2 className="h-6 w-6 text-gray-500 animate-spin" />
          </div>
        ) : error ? (
          <div className="flex flex-col items-center justify-center h-32 px-4 text-center">
            <AlertCircle className="h-6 w-6 text-red-400 mb-2" />
            <p className="text-xs text-red-400">{error}</p>
            <Button
              variant="ghost"
              size="sm"
              className="mt-2 text-xs"
              onClick={loadRootFiles}
            >
              Retry
            </Button>
          </div>
        ) : files.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-32 px-4 text-center">
            <Folder className="h-6 w-6 text-gray-500 mb-2" />
            <p className="text-xs text-gray-500">No files found</p>
          </div>
        ) : (
          renderFileTree(files)
        )}
      </div>
    </div>
  );
}
