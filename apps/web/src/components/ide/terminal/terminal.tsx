"use client";

// =============================================================================
// Terminal Component
// =============================================================================
// Real terminal using xterm.js connected to WebSocket API
// =============================================================================

import { useEffect, useRef, useState, useCallback } from "react";
import { Terminal as XTerm } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { WebLinksAddon } from "@xterm/addon-web-links";
import { Terminal as TerminalIcon, Plus, Loader2, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { getAuthToken } from "@/lib/auth";
import { cn } from "@/lib/utils";
import "@xterm/xterm/css/xterm.css";

interface TerminalProps {
  workspaceId: string;
}

interface TerminalMessage {
  type: "input" | "output" | "resize" | "ping" | "pong" | "error" | "close";
  data?: {
    data?: string;
    cols?: number;
    rows?: number;
    code?: string;
    message?: string;
  };
}

type ConnectionStatus = "connecting" | "connected" | "disconnected" | "error";

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || "ws://localhost:8081";

export function Terminal({ workspaceId }: TerminalProps) {
  const terminalRef = useRef<HTMLDivElement>(null);
  const xtermRef = useRef<XTerm | null>(null);
  const fitAddonRef = useRef<FitAddon | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const pingIntervalRef = useRef<NodeJS.Timeout | null>(null);
  const isCleaningUpRef = useRef(false);
  const isInitializedRef = useRef(false);

  const [status, setStatus] = useState<ConnectionStatus>("disconnected");
  const [error, setError] = useState<string | null>(null);

  const sendMessage = useCallback((message: TerminalMessage) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message));
    }
  }, []);

  const handleMessage = useCallback((message: TerminalMessage) => {
    switch (message.type) {
      case "output":
        if (message.data?.data && xtermRef.current) {
          xtermRef.current.write(message.data.data);
        }
        break;
      case "error":
        setError(message.data?.message || "Unknown error");
        break;
      case "close":
        if (!isCleaningUpRef.current) {
          wsRef.current?.close();
        }
        break;
      case "pong":
        // Connection is alive
        break;
    }
  }, []);

  const connect = useCallback(() => {
    // Don't connect if cleaning up
    if (isCleaningUpRef.current) return;

    const token = getAuthToken();
    if (!token) {
      setError("Not authenticated");
      setStatus("error");
      return;
    }

    // Close existing connection cleanly
    if (wsRef.current && wsRef.current.readyState !== WebSocket.CLOSED) {
      wsRef.current.close(1000);
      wsRef.current = null;
    }

    setStatus("connecting");
    setError(null);

    const wsUrl = `${WS_URL}/ws/terminal/${workspaceId}?token=${token}`;
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      if (isCleaningUpRef.current) {
        ws.close(1000);
        return;
      }
      
      setStatus("connected");
      setError(null);

      // Send initial resize
      if (xtermRef.current && fitAddonRef.current) {
        const { cols, rows } = xtermRef.current;
        sendMessage({ type: "resize", data: { cols, rows } });
        xtermRef.current.focus();
      }

      // Start ping interval to keep connection alive
      if (pingIntervalRef.current) {
        clearInterval(pingIntervalRef.current);
      }
      pingIntervalRef.current = setInterval(() => {
        if (ws.readyState === WebSocket.OPEN && !isCleaningUpRef.current) {
          sendMessage({ type: "ping" });
        }
      }, 30000);
    };

    ws.onmessage = (event) => {
      if (isCleaningUpRef.current) return;
      try {
        const message: TerminalMessage = JSON.parse(event.data);
        handleMessage(message);
      } catch (err) {
        console.error("Failed to parse message:", err);
      }
    };

    ws.onerror = () => {
      if (isCleaningUpRef.current) return;
      setStatus("error");
      setError("Connection error");
    };

    ws.onclose = (event) => {
      // Clear ping interval
      if (pingIntervalRef.current) {
        clearInterval(pingIntervalRef.current);
        pingIntervalRef.current = null;
      }

      // Don't update state if cleaning up
      if (isCleaningUpRef.current) return;

      setStatus("disconnected");
      
      // Log the close event for debugging
      console.log("WebSocket closed:", { code: event.code, reason: event.reason, wasClean: event.wasClean });

      // Don't auto-reconnect - let user manually reconnect if needed
      // This prevents the reconnect loop while debugging
    };
  }, [workspaceId, sendMessage, handleMessage]);

  // Initialize terminal
  useEffect(() => {
    // Prevent double initialization in StrictMode
    if (isInitializedRef.current || !terminalRef.current) return;
    isInitializedRef.current = true;
    isCleaningUpRef.current = false;

    const xterm = new XTerm({
      theme: {
        background: "#1e1e1e",
        foreground: "#d4d4d4",
        cursor: "#d4d4d4",
        cursorAccent: "#1e1e1e",
        selectionBackground: "#264f78",
        black: "#000000",
        red: "#cd3131",
        green: "#0dbc79",
        yellow: "#e5e510",
        blue: "#2472c8",
        magenta: "#bc3fbc",
        cyan: "#11a8cd",
        white: "#e5e5e5",
        brightBlack: "#666666",
        brightRed: "#f14c4c",
        brightGreen: "#23d18b",
        brightYellow: "#f5f543",
        brightBlue: "#3b8eea",
        brightMagenta: "#d670d6",
        brightCyan: "#29b8db",
        brightWhite: "#ffffff",
      },
      fontFamily: '"Cascadia Code", "Fira Code", Menlo, Monaco, "Courier New", monospace',
      fontSize: 14,
      lineHeight: 1.2,
      cursorBlink: true,
      cursorStyle: "block",
      scrollback: 10000,
      allowProposedApi: true,
    });

    const fitAddon = new FitAddon();
    const webLinksAddon = new WebLinksAddon();

    xterm.loadAddon(fitAddon);
    xterm.loadAddon(webLinksAddon);

    xterm.open(terminalRef.current);
    
    // Delay fit to ensure container is rendered
    setTimeout(() => {
      fitAddon.fit();
      xterm.focus();
    }, 100);

    xtermRef.current = xterm;
    fitAddonRef.current = fitAddon;

    // Handle user input
    xterm.onData((data) => {
      if (!isCleaningUpRef.current) {
        sendMessage({ type: "input", data: { data } });
      }
    });

    // Handle resize with debounce
    let resizeTimeout: NodeJS.Timeout;
    const handleResize = () => {
      clearTimeout(resizeTimeout);
      resizeTimeout = setTimeout(() => {
        if (fitAddonRef.current && xtermRef.current && !isCleaningUpRef.current) {
          fitAddonRef.current.fit();
          const { cols, rows } = xtermRef.current;
          sendMessage({ type: "resize", data: { cols, rows } });
        }
      }, 100);
    };

    // Observe container resize
    const resizeObserver = new ResizeObserver(() => {
      handleResize();
    });
    
    if (terminalRef.current) {
      resizeObserver.observe(terminalRef.current);
    }

    // Connect to WebSocket after a small delay
    setTimeout(() => {
      if (!isCleaningUpRef.current) {
        connect();
      }
    }, 200);

    // Cleanup
    return () => {
      isCleaningUpRef.current = true;
      
      clearTimeout(resizeTimeout);
      resizeObserver.disconnect();
      
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
        reconnectTimeoutRef.current = null;
      }
      
      if (pingIntervalRef.current) {
        clearInterval(pingIntervalRef.current);
        pingIntervalRef.current = null;
      }
      
      if (wsRef.current) {
        wsRef.current.close(1000);
        wsRef.current = null;
      }
      
      xterm.dispose();
      xtermRef.current = null;
      fitAddonRef.current = null;
      
      // Reset for potential remount
      isInitializedRef.current = false;
    };
  }, [connect, sendMessage]);

  const handleReconnect = () => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
    }
    connect();
  };

  const getStatusColor = () => {
    switch (status) {
      case "connected":
        return "text-green-400";
      case "connecting":
        return "text-yellow-400";
      case "error":
        return "text-red-400";
      default:
        return "text-gray-400";
    }
  };

  const getStatusText = () => {
    switch (status) {
      case "connected":
        return "Connected";
      case "connecting":
        return "Connecting...";
      case "error":
        return error || "Error";
      default:
        return "Disconnected";
    }
  };

  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Terminal Tab Bar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center justify-between px-2">
        <div className="flex items-center gap-1">
          <div className="flex items-center gap-2 px-3 py-1 bg-[#1e1e1e] rounded-t text-gray-300">
            <TerminalIcon className="h-3 w-3" />
            <span className="text-xs">bash</span>
          </div>
        </div>
        
        <div className="flex items-center gap-2">
          {/* Status indicator */}
          <span className={cn("text-xs flex items-center gap-1", getStatusColor())}>
            {status === "connecting" && (
              <Loader2 className="h-3 w-3 animate-spin" />
            )}
            {getStatusText()}
          </span>
          
          {/* Reconnect button */}
          {(status === "disconnected" || status === "error") && (
            <Button
              variant="ghost"
              size="icon"
              className="h-6 w-6 text-gray-400 hover:text-white"
              onClick={handleReconnect}
            >
              <RefreshCw className="h-3 w-3" />
            </Button>
          )}
          
          {/* New terminal button (placeholder) */}
          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 text-gray-400 hover:text-white"
            disabled
          >
            <Plus className="h-3 w-3" />
          </Button>
        </div>
      </div>

      {/* Terminal Content */}
      <div className="flex-1 overflow-hidden p-1 min-h-0">
        <div
          ref={terminalRef}
          className="h-full w-full min-h-[120px] outline-none cursor-text"
          tabIndex={0}
          role="presentation"
          onMouseDown={(e) => {
            e.preventDefault();
            xtermRef.current?.focus();
          }}
          style={{ backgroundColor: "#1e1e1e" }}
        />
      </div>
    </div>
  );
}
