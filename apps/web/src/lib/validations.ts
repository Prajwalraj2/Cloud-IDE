// =============================================================================
// Form Validations - Zod schemas
// =============================================================================

import { z } from "zod";

// Login schema
export const loginSchema = z.object({
  email: z.string().email("Please enter a valid email address"),
  password: z.string().min(1, "Password is required"),
});

export type LoginFormData = z.infer<typeof loginSchema>;

// Register schema
export const registerSchema = z
  .object({
    name: z
      .string()
      .min(2, "Name must be at least 2 characters")
      .max(100, "Name must be less than 100 characters"),
    email: z.string().email("Please enter a valid email address"),
    password: z
      .string()
      .min(8, "Password must be at least 8 characters")
      .max(100, "Password must be less than 100 characters"),
    confirmPassword: z.string(),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: "Passwords do not match",
    path: ["confirmPassword"],
  });

export type RegisterFormData = z.infer<typeof registerSchema>;

// Create workspace schema
export const createWorkspaceSchema = z.object({
  name: z
    .string()
    .min(2, "Name must be at least 2 characters")
    .max(50, "Name must be less than 50 characters")
    .regex(
      /^[a-zA-Z0-9-_ ]+$/,
      "Name can only contain letters, numbers, spaces, hyphens and underscores"
    ),
  description: z
    .string()
    .max(500, "Description must be less than 500 characters")
    .optional(),
  template: z.enum(["nodejs", "python", "go", "rust", "java", "react"], {
    message: "Please select a template",
  }),
  source_type: z.enum(["template", "github"]),
  source_url: z.string().url("Please enter a valid URL").optional().or(z.literal("")),
  source_branch: z.string().max(100).optional(),
});

export type CreateWorkspaceFormData = z.infer<typeof createWorkspaceSchema>;
