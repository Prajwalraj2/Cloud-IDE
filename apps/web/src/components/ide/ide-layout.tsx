"use client";

// =============================================================================
// IDE Layout Component
// =============================================================================
// Main container for the IDE with resizable panels:
// - Sidebar (file tree)
// - Editor area
// - Preview pane
// - Terminal panel
// =============================================================================

import {
  ResizableHandle,
  ResizablePanel,
  ResizablePanelGroup,
} from "@/components/ui/resizable";
import { IDEHeader } from "./header/ide-header";
import { StatusBar } from "./statusbar/status-bar";
import { FilePlaceholder } from "./sidebar/file-placeholder";
import { EditorPlaceholder } from "./editor/editor-placeholder";
import { TerminalPlaceholder } from "./terminal/terminal-placeholder";
import { PreviewPlaceholder } from "./preview/preview-placeholder";
import type { Workspace } from "@/types";

interface IDELayoutProps {
  workspace: Workspace;
}

export function IDELayout({ workspace }: IDELayoutProps) {
  return (
    <div className="h-screen w-screen flex flex-col bg-[#1e1e1e] overflow-hidden">
      {/* Header */}
      <IDEHeader workspace={workspace} />

      {/* Main IDE Area */}
      <div className="flex-1 overflow-hidden">
        <ResizablePanelGroup orientation="horizontal">
          {/* Sidebar - File Tree */}
          <ResizablePanel defaultSize={20}>
            <div className="h-full bg-[#252526]">
              <FilePlaceholder workspaceId={workspace.id} />
            </div>
          </ResizablePanel>

          <ResizableHandle className="w-1" />

          {/* Editor + Preview + Terminal */}
          <ResizablePanel defaultSize={80}>
            <ResizablePanelGroup orientation="vertical">
              {/* Editor + Preview (horizontal) */}
              <ResizablePanel defaultSize={70}>
                <ResizablePanelGroup orientation="horizontal">
                  {/* Editor Area */}
                  <ResizablePanel defaultSize={60}>
                    <EditorPlaceholder />
                  </ResizablePanel>

                  <ResizableHandle className="w-1" />

                  {/* Preview Pane */}
                  <ResizablePanel defaultSize={40}>
                    <PreviewPlaceholder url={workspace.ingress_url} />
                  </ResizablePanel>
                </ResizablePanelGroup>
              </ResizablePanel>

              <ResizableHandle className="h-1" />

              {/* Terminal Panel */}
              <ResizablePanel defaultSize={30}>
                <TerminalPlaceholder workspaceId={workspace.id} />
              </ResizablePanel>
            </ResizablePanelGroup>
          </ResizablePanel>
        </ResizablePanelGroup>
      </div>

      {/* Status Bar */}
      <StatusBar workspace={workspace} />
    </div>
  );
}
