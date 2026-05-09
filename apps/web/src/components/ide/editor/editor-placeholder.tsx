"use client";

// =============================================================================
// Editor Placeholder Component
// =============================================================================
// Temporary placeholder for Monaco editor
// Will be replaced with actual editor in Phase 3
// =============================================================================

import { useState, useEffect } from "react";
import { Code2, FileCode, FileJson, FileText, File, X, Loader2 } from "lucide-react";
import { readFile, type FileContent } from "@/lib/api/files";

interface EditorPlaceholderProps {
  selectedFile?: string;
  selectedFileName?: string;
}

export function EditorPlaceholder({
  selectedFile,
  selectedFileName,
}: EditorPlaceholderProps) {
  const [fileContent, setFileContent] = useState<FileContent | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!selectedFile) {
      setFileContent(null);
      return;
    }

    const loadFile = async () => {
      setLoading(true);
      setError(null);
      try {
        const workspaceId = selectedFile.split("/")[0] || "";
        const pathMatch = window.location.pathname.match(/\/workspace\/([^/]+)/);
        const wsId = pathMatch?.[1] || "";
        
        const content = await readFile(wsId, selectedFile);
        setFileContent(content);
      } catch (err) {
        setError((err as Error).message);
      } finally {
        setLoading(false);
      }
    };

    loadFile();
  }, [selectedFile]);

  const getFileIcon = (fileName?: string) => {
    if (!fileName) return <FileCode className="h-4 w-4 text-gray-400" />;
    
    const ext = fileName.split(".").pop()?.toLowerCase();
    switch (ext) {
      case "js":
      case "jsx":
        return <FileCode className="h-4 w-4 text-yellow-400" />;
      case "ts":
      case "tsx":
        return <FileCode className="h-4 w-4 text-blue-400" />;
      case "json":
        return <FileJson className="h-4 w-4 text-yellow-300" />;
      case "md":
        return <FileText className="h-4 w-4 text-blue-300" />;
      default:
        return <File className="h-4 w-4 text-gray-400" />;
    }
  };

  if (!selectedFile) {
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

  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Tab Bar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center px-2">
        <div className="flex items-center gap-2 px-3 py-1 bg-[#1e1e1e] border-t-2 border-[#007acc] rounded-t">
          {getFileIcon(selectedFileName)}
          <span className="text-sm text-gray-300">{selectedFileName}</span>
          <X className="h-3 w-3 text-gray-500 hover:text-white cursor-pointer ml-1" />
        </div>
      </div>

      {/* File Content */}
      <div className="flex-1 overflow-auto">
        {loading ? (
          <div className="flex items-center justify-center h-full">
            <Loader2 className="h-6 w-6 text-gray-500 animate-spin" />
          </div>
        ) : error ? (
          <div className="flex items-center justify-center h-full">
            <p className="text-red-400 text-sm">{error}</p>
          </div>
        ) : fileContent ? (
          <div className="p-4 font-mono text-sm">
            <pre className="text-gray-300 whitespace-pre-wrap">
              {fileContent.content.split("\n").map((line, i) => (
                <div key={i} className="flex">
                  <span className="w-12 text-right pr-4 text-gray-600 select-none">
                    {i + 1}
                  </span>
                  <span>{line || " "}</span>
                </div>
              ))}
            </pre>
          </div>
        ) : null}
      </div>
    </div>
  );
}
