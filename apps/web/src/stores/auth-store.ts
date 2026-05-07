// =============================================================================
// Auth Store - Zustand store for authentication state
// =============================================================================

import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { User } from "@/types";
import { getCurrentUser, logout as logoutApi } from "@/lib/api/auth";
import { clearAuthTokens, getAccessToken } from "@/lib/api/client";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  isInitialized: boolean;

  // Actions
  setUser: (user: User | null) => void;
  setLoading: (loading: boolean) => void;
  initialize: () => Promise<void>;
  logout: () => Promise<void>;
  reset: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      isAuthenticated: false,
      isLoading: true,
      isInitialized: false,

      setUser: (user) => {
        set({
          user,
          isAuthenticated: !!user,
        });
      },

      setLoading: (loading) => {
        set({ isLoading: loading });
      },

      initialize: async () => {
        const token = getAccessToken();

        if (!token) {
          set({
            user: null,
            isAuthenticated: false,
            isLoading: false,
            isInitialized: true,
          });
          return;
        }

        try {
          set({ isLoading: true });
          const user = await getCurrentUser();
          set({
            user,
            isAuthenticated: true,
            isLoading: false,
            isInitialized: true,
          });
        } catch (error) {
          console.error("Failed to initialize auth:", error);
          clearAuthTokens();
          set({
            user: null,
            isAuthenticated: false,
            isLoading: false,
            isInitialized: true,
          });
        }
      },

      logout: async () => {
        try {
          const refreshToken = localStorage.getItem("refresh_token");
          if (refreshToken) {
            await logoutApi(refreshToken);
          }
        } catch (error) {
          console.error("Logout error:", error);
        } finally {
          clearAuthTokens();
          set({
            user: null,
            isAuthenticated: false,
          });
        }
      },

      reset: () => {
        clearAuthTokens();
        set({
          user: null,
          isAuthenticated: false,
          isLoading: false,
        });
      },
    }),
    {
      name: "auth-storage",
      partialize: (state) => ({
        user: state.user,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);
