// =============================================================================
// Auth Hooks - React Query hooks for authentication
// =============================================================================

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/stores/auth-store";
import { login, register, getCurrentUser } from "@/lib/api/auth";
import { setAuthTokens } from "@/lib/api/client";
import type { LoginRequest, RegisterRequest } from "@/types";
import { toast } from "sonner";

// Query key
export const authKeys = {
  user: ["user"] as const,
};

// Get current user query
export function useCurrentUser() {
  const { setUser } = useAuthStore();

  return useQuery({
    queryKey: authKeys.user,
    queryFn: async () => {
      const user = await getCurrentUser();
      setUser(user);
      return user;
    },
    retry: false,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

// Login mutation
export function useLogin() {
  const router = useRouter();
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
export function useRegister() {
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
