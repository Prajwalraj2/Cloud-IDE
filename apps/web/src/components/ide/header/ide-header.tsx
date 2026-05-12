"use client";

// =============================================================================
// IDE Header Component
// =============================================================================
// Top bar with workspace name, actions, and navigation
// =============================================================================

import { useRouter } from "next/navigation";
import {
  ArrowLeft,
  Play,
  Square,
  RefreshCw,
  Settings,
  ExternalLink,
  Loader2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { Workspace } from "@/types";

interface IDEHeaderProps {
  workspace: Workspace;
}

export function IDEHeader({ workspace }: IDEHeaderProps) {
  const router = useRouter();

  const handleBack = () => {
    router.push("/dashboard");
  };

  const handleOpenExternal = () => {
    if (workspace.ingress_url) {
      window.open(workspace.ingress_url, "_blank");
    }
  };

  return (
    <header className="h-12 bg-[#323233] border-b border-[#3c3c3c] flex items-center justify-between px-4">


      {/* Left Section - Back button and workspace name */}
      <div className="flex items-center gap-3">

        {/* Back button */}
        <Button
          variant="ghost"
          size="sm"
          onClick={handleBack}
          className="text-gray-400 hover:text-white hover:bg-[#3c3c3c]"
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          Back
        </Button>

        <div className="h-4 w-px bg-[#3c3c3c]" />

        {/* Workspace name and template icon */}
        <div className="flex items-center gap-2">

          {/* Template icon */}
          <span className="text-lg">
            {workspace.template === "nodejs" ? "🟢" : 
             workspace.template === "python" ? "🐍" :
             workspace.template === "react" ? "⚛️" : "📁"}
          </span>

          {/* Workspace name */}
          <span className="text-white font-medium">{workspace.name}</span>
          <span className="text-gray-500 text-sm capitalize">
            ({workspace.template})
          </span>
        </div>
      </div>



      {/* Center Section - Status badge  - Running badge or Loading badge */}
      <div className="flex items-center gap-2">
        {workspace.status === "running" ? (
          <Button
            variant="ghost"
            size="sm"
            className="text-green-400 hover:text-green-300 hover:bg-[#3c3c3c]"
            disabled
          >
            <span className="h-2 w-2 rounded-full bg-green-400 mr-2 animate-pulse" />
            Running
          </Button>
        ) : (
          <Button
            variant="ghost"
            size="sm"
            className="text-yellow-400 hover:text-yellow-300 hover:bg-[#3c3c3c]"
            disabled
          >
            <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            {workspace.status}
          </Button>
        )}
      </div>

      {/* Right Section - Open in new tab button and dropdown menu */}
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="icon"
          className="text-gray-400 hover:text-white hover:bg-[#3c3c3c]"
          onClick={handleOpenExternal}
          title="Open in new tab"
        >
          <ExternalLink className="h-4 w-4" />
        </Button>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              className="text-gray-400 hover:text-white hover:bg-[#3c3c3c]"
            >
              <Settings className="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuItem onClick={handleOpenExternal}>
              <ExternalLink className="h-4 w-4 mr-2" />
              Open in new tab
            </DropdownMenuItem>
            <DropdownMenuItem onClick={handleBack}>
              <ArrowLeft className="h-4 w-4 mr-2" />
              Back to Dashboard
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
