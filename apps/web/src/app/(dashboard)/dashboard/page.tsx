"use client";

// =============================================================================
// Dashboard Home Page
// =============================================================================

import Link from "next/link";
import { Plus, Folder, Rocket, Clock } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAuthStore } from "@/stores/auth-store";
import { useWorkspaces } from "@/hooks/use-workspaces";
import { WorkspaceCard } from "@/components/dashboard/workspace-card";
import { Skeleton } from "@/components/ui/skeleton";

export default function DashboardPage() {
  const { user } = useAuthStore();

  // Use the useWorkspaces hook to get the workspaces.
  const { data, isLoading } = useWorkspaces(1, 5);

  // Get the first name of the user.
  const firstName = user?.name?.split(" ")[0] || "there";

  return (
    <div className="space-y-8">
      
      
      {/* Welcome Header - Welcome back, {firstName}! and { + New Workspace button} */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">
            Welcome back, {firstName}!
          </h1>
          <p className="text-muted-foreground">
            Here&apos;s what&apos;s happening with your workspaces.
          </p>
        </div>
        <Link href="/dashboard/workspaces">
          <Button>
            <Plus className="mr-2 h-4 w-4" />
            New Workspace
          </Button>
        </Link>
      </div>

      {/* Stats Cards - Total Workspaces, Running Workspaces, Your Plan */}
      <div className="grid gap-4 md:grid-cols-3">

        {/* Total Workspaces */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              Total Workspaces
            </CardTitle>
            <Folder className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {isLoading ? (
                <Skeleton className="h-8 w-12" />
              ) : (
                data?.total || 0
              )}
            </div>
            <p className="text-xs text-muted-foreground">
              {user?.plan === "free" ? "2 max on free plan" : "Unlimited"}
            </p>
          </CardContent>
        </Card>

        {/* Running Workspaces */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">Running</CardTitle>
            <Rocket className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {isLoading ? (
                <Skeleton className="h-8 w-12" />
              ) : (
                data?.workspaces?.filter((w) => w.status === "running").length ||
                0
              )}
            </div>
            <p className="text-xs text-muted-foreground">Active workspaces</p>
          </CardContent>
        </Card>

              
        {/* Your Plan */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">Your Plan</CardTitle>
            <Clock className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold capitalize">
              {user?.plan || "Free"}
            </div>
            <p className="text-xs text-muted-foreground">
              <Link href="/dashboard/settings" className="hover:underline">
                Upgrade plan
              </Link>
            </p>
          </CardContent>
        </Card>


      </div>

      {/* Recent Workspaces */}
      <div>

        {/* Recent Workspaces Header - Recent Workspaces and View all workspaces button */}
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold">Recent Workspaces</h2>

          {/* View all workspaces button */}
          <Link href="/dashboard/workspaces">
            <Button variant="ghost" size="sm">
              View all
            </Button>
          </Link>
        </div>

        
        {/* Recent Workspaces - Loading skeleton, Recent workspaces cards, No workspaces yet section */}


        {/* Loading skeleton */}
        {isLoading ? (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {[1, 2, 3].map((i) => (
              <Card key={i}>
                <CardContent className="p-6">
                  <Skeleton className="h-4 w-32 mb-2" />
                  <Skeleton className="h-3 w-24 mb-4" />
                  <Skeleton className="h-8 w-full" />
                </CardContent>
              </Card>
            ))}
          </div>
        ) : /* Recent workspaces cards */ data?.workspaces && data.workspaces.length > 0 ? (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {data.workspaces.slice(0, 6).map((workspace) => (
              <WorkspaceCard key={workspace.id} workspace={workspace} />
            ))}
          </div>
        ) : (
          // No workspac yet section
          <Card>
            <CardContent className="flex flex-col items-center justify-center py-12">
              <Folder className="h-12 w-12 text-muted-foreground mb-4" />
              <h3 className="text-lg font-semibold mb-2">No workspaces yet</h3>
              <p className="text-muted-foreground text-center mb-4">
                Create your first workspace to get started coding in the cloud.
              </p>
              <Link href="/dashboard/workspaces">
                <Button>
                  <Plus className="mr-2 h-4 w-4" />
                  Create Workspace
                </Button>
              </Link>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}
