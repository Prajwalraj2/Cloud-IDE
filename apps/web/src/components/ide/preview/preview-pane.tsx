"use client";

// =============================================================================
// Preview Pane Component
// =============================================================================
// Shows running app preview with port detection and selection
// =============================================================================

import { useState, useEffect, useCallback, useRef } from "react";
import {
  RefreshCw,
  ExternalLink,
  Globe,
  ChevronDown,
  Radio,
  AlertCircle,
  Loader2,
  Plus,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { detectPorts, type PortInfo } from "@/lib/api/ports";

interface PreviewPaneProps {
  workspaceId: string;
  defaultUrl?: string;
}

export function PreviewPane({ workspaceId, defaultUrl }: PreviewPaneProps) {
  const [ports, setPorts] = useState<PortInfo[]>([]);
  const [selectedPort, setSelectedPort] = useState<PortInfo | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [manualPort, setManualPort] = useState("");
  const [showManualInput, setShowManualInput] = useState(false);
  const [customUrl, setCustomUrl] = useState<string>(""); // User-editable URL
  const [isEditingUrl, setIsEditingUrl] = useState(false);
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const intervalRef = useRef<NodeJS.Timeout | null>(null);
  const urlInputRef = useRef<HTMLInputElement>(null);

  // Fetch detected ports
  const fetchPorts = useCallback(async () => {
    try {
      setIsLoading(true);
      setError(null);
      const response = await detectPorts(workspaceId);
      setPorts(response.ports);

      // Auto-select first port if none selected
      if (!selectedPort && response.ports.length > 0) {
        setSelectedPort(response.ports[0]);
      }
      // Update selected port URL if it's in the new list
      else if (selectedPort) {
        const updated = response.ports.find((p) => p.port === selectedPort.port);
        if (updated) {
          setSelectedPort(updated);
        }
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to detect ports");
    } finally {
      setIsLoading(false);
    }
  }, [workspaceId, selectedPort]);

  // Initial fetch and periodic refresh
  useEffect(() => {
    fetchPorts();

    // Refresh ports every 15 seconds (reduced from 5s to lower backend load)
    // For production, consider WebSocket push instead of polling
    intervalRef.current = setInterval(fetchPorts, 15000);

    return () => {
      if (intervalRef.current) {
        clearInterval(intervalRef.current);
      }
    };
  }, [fetchPorts]);

  // Handle refresh button
  const handleRefresh = () => {
    if (iframeRef.current) {
      iframeRef.current.src = iframeRef.current.src;
    }
  };

  // Handle port refresh
  const handlePortRefresh = () => {
    fetchPorts();
  };

  // Handle open in new tab
  const handleOpenExternal = () => {
    const url = customUrl || selectedPort?.url || defaultUrl;
    if (url) {
      window.open(url, "_blank");
    }
  };

  // Track if user has manually modified the URL (not just editing)
  const [userModifiedUrl, setUserModifiedUrl] = useState(false);

  // Handle port selection (user explicitly selects a different port)
  const handleSelectPort = (port: PortInfo) => {
    setSelectedPort(port);
    setCustomUrl(port.url); // Update the URL bar
    setUserModifiedUrl(false); // Reset since user selected a port
    setShowManualInput(false);
  };

  // Only update customUrl on initial port detection, not on subsequent refreshes
  // This prevents overwriting user's custom URL (like /about)
  useEffect(() => {
    if (selectedPort?.url && !customUrl && !userModifiedUrl) {
      setCustomUrl(selectedPort.url);
    }
  }, [selectedPort?.url, customUrl, userModifiedUrl]);

  // Handle URL bar navigation
  const handleUrlSubmit = () => {
    setIsEditingUrl(false);
    if (customUrl && iframeRef.current) {
      iframeRef.current.src = customUrl;
    }
  };

  // Handle URL input focus
  const handleUrlFocus = () => {
    setIsEditingUrl(true);
    // Select all text on focus
    setTimeout(() => urlInputRef.current?.select(), 0);
  };

  // Handle manual port entry
  const handleManualPortSubmit = () => {
    const portNum = parseInt(manualPort, 10);
    if (portNum > 0 && portNum <= 65535) {
      // Build URL for manual port
      const existingPort = ports.find((p) => p.port === portNum);
      if (existingPort) {
        setSelectedPort(existingPort);
      } else {
        // Create a manual port entry based on the pattern
        const baseUrl = defaultUrl || "";
        const match = baseUrl.match(/ws-([^.]+)\.(.+)/);
        if (match) {
          const [, wsName, domain] = match;
          const manualUrl =
            portNum === 3000
              ? `http://ws-${wsName}.${domain}`
              : `http://${portNum}-ws-${wsName}.${domain}`;
          setSelectedPort({
            port: portNum,
            url: manualUrl,
            process: "manual",
            state: "unknown",
          });
        }
      }
      setShowManualInput(false);
      setManualPort("");
    }
  };

  const currentUrl = selectedPort?.url || defaultUrl;
  const displayUrl = customUrl || currentUrl;

  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Preview Toolbar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center gap-1 px-2">
        {/* Port Selector Dropdown */}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="sm"
              className="h-6 px-2 text-gray-400 hover:text-white gap-1"
            >
              <Radio className="h-3 w-3" />
              <span className="text-xs">
                {selectedPort ? `Port ${selectedPort.port}` : "Select Port"}
              </span>
              <ChevronDown className="h-3 w-3" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent
            align="start"
            className="bg-[#252526] border-[#3c3c3c] min-w-[200px]"
          >
            {/* Available Ports Info */}
            <div className="px-2 py-1.5 border-b border-[#3c3c3c]">
              <p className="text-[10px] text-gray-500">
                Supported ports: 3000, 4000, 5000, 5173, 8000, 8080
              </p>
            </div>
            {isLoading && ports.length === 0 ? (
              <div className="px-2 py-3 text-center">
                <Loader2 className="h-4 w-4 animate-spin mx-auto text-gray-400" />
                <p className="text-xs text-gray-500 mt-1">Detecting ports...</p>
              </div>
            ) : ports.length === 0 ? (
              <div className="px-2 py-3 text-center">
                <AlertCircle className="h-4 w-4 mx-auto text-gray-500" />
                <p className="text-xs text-gray-500 mt-1">No ports detected</p>
                <p className="text-[10px] text-gray-600 mt-0.5">
                  Run your app on a supported port
                </p>
              </div>
            ) : (
              ports.map((port) => (
                <DropdownMenuItem
                  key={port.port}
                  onClick={() => handleSelectPort(port)}
                  className={`text-gray-300 hover:bg-[#3c3c3c] cursor-pointer ${
                    selectedPort?.port === port.port ? "bg-[#3c3c3c]" : ""
                  }`}
                >
                  <div className="flex items-center justify-between w-full">
                    <div className="flex items-center gap-2">
                      <span
                        className={`w-2 h-2 rounded-full ${
                          port.state === "listening"
                            ? "bg-green-500"
                            : "bg-yellow-500"
                        }`}
                      />
                      <span className="font-mono text-xs">:{port.port}</span>
                    </div>
                    <span className="text-xs text-gray-500">{port.process}</span>
                  </div>
                </DropdownMenuItem>
              ))
            )}
            <DropdownMenuSeparator className="bg-[#3c3c3c]" />
            <DropdownMenuItem
              onClick={() => setShowManualInput(true)}
              className="text-gray-300 hover:bg-[#3c3c3c] cursor-pointer"
            >
              <Plus className="h-3 w-3 mr-2" />
              <span className="text-xs">Enter port manually...</span>
            </DropdownMenuItem>
            <DropdownMenuSeparator className="bg-[#3c3c3c]" />
            <DropdownMenuItem
              onClick={handlePortRefresh}
              className="text-gray-300 hover:bg-[#3c3c3c] cursor-pointer"
            >
              <RefreshCw className={`h-3 w-3 mr-2 ${isLoading ? "animate-spin" : ""}`} />
              <span className="text-xs">Refresh ports</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        {/* Manual Port Input */}
        {showManualInput && (
          <div className="flex items-center gap-1">
            <input
              type="number"
              value={manualPort}
              onChange={(e) => setManualPort(e.target.value)}
              placeholder="Port"
              className="w-16 h-6 px-2 text-xs bg-[#3c3c3c] border border-[#4c4c4c] rounded text-gray-300 focus:outline-none focus:border-blue-500"
              onKeyDown={(e) => {
                if (e.key === "Enter") handleManualPortSubmit();
                if (e.key === "Escape") setShowManualInput(false);
              }}
              autoFocus
            />
            <Button
              variant="ghost"
              size="icon"
              className="h-6 w-6 text-gray-400 hover:text-white"
              onClick={handleManualPortSubmit}
            >
              <ExternalLink className="h-3 w-3" />
            </Button>
          </div>
        )}

        {/* Refresh Button */}
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
          onClick={handleRefresh}
          title="Refresh preview"
        >
          <RefreshCw className="h-3 w-3" />
        </Button>

        {/* URL Bar - Editable */}
        <div className="flex-1 flex items-center gap-2 bg-[#3c3c3c] rounded px-2 py-1 mx-1">
          <Globe className="h-3 w-3 text-gray-500 flex-shrink-0" />
          <input
            ref={urlInputRef}
            type="text"
            value={customUrl || currentUrl || ""}
            onChange={(e) => {
              setCustomUrl(e.target.value);
              setUserModifiedUrl(true); // User is typing a custom URL
            }}
            onFocus={handleUrlFocus}
            onBlur={() => setIsEditingUrl(false)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                handleUrlSubmit();
                e.currentTarget.blur();
              }
              if (e.key === "Escape") {
                // Only reset if user wants to cancel
                setCustomUrl(currentUrl || "");
                setUserModifiedUrl(false);
                setIsEditingUrl(false);
                e.currentTarget.blur();
              }
            }}
            placeholder="No preview available"
            className="flex-1 text-xs text-gray-300 bg-transparent border-none outline-none placeholder-gray-500"
          />
        </div>

        {/* Open External Button */}
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6 text-gray-400 hover:text-white"
          onClick={handleOpenExternal}
          disabled={!displayUrl}
          title="Open in new tab"
        >
          <ExternalLink className="h-3 w-3" />
        </Button>
      </div>

      {/* Preview Content */}
      <div className="flex-1 bg-white relative">
        {displayUrl ? (
          <iframe
            ref={iframeRef}
            src={displayUrl}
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
              {error && (
                <p className="text-red-400 text-xs mt-2">{error}</p>
              )}
              <Button
                variant="outline"
                size="sm"
                className="mt-4 text-xs"
                onClick={handlePortRefresh}
              >
                <RefreshCw className={`h-3 w-3 mr-2 ${isLoading ? "animate-spin" : ""}`} />
                Detect Ports
              </Button>
            </div>
          </div>
        )}

        {/* Loading Overlay */}
        {isLoading && ports.length === 0 && !displayUrl && (
          <div className="absolute inset-0 bg-[#1e1e1e]/80 flex items-center justify-center">
            <div className="text-center">
              <Loader2 className="h-8 w-8 animate-spin text-blue-500 mx-auto" />
              <p className="text-gray-400 text-sm mt-2">Detecting ports...</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
