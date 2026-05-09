"use client";

// =============================================================================
// Monaco Code Editor Component
// =============================================================================
// Full-featured code editor using Monaco (VS Code's editor)
// =============================================================================

import { useState, useEffect, useRef, useCallback } from "react";
import Editor, { OnMount, OnChange } from "@monaco-editor/react";
import type { editor } from "monaco-editor";
import {
  X,
  Save,
  Loader2,
  FileCode,
  FileJson,
  FileText,
  File,
  Circle,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { readFile, writeFile, type FileContent } from "@/lib/api/files";
import { cn } from "@/lib/utils";

interface OpenFile {
  path: string;
  name: string;
  content: string;
  originalContent: string;
  language: string;
  isModified: boolean;
}

interface CodeEditorProps {
  workspaceId: string;
  selectedFile?: string;
  selectedFileName?: string;
  onFileClose?: (path: string) => void;
}

const getLanguageFromFileName = (fileName: string): string => {
  const ext = fileName.split(".").pop()?.toLowerCase();
  const languageMap: Record<string, string> = {
    js: "javascript",
    jsx: "javascript",
    ts: "typescript",
    tsx: "typescript",
    json: "json",
    md: "markdown",
    html: "html",
    css: "css",
    scss: "scss",
    less: "less",
    py: "python",
    go: "go",
    rs: "rust",
    java: "java",
    c: "c",
    cpp: "cpp",
    h: "c",
    hpp: "cpp",
    rb: "ruby",
    php: "php",
    yml: "yaml",
    yaml: "yaml",
    xml: "xml",
    sql: "sql",
    sh: "shell",
    bash: "shell",
    dockerfile: "dockerfile",
    gitignore: "plaintext",
    env: "plaintext",
    txt: "plaintext",
  };
  return languageMap[ext || ""] || "plaintext";
};

const getFileIcon = (fileName: string) => {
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
    case "py":
      return <FileCode className="h-4 w-4 text-green-400" />;
    case "go":
      return <FileCode className="h-4 w-4 text-cyan-400" />;
    default:
      return <File className="h-4 w-4 text-gray-400" />;
  }
};

