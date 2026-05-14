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

import { useState } from "react";
import {
  ResizableHandle,
  ResizablePanel,
  ResizablePanelGroup,
} from "@/components/ui/resizable";
import { IDEHeader } from "./header/ide-header";
import { StatusBar } from "./statusbar/status-bar";
import { FileExplorer } from "./sidebar/file-explorer";
import { CodeEditor } from "./editor/code-editor";
import { Terminal } from "./terminal/terminal";
import { PreviewPane } from "./preview/preview-pane";
import type { Workspace } from "@/types";

interface IDELayoutProps {
  workspace: Workspace;
}

// workspace data that is passed to the IDE layout.
//   {
//     "id": "25f25706-abcf-49e0-b455-bbada58bcc7a",
//     "name": "My Python Dev Env",
//     "template": "python",
//     "status": "running",
//     "source_type": "template",
//     "source_branch": "main",
//     "ingress_url": "http://ws-ws-25f25706-my-python-dev-env.127.0.0.1.nip.io",
//     "cpu_limit": "500m",
//     "memory_limit": "512Mi",
//     "storage_limit": "2Gi",
//     "created_at": "2026-05-12T10:22:07.784944Z",
//     "last_accessed_at": "2026-05-12T11:07:59.113581Z"
// }

export function IDELayout({ workspace }: IDELayoutProps) {
  const [selectedFile, setSelectedFile] = useState<string | undefined>();
  const [selectedFileName, setSelectedFileName] = useState<string | undefined>();

  const handleFileSelect = (path: string, fileName: string) => {
    setSelectedFile(path);
    setSelectedFileName(fileName);
  };

  return (
    <div className="h-screen w-screen flex flex-col bg-[#1e1e1e] overflow-hidden">
      {/* Header */}
      <IDEHeader workspace={workspace} />

      {/* Main IDE Area */}
      <div className="flex-1 overflow-hidden">

        {/* Resizable Panel Group - Horizontal layout - Sidebar, Editor, Preview, Terminal */}
        <ResizablePanelGroup orientation="horizontal">

          {/* Sidebar Panel - File Tree */}
          <ResizablePanel defaultSize={20}>
            <div className="h-full bg-[#252526]">
              <FileExplorer
                workspaceId={workspace.id}
                onFileSelect={handleFileSelect}
                selectedFile={selectedFile}
              />
            </div>
          </ResizablePanel>


          {/* Resizable Handle - Vertical divider */}
          <ResizableHandle className="w-1" />



          {/* Editor + Preview + Terminal - Editor area, Preview pane, Terminal panel */}
          <ResizablePanel defaultSize={80}>
            
            <ResizablePanelGroup orientation="vertical">
            
            
              {/* Editor + Preview (horizontal) */}
              <ResizablePanel defaultSize={70}>
                <ResizablePanelGroup orientation="horizontal">
                  {/* Editor Area */}
                  <ResizablePanel defaultSize={60}>
                    <CodeEditor
                      workspaceId={workspace.id}
                      selectedFile={selectedFile}
                      selectedFileName={selectedFileName}
                    />
                  </ResizablePanel>

                  {/* Resizable Handle - Vertical divider */}
                  <ResizableHandle className="w-1" />

                  {/* Preview Pane */}
                  <ResizablePanel defaultSize={40}>
                    <PreviewPane
                      workspaceId={workspace.id}
                      defaultUrl={workspace.ingress_url}
                    />
                  </ResizablePanel>
                </ResizablePanelGroup>
              </ResizablePanel>


              {/* Resizable Handle - Horizontal divider */}
              <ResizableHandle className="h-1" />

              {/* Terminal Panel */}
              <ResizablePanel defaultSize={30}>
                <Terminal workspaceId={workspace.id} />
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
