// =============================================================================
// Auth Helper Functions
// =============================================================================

export function getAuthToken(): string | null {
  if (typeof window !== "undefined") {
    return localStorage.getItem("access_token");
  }
  return null;
}

export function isAuthenticated(): boolean {
  return !!getAuthToken();
}
