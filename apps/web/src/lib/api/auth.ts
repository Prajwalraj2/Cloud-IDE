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

  // First make the request to the API with the login data to get the access and refresh tokens
  const response = await apiClient.post<ApiResponse<AuthResponse>>(
    "/auth/login",
    data
  );

  // If the response data is not null, set the access and refresh tokens in the local storage
  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  // Return the response data
  return response.data.data!;
}

// Register user
export async function register(data: RegisterRequest): Promise<AuthResponse> {

  // First make the request to the API with the register data to get the access and refresh tokens
  const response = await apiClient.post<ApiResponse<AuthResponse>>(
    "/auth/register",
    data
  );

  // If the response data is not null, set the access and refresh tokens in the local storage
  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  // Return the response data
  return response.data.data!;
}

// Logout user
export async function logout(refreshToken: string): Promise<void> {
  try {
    // First make the request to the API with the logout data to invalidate the refresh token
    await apiClient.post("/auth/logout", { refresh_token: refreshToken });

    // Clear the access and refresh tokens from the local storage
  } finally {
    clearAuthTokens();
  }
}

// Get current user
export async function getCurrentUser(): Promise<User> {

  // Make the request to the API with the get current user data to get the user data
  const response = await apiClient.get<ApiResponse<User>>("/auth/me");
  return response.data.data!;
}

// Refresh token
export async function refreshToken(
  token: string
): Promise<RefreshTokenResponse> {

  // First make the request to the API with the refresh token data to get the new access and refresh tokens
  const response = await apiClient.post<ApiResponse<RefreshTokenResponse>>(
    "/auth/refresh",
    { refresh_token: token }
  );

  // If the response data is not null, set the access and refresh tokens in the local storage
  if (response.data.data) {
    const { access_token, refresh_token } = response.data.data;
    setAuthTokens(access_token, refresh_token);
  }

  // Return the response data
  return response.data.data!;
}
