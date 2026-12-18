import {
  createContext,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

import {
  ApiError,
  normalizeApiError,
} from "@/api/errors";

import {
  authApi,
} from "@/features/auth/api";

import {
  AUTH_SESSION_EXPIRED_EVENT,
} from "@/features/auth/sessionEvents";

import type {
  AuthContextValue,
  AuthSession,
  AuthStatus,
  LoginInput,
  StaffPINLoginInput,
} from "@/features/auth/types";

import {
  getSelectedPropertyId,
  setSelectedPropertyId,
} from "@/lib/storage";

/**
 * Authentication context consumed through useAuth().
 *
 * The context itself is exported so the hook can remain in:
 *
 *   src/hooks/useAuth.ts
 *
 * Feature/page components should normally import useAuth rather than using
 * useContext directly.
 */
export const AuthContext =
  createContext<AuthContextValue | null>(
    null,
  );

export interface AuthProviderProps {
  children: ReactNode;
}

export function AuthProvider({
  children,
}: AuthProviderProps) {
  const [status, setStatus] =
    useState<AuthStatus>(
      "initializing",
    );

  const [session, setSession] =
    useState<AuthSession | null>(
      null,
    );

  const mountedRef =
    useRef(true);

  const initializationControllerRef =
    useRef<AbortController | null>(
      null,
    );

  const updateSession =
    useCallback(
      (
        nextSession:
          AuthSession | null,
      ) => {
        if (!mountedRef.current) {
          return;
        }

        setSession(nextSession);

        setStatus(
          nextSession
            ? "authenticated"
            : "unauthenticated",
        );

        synchronizeSelectedProperty(
          nextSession,
        );
      },
      [],
    );

  // -----------------------------------------------------------------------
  // Restore session on application startup
  // -----------------------------------------------------------------------

  useEffect(() => {
    mountedRef.current = true;

    const handleSessionExpired =
      () => updateSession(null);

    window.addEventListener(
      AUTH_SESSION_EXPIRED_EVENT,
      handleSessionExpired,
    );

    const controller =
      new AbortController();

    initializationControllerRef.current =
      controller;

    const initialize =
      async () => {
        try {
          const currentSession =
            await authApi.getCurrentSession(
              controller.signal,
            );

          if (
            controller.signal.aborted ||
            !mountedRef.current
          ) {
            return;
          }

          updateSession(
            currentSession,
          );
        } catch (error) {
          if (
            controller.signal.aborted ||
            !mountedRef.current
          ) {
            return;
          }

          const normalized =
            normalizeApiError(
              error,
            );

          if (
            normalized.name ===
            "RequestAbortedError"
          ) {
            return;
          }

          /**
           * A server/network failure is different from a confirmed
           * unauthenticated session.
           *
           * However, ProtectedRoute requires initialization to resolve.
           * We therefore clear the local session projection and allow normal
           * login UI to appear.
           *
           * The login page can subsequently surface connectivity failures
           * from an explicit login attempt.
           */
          updateSession(null);
        }
      };

    void initialize();

    return () => {
      mountedRef.current = false;

      window.removeEventListener(
        AUTH_SESSION_EXPIRED_EVENT,
        handleSessionExpired,
      );

      initializationControllerRef.current
        ?.abort();

      initializationControllerRef.current =
        null;
    };
  }, [updateSession]);

  // -----------------------------------------------------------------------
  // Login
  // -----------------------------------------------------------------------

  const login =
    useCallback(
      async (
        input: LoginInput,
      ): Promise<AuthSession> => {
        const authenticatedSession =
          await authApi.login(input);

        updateSession(
          authenticatedSession,
        );

        return authenticatedSession;
      },
      [updateSession],
    );

  const loginStaffPIN = useCallback(async (input: StaffPINLoginInput): Promise<AuthSession> => {
    const authenticatedSession = await authApi.loginStaffPIN(input);
    updateSession(authenticatedSession);
    return authenticatedSession;
  }, [updateSession]);

  // -----------------------------------------------------------------------
  // Logout
  // -----------------------------------------------------------------------

  const logout =
    useCallback(
      async (): Promise<void> => {
        let logoutError:
          ApiError | null = null;

        try {
          await authApi.logout();
        } catch (error) {
          const normalized =
            normalizeApiError(
              error,
            );

          /**
           * If the server already considers the session unauthenticated,
           * logout has achieved the desired client-visible state.
           */
          if (
            !normalized
              .isUnauthenticated
          ) {
            logoutError =
              normalized;
          }
        } finally {
          updateSession(null);

          // Property selection is harmless UI state, but clearing it avoids
          // carrying one user's last property into another user's session.
          setSelectedPropertyId(
            null,
          );
        }

        if (logoutError) {
          throw logoutError;
        }
      },
      [updateSession],
    );

  // -----------------------------------------------------------------------
  // Refresh current session
  // -----------------------------------------------------------------------

  const refreshSession =
    useCallback(
      async (): Promise<
        AuthSession | null
      > => {
        const refreshed =
          await authApi.refreshSession();

        updateSession(refreshed);

        return refreshed;
      },
      [updateSession],
    );

  const value =
    useMemo<AuthContextValue>(
      () => ({
        status,

        session,

        user:
          session?.user ??
          null,

        isAuthenticated:
          status ===
            "authenticated" &&
          session !== null,

        login,
        loginStaffPIN,

        logout,

        refreshSession,
      }),
      [
        status,
        session,
        login,
        loginStaffPIN,
        logout,
        refreshSession,
      ],
    );

  return (
    <AuthContext.Provider
      value={value}
    >
      {children}
    </AuthContext.Provider>
  );
}

/**
 * Keeps the locally selected property aligned with the user's current
 * frontend property projection.
 *
 * This is convenience/UI state only.
 *
 * It is NOT an authorization mechanism. The backend independently authorizes
 * every property-scoped request.
 */
function synchronizeSelectedProperty(
  session: AuthSession | null,
): void {
  if (!session) {
    setSelectedPropertyId(
      null,
    );

    return;
  }

  const properties =
    session.user.properties ??
    [];

  if (properties.length === 0) {
    setSelectedPropertyId(
      null,
    );

    return;
  }

  const selectedPropertyId =
    getSelectedPropertyId();

  const selectedStillAllowed =
    selectedPropertyId
      ? properties.some(
          (property) =>
            property.id ===
            selectedPropertyId,
        )
      : false;

  if (selectedStillAllowed) {
    return;
  }

  const firstProperty =
    properties[0];

  setSelectedPropertyId(
    firstProperty?.id ??
      null,
  );
}
