import {
  Navigate,
  Outlet,
  useLocation,
} from "react-router-dom";

import {
  LoadingState,
} from "@/components/common/LoadingState";

import {
  useAuth,
} from "@/hooks/useAuth";

/**
 * Authentication boundary for the Gold Crown International Hotel web application.
 *
 * This protects client-side navigation only.
 *
 * The Go API remains authoritative for authentication and authorization on
 * every protected backend request.
 */
export function ProtectedRoute() {
  const location =
    useLocation();

  const {
    status,
    isAuthenticated,
  } = useAuth();

  // -----------------------------------------------------------------------
  // Session restoration
  // -----------------------------------------------------------------------

  if (
    status === "initializing"
  ) {
    return (
      <div className="protected-route__loading">
        <LoadingState
          message="Opening Gold Crown Intl…"
          description="Checking your current session."
          fullHeight
        />
      </div>
    );
  }

  // -----------------------------------------------------------------------
  // Unauthenticated
  // -----------------------------------------------------------------------

  if (!isAuthenticated) {
    const returnTo =
      `${location.pathname}${location.search}${location.hash}`;

    return (
      <Navigate
        to="/login"
        replace
        state={{
          returnTo,
        }}
      />
    );
  }

  // -----------------------------------------------------------------------
  // Authenticated
  // -----------------------------------------------------------------------

  return <Outlet />;
}
