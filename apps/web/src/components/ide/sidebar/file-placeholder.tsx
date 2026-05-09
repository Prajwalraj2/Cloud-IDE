"use client";

// =============================================================================
// File Tree Placeholder Component
// =============================================================================
// Temporary placeholder for the file tree
// Will be replaced with actual file explorer in Phase 2
// =============================================================================

import { Folder, File, ChevronRight, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";

interface FilePlaceholderProps {
  workspaceId: string;
}

export function FilePlaceholder({ workspaceId }: FilePlaceholderProps) {
  return (
    <div className="h-full flex flex-col text-gray-300">
      {/* Header */}
      <div className="h-9 px-4 flex items-center justify-between border-b border-[#3c3c3c]">
        <span className="text-xs font-semibold uppercase tracking-wider text-gray-400">
          Explorer
        </span>
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
        >
          <RefreshCw className="h-3 w-3" />
        </Button>
      </div>

      {/* File Tree Placeholder */}
      <div className="flex-1 p-2 overflow-auto">
        <div className="text-xs text-gray-500 mb-2 px-2">PROJECT</div>
        
        {/* Mock folder structure */}
        <div className="space-y-1">
          <div className="flex items-center gap-1 px-2 py-1 hover:bg-[#2a2d2e] rounded cursor-pointer">
            <ChevronRight className="h-4 w-4 text-gray-500" />
            <Folder className="h-4 w-4 text-yellow-500" />
            <span className="text-sm">src</span>
          </div>
          <div className="flex items-center gap-1 px-2 py-1 hover:bg-[#2a2d2e] rounded cursor-pointer ml-4">
            <File className="h-4 w-4 text-blue-400" />
            <span className="text-sm">index.js</span>
          </div>
          <div className="flex items-center gap-1 px-2 py-1 hover:bg-[#2a2d2e] rounded cursor-pointer">
            <File className="h-4 w-4 text-green-400" />
            <span className="text-sm">package.json</span>
          </div>
          <div className="flex items-center gap-1 px-2 py-1 hover:bg-[#2a2d2e] rounded cursor-pointer">
            <File className="h-4 w-4 text-gray-400" />
            <span className="text-sm">README.md</span>
          </div>
        </div>

        {/* Info Message */}
        <div className="mt-8 px-2 text-xs text-gray-500 text-center">
          <p>File explorer coming in Phase 2</p>
          <p className="mt-1 text-gray-600">Workspace: {workspaceId.slice(0, 8)}...</p>
        </div>
      </div>
    </div>
  );
}
