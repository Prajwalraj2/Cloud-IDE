// =============================================================================
// Auth API Functions
// =============================================================================

import apiClient, { setAuthTokens, clearAuthTokens } from "./client";
import type {
  ApiResponse,
  AuthResponse,
  LoginRequest,
  RegisterRequest,
  RefreshTokenResponse,
  User,
} from "@/types";

// Login user
export async function login(data: LoginRequest): Promise<AuthResponse> {
  const response = await apiClient.post<ApiResponse<AuthResponse>>(
    "/auth/login",
    data
  );

  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  return response.data.data!;
}

// Register user
export async function register(data: RegisterRequest): Promise<AuthResponse> {
  const response = await apiClient.post<ApiResponse<AuthResponse>>(
    "/auth/register",
    data
  );

  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  return response.data.data!;
}

// Logout user
export async function logout(refreshToken: string): Promise<void> {
  try {
    await apiClient.post("/auth/logout", { refresh_token: refreshToken });
  } finally {
    clearAuthTokens();
  }
}

// Get current user
export async function getCurrentUser(): Promise<User> {
  const response = await apiClient.get<ApiResponse<User>>("/auth/me");
  return response.data.data!;
}

// Refresh token
export async function refreshToken(
  token: string
): Promise<RefreshTokenResponse> {
  const response = await apiClient.post<ApiResponse<RefreshTokenResponse>>(
    "/auth/refresh",
    { refresh_token: token }
  );

  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  return response.data.data!;
}
