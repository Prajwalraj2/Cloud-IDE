"use client";

// =============================================================================
// Preview Placeholder Component
// =============================================================================
// Shows the running app in an iframe
// =============================================================================

import { RefreshCw, ExternalLink, Globe } from "lucide-react";
import { Button } from "@/components/ui/button";

interface PreviewPlaceholderProps {
  url?: string;
}

export function PreviewPlaceholder({ url }: PreviewPlaceholderProps) {
  const handleRefresh = () => {
    // Will refresh the iframe
    const iframe = document.getElementById("preview-iframe") as HTMLIFrameElement;
    if (iframe) {
      iframe.src = iframe.src;
    }
  };

  const handleOpenExternal = () => {
    if (url) {
      window.open(url, "_blank");
    }
  };

  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Preview Toolbar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center gap-2 px-2">
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
          onClick={handleRefresh}
        >
          <RefreshCw className="h-3 w-3" />
        </Button>

        <div className="flex-1 flex items-center gap-2 bg-[#3c3c3c] rounded px-2 py-1">
          <Globe className="h-3 w-3 text-gray-500" />
          <span className="text-xs text-gray-400 truncate">
            {url || "No preview available"}
          </span>
        </div>

        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
          onClick={handleOpenExternal}
          disabled={!url}
        >
          <ExternalLink className="h-3 w-3" />
        </Button>
      </div>

      {/* Preview Content */}
      <div className="flex-1 bg-white">
        {url ? (
          <iframe
            id="preview-iframe"
            src={url}
            className="w-full h-full border-0"
            title="App Preview"
            sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
          />
        ) : (
          <div className="h-full flex items-center justify-center bg-[#1e1e1e]">
            <div className="text-center">
              <Globe className="h-12 w-12 text-gray-600 mx-auto mb-3" />
              <p className="text-gray-400 text-sm">No preview available</p>
              <p className="text-gray-600 text-xs mt-1">
                Start a dev server to see your app here
              </p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
