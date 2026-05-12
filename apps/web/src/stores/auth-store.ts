// =============================================================================
// Auth Store - Zustand store for authentication state
// =============================================================================

/**
 * This file defines an auth store for the application using Zustand.
 * 
 * The purpose of the auth store is to manage the authentication state
 * (such as the logged-in user, tokens, etc.) across the application.
 * 
 * - It imports `create` and `persist` from Zustand to create the store.
 * - It imports `User` from the `@/types` file to define the user type.
 * - It imports `getCurrentUser`, `logout` from the `@/lib/api/auth` file to get the current user and logout the user.
 * - It imports `clearAuthTokens`, `getAccessToken` from the `@/lib/api/client` file to clear the authentication tokens and get the access token.
 * - It defines an interface `AuthState` to define the state of the auth store.
 * - It exports the `useAuthStore` hook to use the auth store in the application.
 */


import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { User } from "@/types";
import { getCurrentUser, logout as logoutApi } from "@/lib/api/auth";
import { clearAuthTokens, getAccessToken } from "@/lib/api/client";

// =============================================================================
// AUTH STATE INTERFACE
// =============================================================================
// This interface defines the state of the auth store.
// =============================================================================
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

// =============================================================================
// AUTH STORE
// =============================================================================
// This store is created using Zustand and persisted using the `persist` middleware.
// =============================================================================
export const useAuthStore = create<AuthState>()(

  // Create the store using the `create` function and persist the state using the `persist` middleware.
  persist(
    // Set the default state of the auth store.
    (set, get) => ({
      user: null,
      isAuthenticated: false,
      isLoading: true,
      isInitialized: false,

      // Set the user in the state.
      setUser: (user) => {
        set({
          user,
          isAuthenticated: !!user,
        });
      },

      // Set the loading state in the state.
      setLoading: (loading) => {
        set({ isLoading: loading });
      },

      // Initialize the auth store.
      initialize: async () => {
        const token = getAccessToken();

        // If the token is not found, set the state to the default values.
        if (!token) {
          set({
            user: null,
            isAuthenticated: false,
            isLoading: false,
            isInitialized: true,
          });
          return;
        }

        // Try to get the current user.
        try {
          // Set the loading state to true.
          set({ isLoading: true });
          const user = await getCurrentUser();
          // Set the user in the state.
          set({
            user,
            isAuthenticated: true,
            isLoading: false,
            isInitialized: true,
          });
        } catch (error) {
          // If the user is not found, clear the authentication tokens and set the state to the default values.
          console.error("Failed to initialize auth:", error);
          // Clear the authentication tokens.
          clearAuthTokens();
          // Set the state to the default values.
          set({
            user: null,
            isAuthenticated: false,
            isLoading: false,
            isInitialized: true,
          });
        }
      },

      // Logout the user.
      logout: async () => {
        try {
          // Get the refresh token from the local storage.
          const refreshToken = localStorage.getItem("refresh_token");
          // If the refresh token is found, logout the user.
          if (refreshToken) {
            await logoutApi(refreshToken);
          }
        } catch (error) {
          console.error("Logout error:", error);
        } finally {
          // Clear the authentication tokens and set the state to the default values.
          clearAuthTokens();
          set({
            user: null,
            isAuthenticated: false,
          });
        }
      },

      // Reset the auth store.
      reset: () => {
        // Clear the authentication tokens and set the state to the default values.
        clearAuthTokens();
        set({
          user: null,
          isAuthenticated: false,
          isLoading: false,
        });
      },
    }),
    // Persist the state of the auth store.
    {
      // Set the name of the storage.
      name: "auth-storage",
      // Set the partialize function to only persist the user and isAuthenticated state.
      partialize: (state) => ({
        user: state.user,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);
