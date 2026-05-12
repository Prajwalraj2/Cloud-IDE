"use client";

// =============================================================================
// React Query Provider
// =============================================================================

/**
 * This file defines a provider for the query client.
 * 
 * The purpose of the query provider is to provide the query client to the app.
 * 
 * - It imports `QueryClient`, `QueryClientProvider` from `@tanstack/react-query` to use the query client.
 * - It imports `useState`, `type ReactNode` from `react` to use the state and the react node.
 * - It exports a function `QueryProvider` to provide the query client to the app.
 */
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

interface QueryProviderProps {
  children: ReactNode;
}

// This provider initializes the query client and provides it to the app
export function QueryProvider({ children }: QueryProviderProps) {
  // Initialize query client
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 60 * 1000, // 1 minute
            refetchOnWindowFocus: false,
            retry: 1,
          },
        },
      })
  );

  // Provide query client to the app
  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  );
}
