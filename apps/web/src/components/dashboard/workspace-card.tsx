"use client";

// =============================================================================
// Workspace Card Component
// =============================================================================

import Link from "next/link";
import {
  Play,
  Square,
  Trash2,
  ExternalLink,
  MoreVertical,
  Loader2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import type { Workspace } from "@/types";
import {
  useStartWorkspace,
  useStopWorkspace,
  useDeleteWorkspace,
} from "@/hooks/use-workspaces";
import { cn } from "@/lib/utils";

// Template icons
const templateIcons: Record<string, string> = {
  nodejs: "🟢",
  python: "🐍",
  go: "🔵",
  rust: "🦀",
  java: "☕",
  react: "⚛️",
};

// Status colors
const statusColors: Record<string, string> = {
  running: "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  stopped: "bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200",
  creating:
    "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200",
  stopping:
    "bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200",
  error: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200",
};

interface WorkspaceCardProps {
  workspace: Workspace;
}

export function WorkspaceCard({ workspace }: WorkspaceCardProps) {
  const { mutate: startWorkspace, isPending: isStarting } = useStartWorkspace();
  const { mutate: stopWorkspace, isPending: isStopping } = useStopWorkspace();
  const { mutate: deleteWorkspace, isPending: isDeleting } =
    useDeleteWorkspace();

  const isLoading = isStarting || isStopping || isDeleting;
  const canStart = workspace.status === "stopped";
  const canStop = workspace.status === "running";
  const canOpen = workspace.status === "running" && workspace.ingress_url;

  const formatDate = (dateString?: string) => {
    if (!dateString) return "Never";
    const date = new Date(dateString);
    return date.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  return (
    <Card className="group hover:shadow-md transition-shadow">

      {/* Card Header - Template icon, Workspace name, Template, Dropdown menu */}
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-2">
            <span className="text-2xl">
              {templateIcons[workspace.template] || "📁"}
            </span>
            <div>
              <CardTitle className="text-base">{workspace.name}</CardTitle>
              <CardDescription className="text-xs capitalize">
                {workspace.template}
              </CardDescription>
            </div>
          </div>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon" className="h-8 w-8">
                <MoreVertical className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {canOpen && (
                <DropdownMenuItem asChild>
                  <a
                    href={workspace.ingress_url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    <ExternalLink className="mr-2 h-4 w-4" />
                    Open in new tab
                  </a>
                </DropdownMenuItem>
              )}
              {canStart && (
                <DropdownMenuItem onClick={() => startWorkspace(workspace.id)}>
                  <Play className="mr-2 h-4 w-4" />
                  Start
                </DropdownMenuItem>
              )}
              {canStop && (
                <DropdownMenuItem onClick={() => stopWorkspace(workspace.id)}>
                  <Square className="mr-2 h-4 w-4" />
                  Stop
                </DropdownMenuItem>
              )}
              <DropdownMenuSeparator />
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <DropdownMenuItem
                    onSelect={(e) => e.preventDefault()}
                    className="text-red-600"
                  >
                    <Trash2 className="mr-2 h-4 w-4" />
                    Delete
                  </DropdownMenuItem>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>Delete workspace?</AlertDialogTitle>
                    <AlertDialogDescription>
                      This action cannot be undone. This will permanently delete
                      the workspace &quot;{workspace.name}&quot; and all its
                      data.
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction
                      onClick={() => deleteWorkspace(workspace.id)}
                      className="bg-red-600 hover:bg-red-700"
                    >
                      Delete
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CardHeader>



      {/* Card Content - Status badge, Updated at, Description, Open IDE button, Start button, Stop button */}
      <CardContent className="space-y-3">
        <div className="flex items-center justify-between">
          <Badge
            variant="secondary"
            className={cn("capitalize", statusColors[workspace.status])}
          >
            {workspace.status}
          </Badge>
          <span className="text-xs text-muted-foreground">
            {formatDate(workspace.updated_at)}
          </span>
        </div>


        {workspace.description && (
          <p className="text-sm text-muted-foreground line-clamp-2">
            {workspace.description}
          </p>
        )}

        <div className="flex gap-2">
          {canOpen ? (
            <Button asChild className="flex-1" size="sm">
              <Link href={`/workspace/${workspace.id}`}>
                <ExternalLink className="mr-2 h-4 w-4" />
                Open IDE
              </Link>
            </Button>
          ) : canStart ? (
            <Button
              className="flex-1"
              size="sm"
              onClick={() => startWorkspace(workspace.id)}
              disabled={isLoading}
            >
              {isStarting ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Play className="mr-2 h-4 w-4" />
              )}
              Start
            </Button>
          ) : (
            <Button className="flex-1" size="sm" disabled variant="secondary">
              {workspace.status === "creating" && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              {workspace.status === "creating"
                ? "Starting..."
                : workspace.status === "stopping"
                  ? "Stopping..."
                  : "Unavailable"}
            </Button>
          )}

          {canStop && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => stopWorkspace(workspace.id)}
              disabled={isLoading}
            >
              {isStopping ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Square className="h-4 w-4" />
              )}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