export function CodeEditor({
  workspaceId,
  selectedFile,
  selectedFileName,
  onFileClose,
}: CodeEditorProps) {
  const [openFiles, setOpenFiles] = useState<OpenFile[]>([]);
  const [activeFile, setActiveFile] = useState<string | undefined>();
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const editorRef = useRef<editor.IStandaloneCodeEditor | null>(null);
  const activeFileRef = useRef<string | undefined>(undefined);
  const loadedFilesRef = useRef<Set<string>>(new Set());

  // Keep activeFileRef in sync
  useEffect(() => {
    activeFileRef.current = activeFile;
  }, [activeFile]);

  // Load file when selected
  useEffect(() => {
    if (!selectedFile || !selectedFileName) return;

    // Check if file is already open using ref to avoid dependency on openFiles
    if (loadedFilesRef.current.has(selectedFile)) {
      setActiveFile(selectedFile);
      return;
    }

    // Load new file
    const loadFile = async () => {
      // Double-check to prevent race conditions
      if (loadedFilesRef.current.has(selectedFile)) {
        setActiveFile(selectedFile);
        return;
      }

      setLoading(true);
      setError(null);
      try {
        const content = await readFile(workspaceId, selectedFile);
        const newFile: OpenFile = {
          path: selectedFile,
          name: selectedFileName,
          content: content.content,
          originalContent: content.content,
          language: getLanguageFromFileName(selectedFileName),
          isModified: false,
        };
        
        loadedFilesRef.current.add(selectedFile);
        setOpenFiles((prev) => {
          // Check again to prevent duplicates
          if (prev.some(f => f.path === selectedFile)) {
            return prev;
          }
          return [...prev, newFile];
        });
        setActiveFile(selectedFile);
      } catch (err) {
        setError((err as Error).message);
      } finally {
        setLoading(false);
      }
    };

    loadFile();
  }, [selectedFile, selectedFileName, workspaceId]);

  const handleEditorMount: OnMount = (editor) => {
    editorRef.current = editor;
  };

  const handleEditorChange: OnChange = useCallback(
    (value: string | undefined) => {
      const currentActiveFile = activeFileRef.current;
      if (!currentActiveFile || value === undefined) return;

      setOpenFiles((prev) =>
        prev.map((f) => {
          if (f.path === currentActiveFile) {
            return {
              ...f,
              content: value,
              isModified: value !== f.originalContent,
            };
          }
          return f;
        })
      );
    },
    []
  );

  const handleSave = useCallback(async () => {
    const currentActiveFile = activeFileRef.current;
    if (!currentActiveFile) return;

    // Get the current file from state
    const fileToSave = openFiles.find((f) => f.path === currentActiveFile);
    if (!fileToSave || !fileToSave.isModified) return;

    setSaving(true);
    try {
      await writeFile(workspaceId, fileToSave.path, fileToSave.content);
      setOpenFiles((prev) =>
        prev.map((f) => {
          if (f.path === currentActiveFile) {
            return {
              ...f,
              originalContent: f.content,
              isModified: false,
            };
          }
          return f;
        })
      );
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  }, [workspaceId, openFiles]);

  const handleCloseFile = (path: string, e?: React.MouseEvent) => {
    e?.stopPropagation();
    
    // Remove from loaded files ref
    loadedFilesRef.current.delete(path);
    
    const fileIndex = openFiles.findIndex((f) => f.path === path);
    const newFiles = openFiles.filter((f) => f.path !== path);
    setOpenFiles(newFiles);

    if (activeFile === path) {
      // Set active to adjacent file or undefined
      if (newFiles.length > 0) {
        const newIndex = Math.min(fileIndex, newFiles.length - 1);
        setActiveFile(newFiles[newIndex].path);
      } else {
        setActiveFile(undefined);
      }
    }

    onFileClose?.(path);
  };

  const currentFile = openFiles.find((f) => f.path === activeFile);

  // Keyboard shortcut for save
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === "s") {
        e.preventDefault();
        handleSave();
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [activeFile, openFiles]);

  // Welcome screen when no files are open
  if (openFiles.length === 0 && !loading) {
    return (
      <div className="h-full flex flex-col bg-[#1e1e1e]">
        <div className="h-9 bg-[#252526] border-b border-[#3c3c3c]" />
        <div className="flex-1 flex items-center justify-center">
          <div className="text-center">
            <FileCode className="h-16 w-16 text-gray-600 mx-auto mb-4" />
            <h2 className="text-xl font-semibold text-gray-400 mb-2">
              DevOpsee IDE
            </h2>
            <p className="text-gray-500 text-sm max-w-md">
              Select a file from the explorer to start editing
            </p>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="h-full flex flex-col bg-[#1e1e1e]">
      {/* Tab Bar */}
      <div className="h-9 bg-[#252526] border-b border-[#3c3c3c] flex items-center overflow-x-auto">
        {openFiles.map((file) => (
          <div
            key={file.path}
            className={cn(
              "flex items-center gap-2 px-3 py-1 cursor-pointer border-r border-[#3c3c3c] min-w-0",
              activeFile === file.path
                ? "bg-[#1e1e1e] border-t-2 border-t-[#007acc]"
                : "bg-[#2d2d2d] hover:bg-[#2a2d2e]"
            )}
            onClick={() => setActiveFile(file.path)}
          >
            {file.isModified ? (
              <Circle className="h-2 w-2 fill-current text-white" />
            ) : (
              getFileIcon(file.name)
            )}
            <span className="text-sm text-gray-300 truncate max-w-[120px]">
              {file.name}
            </span>
            <X
              className="h-3 w-3 text-gray-500 hover:text-white cursor-pointer flex-shrink-0"
              onClick={(e) => handleCloseFile(file.path, e)}
            />
          </div>
        ))}

        {/* Save Button */}
        {currentFile?.isModified && (
          <Button
            variant="ghost"
            size="sm"
            className="ml-auto mr-2 h-6 text-xs text-gray-400 hover:text-white"
            onClick={handleSave}
            disabled={saving}
          >
            {saving ? (
              <Loader2 className="h-3 w-3 animate-spin mr-1" />
            ) : (
              <Save className="h-3 w-3 mr-1" />
            )}
            Save
          </Button>
        )}
      </div>

      {/* Editor */}
      <div className="flex-1 overflow-hidden">
        {loading ? (
          <div className="flex items-center justify-center h-full">
            <Loader2 className="h-6 w-6 text-gray-500 animate-spin" />
          </div>
        ) : error ? (
          <div className="flex items-center justify-center h-full">
            <p className="text-red-400 text-sm">{error}</p>
          </div>
        ) : currentFile ? (
          <Editor
            height="100%"
            language={currentFile.language}
            value={currentFile.content}
            theme="vs-dark"
            onChange={handleEditorChange}
            onMount={handleEditorMount}
            options={{
              minimap: { enabled: true },
              fontSize: 14,
              lineNumbers: "on",
              wordWrap: "on",
              automaticLayout: true,
              scrollBeyondLastLine: false,
              tabSize: 2,
              insertSpaces: true,
              formatOnPaste: true,
              formatOnType: true,
              renderWhitespace: "selection",
              cursorBlinking: "smooth",
              cursorSmoothCaretAnimation: "on",
              smoothScrolling: true,
              padding: { top: 10 },
            }}
          />
        ) : null}
      </div>
    </div>
  );
}
