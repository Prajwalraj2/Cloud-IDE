"use client";

// =============================================================================
// Status Bar Component
// =============================================================================
// Bottom status bar showing:
// - Language
// - Line/Column
// - Connection status
// - Encoding
// =============================================================================

import { Wifi, WifiOff } from "lucide-react";
import type { Workspace } from "@/types";

interface StatusBarProps {
  workspace: Workspace;
}

export function StatusBar({ workspace }: StatusBarProps) {
  const isConnected = workspace.status === "running";

  return (
    <footer className="h-6 bg-[#007acc] flex items-center justify-between px-3 text-white text-xs">
      {/* Left Section - Connection status and template */}
      <div className="flex items-center gap-4">
        <span className="flex items-center gap-1">
          {isConnected ? (
            <>
              <Wifi className="h-3 w-3" />
              <span>Connected</span>
            </>
          ) : (
            <>
              <WifiOff className="h-3 w-3" />
              <span>Disconnected</span>
            </>
          )}
        </span>
        <span>{workspace.template}</span>
      </div>

      {/* Right Section */}
      <div className="flex items-center gap-4">
        <span>UTF-8</span>
        <span>LF</span>
        <span>Ln 1, Col 1</span>
      </div>
    </footer>
  );
}
