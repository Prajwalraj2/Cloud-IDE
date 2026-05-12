// =============================================================================
// Auth Hooks - React Query hooks for authentication
// =============================================================================

/**
 * This file defines hooks for authentication.
 * 
 * The purpose of the auth hooks is to interact with the authentication API.
 * 
 * - It imports `useMutation`, `useQuery`, `useQueryClient` from `@tanstack/react-query` to use the query client.
 * - It imports `useRouter` from `next/navigation` to use the router.
 * - It imports `useAuthStore` from `@/stores/auth-store` to use the auth store.
 * - It imports `login`, `register`, `getCurrentUser` from `@/lib/api/auth` to use the authentication API.
 * - It imports `setAuthTokens` from `@/lib/api/client` to use the client to set the authentication tokens.
 * - It imports `LoginRequest`, `RegisterRequest` from `@/types` to use the types of the request.
 * - It imports `toast` from `sonner` to use the toast notification.
 * - It exports a constant `authKeys` to define the query keys for the authentication.
 * - It exports a function `useCurrentUser` to get the current user.
 * - It exports a function `useLogin` to login the user.
 * - It exports a function `useRegister` to register the user.
 * - It exports a function `useLogout` to logout the user.
 */

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/stores/auth-store";
import { login, register, getCurrentUser } from "@/lib/api/auth";
import { setAuthTokens } from "@/lib/api/client";
import type { LoginRequest, RegisterRequest } from "@/types";
import { toast } from "sonner";

// Query key
// =============================================================================
// AUTH QUERY KEYS
// =============================================================================
// This constant defines the query keys for the authentication.
// =============================================================================
export const authKeys = {
  user: ["user"] as const,
};


// =============================================================================
// GET CURRENT USER QUERY
// =============================================================================
// This function gets the current user.
// =============================================================================
export function useCurrentUser() {

  // First get the user from the auth store.
  const { setUser } = useAuthStore();

  // Then use the query client to get the current user.
  return useQuery({
    queryKey: authKeys.user,
    queryFn: async () => {
      // Get the current user from the API.
      const user = await getCurrentUser();
      // Set the user in the auth store.
      setUser(user);
      // Return the user.
      return user;
    },
    retry: false,
    // The data will be considered stale after 5 minutes.
    staleTime: 5 * 60 * 1000,
  });
}

// LOGIN MUTATION
// =============================================================================
// This function logs in the user.
// =============================================================================
export function useLogin() {
  // First get the router.
  const router = useRouter();
  // Then get the query client.
  const queryClient = useQueryClient();
  const { setUser } = useAuthStore();

  return useMutation({
    mutationFn: (data: LoginRequest) => login(data),
    onSuccess: (data) => {
      setUser(data.user);
      queryClient.setQueryData(authKeys.user, data.user);
      toast.success("Login successful!");
      router.push("/dashboard");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message || "Login failed. Please try again.";
      toast.error(message);
    },
  });
}

// Register mutation
// =============================================================================
// This function registers the user.
// =============================================================================
export function useRegister() {
  // First get the router.
  const router = useRouter();
  const queryClient = useQueryClient();
  const { setUser } = useAuthStore();

  return useMutation({
    mutationFn: (data: RegisterRequest) => register(data),
    onSuccess: (data) => {
      setUser(data.user);
      queryClient.setQueryData(authKeys.user, data.user);
      toast.success("Registration successful!");
      router.push("/dashboard");
    },
    onError: (error: Error & { response?: { data?: { message?: string } } }) => {
      const message =
        error.response?.data?.message ||
        "Registration failed. Please try again.";
      toast.error(message);
    },
  });
}

// Logout
// =============================================================================
// This function logs out the user.
// =============================================================================
export function useLogout() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { logout } = useAuthStore();

  return useMutation({
    mutationFn: async () => {
      await logout();
    },
    onSuccess: () => {
      queryClient.clear();
      toast.success("Logged out successfully");
      router.push("/login");
    },
  });
}
