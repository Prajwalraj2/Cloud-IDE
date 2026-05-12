"use client";

// =============================================================================
// Auth Provider - Initializes auth state on app load
// =============================================================================

/**
 * This file defines an AuthProvider component for a Next.js app.
 * 
 * The purpose of the AuthProvider is to ensure the authentication state
 * (such as the logged-in user, tokens, etc.) is properly initialized on app load.
 * 
 * - It imports `useAuthStore` (likely a Zustand or similar store hook) to manage auth state.
 * - On mount, it checks if the authentication store has already been initialized (`isInitialized`).
 * - If not, it calls the `initialize` method of the auth store.
 * - The provider renders its children, making sure that the auth state is ready for use in the rest of the app.
 * 
 * This setup helps centralize authentication logic and ensure auth state is consistent across the app.
 * 
 * The file also follows Next.js/React best practices—using `useEffect` to perform client-side state initialization.
 */



import { useEffect, type ReactNode } from "react";
import { useAuthStore } from "@/stores/auth-store";

interface AuthProviderProps {
  children: ReactNode;
}

// This provider initializes the auth store on mount
export function AuthProvider({ children }: AuthProviderProps) {

  // Initialize auth store
  const { initialize, isInitialized } = useAuthStore();

  // Initialize auth store on mount
  useEffect(() => {
    if (!isInitialized) {
      initialize();
    }
  }, [initialize, isInitialized]);

  return <>{children}</>;
}
