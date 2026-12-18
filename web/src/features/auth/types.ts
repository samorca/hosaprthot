import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Authentication initialization lifecycle.
 *
 * initializing:
 *   The application is checking whether an existing authenticated session
 *   exists.
 *
 * authenticated:
 *   The current browser session belongs to an authenticated user.
 *
 * unauthenticated:
 *   No usable authenticated session exists.
 */
export type AuthStatus =
  | "initializing"
  | "authenticated"
  | "unauthenticated";

/**
 * Lightweight property access projection associated with the authenticated
 * user.
 *
 * This information is useful for frontend navigation and property selection.
 * The API must still independently authorize every property-scoped request.
 */
export interface AuthProperty {
  id: ID;

  name: string;

  timezone: string;

  /**
   * Optional human-readable role within this property.
   */
  role?: string;

  /**
   * Effective permissions for this property, resolved by the API from the
   * user's property, organization, and platform memberships.
   */
  permissions?: readonly Permission[];
}

/**
 * Browser-safe authenticated user representation.
 *
 * This should contain only data that the frontend actually needs.
 */
export interface AuthUser {
  id: ID;

  email: string;

  first_name: string;

  last_name: string;

  /**
   * Account-level status returned by the authentication/user API.
   */
  status?: string;

  /**
   * Effective roles, if exposed by the backend.
   */
  roles?: readonly string[];

  /**
   * Effective permissions, if exposed by the backend.
   */
  permissions?: readonly string[];

  /**
   * Properties visible to the current user.
   */
  properties?: readonly AuthProperty[];

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Login payload.
 *
 * Do not persist this object in localStorage/sessionStorage.
 */
export interface LoginInput {
  email: string;

  password: string;
}

export interface StaffPINLoginInput {
  employee_id: string;
  pin: string;
}

/**
 * Successful authentication projection.
 *
 * The frontend intentionally does not require access_token or refresh_token
 * fields in this contract. Authentication credentials should preferably be
 * managed by the browser/server session mechanism rather than application
 * JavaScript storage.
 */
export interface AuthSession {
  user: AuthUser;

  /**
   * Optional server-side session expiry information.
   */
  expires_at?: RFC3339Timestamp;
}

/**
 * Current-session endpoint representation.
 */
export type CurrentSession =
  AuthSession;

/**
 * State exposed by AuthProvider.
 */
export interface AuthState {
  status: AuthStatus;

  session: AuthSession | null;

  user: AuthUser | null;

  isAuthenticated: boolean;
}

/**
 * Operations exposed by AuthProvider.
 */
export interface AuthActions {
  login: (
    input: LoginInput,
  ) => Promise<AuthSession>;

  loginStaffPIN: (input: StaffPINLoginInput) => Promise<AuthSession>;

  logout: () => Promise<void>;

  /**
   * Re-check the current authenticated session.
   *
   * Useful after account/property/permission changes.
   */
  refreshSession: () =>
    Promise<AuthSession | null>;
}

/**
 * Complete AuthProvider context contract.
 */
export type AuthContextValue =
  AuthState &
  AuthActions;

/**
 * Permission string.
 *
 * The backend remains authoritative for permission semantics.
 */
export type Permission =
  string;

/**
 * Reports whether the current user has an effective permission.
 *
 * This should only be used for frontend presentation/navigation decisions.
 * It does not replace server authorization.
 */
export function userHasPermission(
  user: AuthUser | null,
  permission: Permission,
): boolean {
  if (!user) {
    return false;
  }

  const normalized =
    permission.trim();

  if (!normalized) {
    return false;
  }

  return (
    user.permissions?.includes(
      normalized,
    ) ?? false
  );
}

/**
 * Checks permissions within one property workspace.
 */
export function propertyHasPermission(
  user: AuthUser | null,
  propertyId: ID | null | undefined,
  permission: Permission,
): boolean {
  if (!user || !propertyId || !permission.trim()) {
    return false;
  }

  const property = user.properties?.find(
    (item) => item.id === propertyId,
  );
  return property?.permissions?.includes(permission) ?? false;
}

/**
 * Reports whether the user has at least one of the supplied permissions.
 */
export function userHasAnyPermission(
  user: AuthUser | null,
  permissions: readonly Permission[],
): boolean {
  return permissions.some(
    (permission) =>
      userHasPermission(
        user,
        permission,
      ),
  );
}

/**
 * Reports whether the user has every supplied permission.
 */
export function userHasAllPermissions(
  user: AuthUser | null,
  permissions: readonly Permission[],
): boolean {
  return permissions.every(
    (permission) =>
      userHasPermission(
        user,
        permission,
      ),
  );
}

/**
 * Reports whether the current user has access to a property according to the
 * frontend session projection.
 *
 * The backend must still perform authoritative property authorization.
 */
export function userHasProperty(
  user: AuthUser | null,
  propertyId: ID,
): boolean {
  if (!user) {
    return false;
  }

  const normalized =
    propertyId.trim();

  if (!normalized) {
    return false;
  }

  return (
    user.properties?.some(
      (property) =>
        property.id ===
        normalized,
    ) ?? false
  );
}

/**
 * Human-readable name for account/navigation UI.
 */
export function authUserDisplayName(
  user: AuthUser | null,
): string {
  if (!user) {
    return "";
  }

  const name = [
    user.first_name,
    user.last_name,
  ]
    .map((value) =>
      value.trim(),
    )
    .filter(Boolean)
    .join(" ");

  return name || user.email;
}

/**
 * Small initials representation for avatars.
 */
export function authUserInitials(
  user: AuthUser | null,
): string {
  if (!user) {
    return "";
  }

  const first =
    user.first_name
      .trim()
      .charAt(0);

  const last =
    user.last_name
      .trim()
      .charAt(0);

  const initials =
    `${first}${last}`
      .toUpperCase();

  if (initials) {
    return initials;
  }

  return user.email
    .trim()
    .charAt(0)
    .toUpperCase();
}
