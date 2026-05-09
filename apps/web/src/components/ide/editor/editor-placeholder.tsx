"use client";

// =============================================================================
// Editor Placeholder Component
// =============================================================================
// Temporary placeholder for Monaco editor
// Will be replaced with actual editor in Phase 3
// =============================================================================

import { Code2, FileCode } from "lucide-react";

export function EditorPlaceholder() {
  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Tab Bar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center px-2">
        <div className="flex items-center gap-2 px-3 py-1 bg-[#1e1e1e] border-t-2 border-[#007acc] rounded-t">
          <FileCode className="h-4 w-4 text-yellow-400" />
          <span className="text-sm text-gray-300">Welcome</span>
        </div>
      </div>

      {/* Editor Content Placeholder */}
      <div className="flex-1 flex items-center justify-center">
        <div className="text-center">
          <Code2 className="h-16 w-16 text-gray-600 mx-auto mb-4" />
          <h2 className="text-xl font-semibold text-gray-400 mb-2">
            DevOpsee IDE
          </h2>
          <p className="text-gray-500 text-sm max-w-md">
            Welcome to your cloud workspace! Click on a file in the explorer
            to start editing.
          </p>
          <div className="mt-6 space-y-2 text-xs text-gray-600">
            <p>Phase 3: Monaco Editor integration coming soon</p>
            <p className="text-gray-700">
              Supports: JavaScript, TypeScript, Python, Go, and more
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
