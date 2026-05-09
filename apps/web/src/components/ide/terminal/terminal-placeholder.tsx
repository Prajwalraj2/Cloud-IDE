"use client";

// =============================================================================
// Terminal Placeholder Component
// =============================================================================
// Temporary placeholder for xterm.js terminal
// Will be replaced with actual terminal in Phase 4
// =============================================================================

import { Terminal, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";

interface TerminalPlaceholderProps {
  workspaceId: string;
}

export function TerminalPlaceholder({ workspaceId }: TerminalPlaceholderProps) {
  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Terminal Tab Bar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center justify-between px-2">
        <div className="flex items-center gap-1">
          <div className="flex items-center gap-2 px-3 py-1 bg-[#1e1e1e] rounded-t text-gray-300">
            <Terminal className="h-3 w-3" />
            <span className="text-xs">bash</span>
          </div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
        >
          <Plus className="h-3 w-3" />
        </Button>
      </div>

      {/* Terminal Content Placeholder */}
      <div className="flex-1 p-4 font-mono text-sm">
        <div className="text-green-400">
          coder@workspace:~/project$
          <span className="text-gray-400 ml-2 animate-pulse">▊</span>
        </div>
        
        <div className="mt-4 text-gray-500 text-xs">
          <p>Terminal WebSocket integration coming in Phase 4</p>
          <p className="mt-1">
            Will connect to: ws://localhost:8081/ws/terminal/{workspaceId.slice(0, 8)}...
          </p>
        </div>

        {/* Mock terminal output */}
        <div className="mt-6 space-y-1 text-gray-400">
          <p><span className="text-green-400">$</span> ls -la</p>
          <p>total 24</p>
          <p>drwxr-xr-x  3 coder coder 4096 Jan 18 08:04 .</p>
          <p>drwxr-x---  1 coder coder 4096 May  9 06:58 ..</p>
          <p>-rw-r--r--  1 coder coder   91 Jan 18 08:04 index.js</p>
          <p>-rw-r--r--  1 coder coder  313 Jan 18 08:04 package.json</p>
          <p>-rw-r--r--  1 coder coder  329 Jan 18 08:04 README.md</p>
        </div>
      </div>
    </div>
  );
}
