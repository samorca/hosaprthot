import {
  ApiError,
} from "@/api/errors";

import {
  apiClient,
} from "@/api/client";

import type {
  AuthSession,
  CurrentSession,
  LoginInput,
  StaffPINLoginInput,
} from "@/features/auth/types";

/**
 * Authentication endpoint definitions.
 *
 * Keep these centralized. If the Go auth route registrar exposes different
 * paths, update this object rather than scattering route strings throughout
 * the frontend.
 */
export const authEndpoints = {
  login:
    "/api/v1/auth/login",

  logout:
    "/api/v1/auth/logout",

  session:
    "/api/v1/auth/me",

  refresh:
    "/api/v1/auth/refresh",
} as const;

/**
 * Authenticates a Gold Crown International Hotel user.
 *
 * Authentication credentials are deliberately not persisted by this module.
 * The backend uses HttpOnly cookies, and the shared API client already
 * sends requests with:
 *
 *   credentials: "include"
 */
export async function login(
  input: LoginInput,
  signal?: AbortSignal,
): Promise<AuthSession> {
  const email =
    input.email
      .trim()
      .toLowerCase();

  if (!email) {
    throw new ApiError({
      code: "VALIDATION_FAILED",
      status: 400,
      message:
        "Email address is required.",
    });
  }

  if (!input.password) {
    throw new ApiError({
      code: "VALIDATION_FAILED",
      status: 400,
      message:
        "Password is required.",
    });
  }

  return apiClient.post<
    AuthSession,
    LoginInput
  >(
    authEndpoints.login,
    {
      email,
      password:
        input.password,
    },
    {
      signal,
    },
  );
}

/**
 * Returns the current authenticated browser session.
 *
 * UNAUTHENTICATED is converted to null because "no current session" is a
 * normal application startup condition rather than an exceptional UI state.
 */
export async function getCurrentSession(
  signal?: AbortSignal,
): Promise<CurrentSession | null> {
  try {
    return await apiClient.get<
      CurrentSession
    >(
      authEndpoints.session,
      {
        signal,
      },
    );
  } catch (error) {
    if (
      error instanceof ApiError &&
      error.isUnauthenticated
    ) {
      return null;
    }

    throw error;
  }
}

/**
 * Ends the current authenticated session.
 *
 * The backend remains responsible for invalidating the authoritative session
 * or refresh credential.
 */
export async function logout(
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.post<
    void,
    Record<string, never>
  >(
    authEndpoints.logout,
    {},
    {
      signal,
    },
  );
}

/**
 * Requests session/credential renewal.
 *
 * This is intentionally represented as a server operation. The frontend does
 * not read or persist refresh-token secrets itself.
 */
export async function refreshSession(
  signal?: AbortSignal,
): Promise<AuthSession | null> {
  try {
    await apiClient.post<
      void,
      Record<string, never>
    >(
      authEndpoints.refresh,
      {},
      {
        signal,
      },
    );

    return getCurrentSession(signal);
  } catch (error) {
    if (
      error instanceof ApiError &&
      error.isUnauthenticated
    ) {
      return null;
    }

    throw error;
  }
}

/**
 * Convenience namespace for feature imports.
 */
export interface StaffSession {
  id: string;
  status: string;
  auth_method: string;
  created_at: string;
  ip_address?: string;
  user_agent?: string;
  current: boolean;
}

export const authApi = {
  login,
  loginStaffPIN: (input: StaffPINLoginInput) =>
    apiClient.post<AuthSession, StaffPINLoginInput>("/api/v1/auth/staff-pin/login", input),
  setStaffPIN: (input: { employee_id: string; current_password: string; pin: string }) =>
    apiClient.post<void, typeof input>("/api/v1/auth/staff-pin", input),
  listMySessions: (signal?: AbortSignal) =>
    apiClient.get<StaffSession[]>("/api/v1/auth/sessions", { signal, query: { page_size: 25 } }),
  logout,
  getCurrentSession,
  refreshSession,
} as const;
