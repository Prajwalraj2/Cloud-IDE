"use client";

// =============================================================================
// Workspaces List Page
// =============================================================================

import { useState } from "react";
import { Folder, LayoutGrid, List, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { WorkspaceCard } from "@/components/dashboard/workspace-card";
import { CreateWorkspaceDialog } from "@/components/dashboard/create-workspace-dialog";
import { useWorkspaces } from "@/hooks/use-workspaces";

export default function WorkspacesPage() {
  const [viewMode, setViewMode] = useState<"grid" | "list">("grid");
  const [searchQuery, setSearchQuery] = useState("");
  const { data, isLoading } = useWorkspaces(1, 50);

  // Filter workspaces by search query
  const filteredWorkspaces = data?.workspaces?.filter(
    (w) =>
      w.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      w.template.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Workspaces</h1>
          <p className="text-muted-foreground">
            Manage your development environments
          </p>
        </div>

        {/* New Workspace button */}
        <CreateWorkspaceDialog />
      </div>

      {/* Search and Filters - Search input, Grid and List view buttons */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">


        {/* Search input */}
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search workspaces..."
            className="pl-10"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
          />
        </div>

        {/* Grid and List view buttons */}
        <div className="flex items-center gap-2">
          <Button
            variant={viewMode === "grid" ? "secondary" : "ghost"}
            size="icon"
            onClick={() => setViewMode("grid")}
          >
            <LayoutGrid className="h-4 w-4" />
          </Button>
          <Button
            variant={viewMode === "list" ? "secondary" : "ghost"}
            size="icon"
            onClick={() => setViewMode("list")}
          >
            <List className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* Workspaces Grid/List - Loading skeleton, Workspaces cards, No workspaces found section */}
      {isLoading ? (
        <div
          className={
            viewMode === "grid"
              ? "grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
              : "space-y-4"
          }
        >
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Card key={i}>
              <CardContent className="p-6">
                <div className="flex items-start gap-3">
                  <Skeleton className="h-10 w-10 rounded" />
                  <div className="flex-1 space-y-2">
                    <Skeleton className="h-4 w-32" />
                    <Skeleton className="h-3 w-24" />
                  </div>
                </div>
                <Skeleton className="h-8 w-full mt-4" />
              </CardContent>
            </Card>
          ))}
        </div>
      ) : filteredWorkspaces && filteredWorkspaces.length > 0 ? (
        <div
          className={
            viewMode === "grid"
              ? "grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
              : "space-y-4"
          }
        >
          {filteredWorkspaces.map((workspace) => (
            <WorkspaceCard key={workspace.id} workspace={workspace} />
          ))}
        </div>
      ) : (
        // No workspaces Found 
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-16">
            <Folder className="h-16 w-16 text-muted-foreground mb-4" />
            <h3 className="text-xl font-semibold mb-2">
              {searchQuery ? "No workspaces found" : "No workspaces yet"}
            </h3>
            <p className="text-muted-foreground text-center mb-6 max-w-md">
              {searchQuery
                ? `No workspaces match "${searchQuery}". Try a different search.`
                : "Create your first workspace to start coding in the cloud. Choose from multiple templates or import from GitHub."}
            </p>
            {!searchQuery && <CreateWorkspaceDialog />}
          </CardContent>
        </Card>
      )}

      {/* Stats - Showing 10 of 100 workspaces */}
      {data && data.total > 0 && (
        <p className="text-sm text-muted-foreground text-center">
          Showing {filteredWorkspaces?.length || 0} of {data.total} workspace
          {data.total !== 1 ? "s" : ""}
        </p>
      )}
    </div>
  );
}
