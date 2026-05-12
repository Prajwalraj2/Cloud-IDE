"use client";

// =============================================================================
// Create Workspace Dialog
// =============================================================================

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Loader2, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  createWorkspaceSchema,
  type CreateWorkspaceFormData,
} from "@/lib/validations";
import { useCreateWorkspace } from "@/hooks/use-workspaces";
import { cn } from "@/lib/utils";

const templates = [
  { id: "nodejs", name: "Node.js", icon: "🟢", description: "JavaScript runtime" },
  { id: "python", name: "Python", icon: "🐍", description: "Python 3.10+" },
  { id: "go", name: "Go", icon: "🔵", description: "Go 1.21+" },
  { id: "rust", name: "Rust", icon: "🦀", description: "Rust stable" },
  { id: "java", name: "Java", icon: "☕", description: "Java 17+" },
  { id: "react", name: "React", icon: "⚛️", description: "Vite + React" },
] as const;

export function CreateWorkspaceDialog() {
  const [open, setOpen] = useState(false);
  const [sourceType, setSourceType] = useState<"template" | "github">("template");
  const { mutate: createWorkspace, isPending } = useCreateWorkspace();

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    reset,
    formState: { errors },
  } = useForm<CreateWorkspaceFormData>({
    resolver: zodResolver(createWorkspaceSchema),
    defaultValues: {
      name: "",
      description: "",
      template: "nodejs",
      source_type: "template",
      source_url: "",
      source_branch: "",
    },
  });

  const selectedTemplate = watch("template");

  const onSubmit = (data: CreateWorkspaceFormData) => {
    createWorkspace(
      {
        name: data.name,
        description: data.description || undefined,
        template: data.template,
        source_type: data.source_type,
        source_url: data.source_type === "github" ? data.source_url : undefined,
        source_branch: data.source_branch || undefined,
      },
      {
        onSuccess: () => {
          setOpen(false);
          reset();
        },
      }
    );
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button>
          <Plus className="mr-2 h-4 w-4" />
          New Workspace
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-[600px]">
        <DialogHeader>
          <DialogTitle>Create Workspace</DialogTitle>
          <DialogDescription>
            Create a new development environment. Choose a template or import
            from GitHub.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
          {/* Workspace Name */}
          <div className="space-y-2">
            <Label htmlFor="name">Workspace Name</Label>
            <Input
              id="name"
              placeholder="my-awesome-project"
              disabled={isPending}
              {...register("name")}
            />
            {errors.name && (
              <p className="text-sm text-red-500">{errors.name.message}</p>
            )}
          </div>

          {/* Source Type Tabs */}
          <Tabs
            value={sourceType}
            onValueChange={(v) => {
              setSourceType(v as "template" | "github");
              setValue("source_type", v as "template" | "github");
            }}
          >
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="template">Start from Template</TabsTrigger>
              <TabsTrigger value="github">
                <svg className="mr-2 h-4 w-4" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
                </svg>
                Import from GitHub
              </TabsTrigger>
            </TabsList>

            <TabsContent value="template" className="space-y-4">
              {/* Template Selection */}
              <div className="space-y-2">
                <Label>Select Template</Label>
                <div className="grid grid-cols-3 gap-3">
                  {templates.map((template) => (
                    <button
                      key={template.id}
                      type="button"
                      onClick={() => setValue("template", template.id)}
                      className={cn(
                        "flex flex-col items-center p-4 rounded-lg border-2 transition-colors",
                        selectedTemplate === template.id
                          ? "border-blue-600 bg-blue-50 dark:bg-blue-950"
                          : "border-border hover:border-muted-foreground/50"
                      )}
                    >
                      <span className="text-2xl mb-1">{template.icon}</span>
                      <span className="font-medium text-sm">{template.name}</span>
                      <span className="text-xs text-muted-foreground">
                        {template.description}
                      </span>
                    </button>
                  ))}
                </div>
                {errors.template && (
                  <p className="text-sm text-red-500">{errors.template.message}</p>
                )}
              </div>
            </TabsContent>

            <TabsContent value="github" className="space-y-4">
              {/* GitHub URL */}
              <div className="space-y-2">
                <Label htmlFor="source_url">Repository URL</Label>
                <Input
                  id="source_url"
                  placeholder="https://github.com/username/repo"
                  disabled={isPending}
                  {...register("source_url")}
                />
                {errors.source_url && (
                  <p className="text-sm text-red-500">
                    {errors.source_url.message}
                  </p>
                )}
              </div>

              {/* Branch */}
              <div className="space-y-2">
                <Label htmlFor="source_branch">Branch (optional)</Label>
                <Input
                  id="source_branch"
                  placeholder="main"
                  disabled={isPending}
                  {...register("source_branch")}
                />
              </div>

              {/* Template for GitHub import */}
              <div className="space-y-2">
                <Label>Environment</Label>
                <div className="grid grid-cols-3 gap-3">
                  {templates.map((template) => (
                    <button
                      key={template.id}
                      type="button"
                      onClick={() => setValue("template", template.id)}
                      className={cn(
                        "flex flex-col items-center p-3 rounded-lg border-2 transition-colors",
                        selectedTemplate === template.id
                          ? "border-blue-600 bg-blue-50 dark:bg-blue-950"
                          : "border-border hover:border-muted-foreground/50"
                      )}
                    >
                      <span className="text-xl">{template.icon}</span>
                      <span className="font-medium text-xs">{template.name}</span>
                    </button>
                  ))}
                </div>
              </div>
            </TabsContent>
          </Tabs>

          {/* Description */}
          <div className="space-y-2">
            <Label htmlFor="description">Description (optional)</Label>
            <Textarea
              id="description"
              placeholder="A brief description of your project..."
              disabled={isPending}
              {...register("description")}
            />
            {errors.description && (
              <p className="text-sm text-red-500">{errors.description.message}</p>
            )}
          </div>

          {/* Submit & Cancel Buttons */}
          <div className="flex justify-end gap-3">
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpen(false)}
              disabled={isPending}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Creating...
                </>
              ) : (
                "Create Workspace"
              )}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
