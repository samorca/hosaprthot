import {
  useContext,
} from "react";

import {
  AuthContext,
} from "@/features/auth/AuthProvider";

import {
  userHasAllPermissions,
  userHasAnyPermission,
  userHasPermission,
  userHasProperty,
  propertyHasPermission,
  type AuthContextValue,
  type Permission,
} from "@/features/auth/types";

import type {
  ID,
} from "@/types/api";
import {
  getSelectedPropertyId,
} from "@/lib/storage";

/**
 * Returns the current Gold Crown International Hotel authentication context.
 *
 * Components using this hook must be rendered underneath AuthProvider.
 */
export function useAuth():
  AuthContextValue {
  const context =
    useContext(AuthContext);

  if (!context) {
    throw new Error(
      "useAuth must be used within AuthProvider.",
    );
  }

  return context;
}

/**
 * Convenience hook for checking one effective permission in the selected
 * property or account-wide scope.
 *
 * This controls presentation only.
 *
 * The Go API remains authoritative for authorization.
 */
export function usePermission(
  permission: Permission,
): boolean {
  const {
    user,
  } = useAuth();
  const selectedPropertyId =
    getSelectedPropertyId();

  return propertyHasPermission(user, selectedPropertyId, permission) ||
    userHasPermission(user, permission);
}

/**
 * Returns true when the current user has at least one supplied permission.
 */
export function useAnyPermission(
  permissions:
    readonly Permission[],
): boolean {
  const {
    user,
  } = useAuth();

  return userHasAnyPermission(
    user,
    permissions,
  );
}

/**
 * Returns true when the current user has every supplied permission.
 */
export function useAllPermissions(
  permissions:
    readonly Permission[],
): boolean {
  const {
    user,
  } = useAuth();

  return userHasAllPermissions(
    user,
    permissions,
  );
}

/**
 * Checks the current frontend session projection for property access.
 *
 * This is useful for UI decisions such as property selectors.
 *
 * It is not an authorization boundary.
 */
export function usePropertyAccess(
  propertyId:
    ID | null | undefined,
): boolean {
  const {
    user,
  } = useAuth();

  if (!propertyId) {
    return false;
  }

  return userHasProperty(
    user,
    propertyId,
  );
}

/**
 * Returns commonly needed authentication state without requiring every
 * component to unpack the entire AuthContextValue.
 */
export function useCurrentUser() {
  const {
    user,
    status,
    isAuthenticated,
  } = useAuth();

  return {
    user,
    status,
    isAuthenticated,
  };
}
