import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common account lifecycle states understood by the frontend.
 *
 * The backend users/auth domain remains authoritative.
 */
export type UserStatus =
  | "ACTIVE"
  | "INACTIVE"
  | "SUSPENDED"
  | "INVITED";

/**
 * Property membership projection.
 *
 * This helps administration UI explain where a user has access. It does not
 * grant access by itself.
 */
export interface UserPropertyAccess {
  property_id: ID;

  property_name?: string;

  role?: string;

  permissions?: string[];
}

/**
 * Gold Crown International Hotel administrative user projection.
 *
 * Passwords, password hashes, access-token secrets, refresh-token secrets,
 * MFA secrets, and other credentials must never appear in this model.
 */
export interface User {
  id: ID;

  email: string;

  first_name: string;

  last_name: string;

  status:
    | UserStatus
    | string;

  /**
   * Account/system-wide roles when exposed by the backend.
   */
  roles?: string[];

  /**
   * Effective account/system-wide permissions when exposed by the backend.
   */
  permissions?: string[];

  /**
   * Property-specific access projections.
   */
  properties?:
    UserPropertyAccess[];

  last_login_at?:
    RFC3339Timestamp;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input used when inviting/creating a staff account.
 *
 * Prefer invitation or controlled credential setup rather than exposing
 * administrator-chosen reusable passwords in ordinary frontend flows.
 */
export interface CreateUserInput {
  email: string;

  first_name: string;

  last_name: string;

  roles?: string[];

  property_ids?: ID[];

  send_invitation?: boolean;
}

/**
 * Mutable account profile/lifecycle fields.
 */
export interface UpdateUserInput {
  email?: string;

  first_name?: string;

  last_name?: string;

  status?:
    | UserStatus
    | string;
}

/**
 * Input for replacing or updating account-level role assignments.
 */
export interface UpdateUserRolesInput {
  roles: string[];
}

/**
 * Input for granting property access.
 */
export interface GrantPropertyAccessInput {
  property_id: ID;

  role?: string;
}

/**
 * General user directory filters.
 */
export interface UserFilters {
  search?: string;

  status?: string;

  role?: string;

  property_id?: ID;
}

/**
 * Human-readable staff identity.
 */
export function userDisplayName(
  user:
    | User
    | null
    | undefined,
): string {
  if (!user) {
    return "";
  }

  const name = [
    user.first_name,
    user.last_name,
  ]
    .map(
      (value) =>
        value.trim(),
    )
    .filter(Boolean)
    .join(" ");

  return name ||
    user.email ||
    user.id;
}

export function userInitials(
  user:
    | User
    | null
    | undefined,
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

export function normalizeUserStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function isActiveUser(
  user:
    | User
    | null
    | undefined,
): boolean {
  return (
    normalizeUserStatus(
      user?.status,
    ) === "ACTIVE"
  );
}

/**
 * Frontend presentation helper only.
 *
 * The backend remains the real permission authority.
 */
export function userHasRole(
  user:
    | User
    | null
    | undefined,
  role: string,
): boolean {
  if (!user) {
    return false;
  }

  const normalizedRole =
    role.trim();

  if (!normalizedRole) {
    return false;
  }

  return (
    user.roles?.includes(
      normalizedRole,
    ) ?? false
  );
}

/**
 * Frontend presentation helper only.
 */
export function userHasPermission(
  user:
    | User
    | null
    | undefined,
  permission: string,
): boolean {
  if (!user) {
    return false;
  }

  const normalizedPermission =
    permission.trim();

  if (!normalizedPermission) {
    return false;
  }

  return (
    user.permissions?.includes(
      normalizedPermission,
    ) ?? false
  );
}

/**
 * Returns property access according to the frontend projection.
 *
 * This must never be used as a substitute for backend property authorization.
 */
export function userPropertyAccess(
  user:
    | User
    | null
    | undefined,
  propertyId: ID,
):
  | UserPropertyAccess
  | undefined {
  if (!user) {
    return undefined;
  }

  const normalizedPropertyId =
    propertyId.trim();

  if (!normalizedPropertyId) {
    return undefined;
  }

  return user.properties?.find(
    (property) =>
      property.property_id ===
      normalizedPropertyId,
  );
}

export function normalizeCreateUserInput(
  input: CreateUserInput,
): CreateUserInput {
  const result:
    CreateUserInput = {
    email:
      requiredEmail(
        input.email,
      ),

    first_name:
      requiredString(
        input.first_name,
        "First name",
      ),

    last_name:
      requiredString(
        input.last_name,
        "Last name",
      ),
  };

  if (input.roles) {
    result.roles =
      normalizeStringList(
        input.roles,
      );
  }

  if (input.property_ids) {
    result.property_ids =
      normalizeStringList(
        input.property_ids,
      );
  }

  if (
    input.send_invitation !==
    undefined
  ) {
    result.send_invitation =
      input.send_invitation;
  }

  return result;
}

export function normalizeUpdateUserInput(
  input: UpdateUserInput,
): UpdateUserInput {
  const result:
    UpdateUserInput = {};

  if (
    input.email !== undefined
  ) {
    result.email =
      requiredEmail(
        input.email,
      );
  }

  if (
    input.first_name !==
    undefined
  ) {
    result.first_name =
      requiredString(
        input.first_name,
        "First name",
      );
  }

  if (
    input.last_name !==
    undefined
  ) {
    result.last_name =
      requiredString(
        input.last_name,
        "Last name",
      );
  }

  if (
    input.status !== undefined
  ) {
    result.status =
      normalizeUserStatus(
        input.status,
      );
  }

  return result;
}

export function normalizeUpdateUserRolesInput(
  input: UpdateUserRolesInput,
): UpdateUserRolesInput {
  return {
    roles:
      normalizeStringList(
        input.roles,
      ),
  };
}

export function normalizeGrantPropertyAccessInput(
  input: GrantPropertyAccessInput,
): GrantPropertyAccessInput {
  const result:
    GrantPropertyAccessInput = {
    property_id:
      requiredString(
        input.property_id,
        "Property ID",
      ),
  };

  const role =
    optionalString(
      input.role,
    );

  if (role) {
    result.role =
      role;
  }

  return result;
}

function normalizeEnum(
  value:
    | string
    | null
    | undefined,
): string {
  return (
    value
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    ""
  );
}

function normalizeStringList(
  values: readonly string[],
): string[] {
  return Array.from(
    new Set(
      values
        .map(
          (value) =>
            value.trim(),
        )
        .filter(Boolean),
    ),
  );
}

function requiredEmail(
  value: string,
): string {
  const normalized =
    value
      .trim()
      .toLowerCase();

  if (!normalized) {
    throw new Error(
      "Email address is required.",
    );
  }

  if (
    !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(
      normalized,
    )
  ) {
    throw new Error(
      "Email address is invalid.",
    );
  }

  return normalized;
}

function requiredString(
  value: string,
  label: string,
): string {
  const normalized =
    value.trim();

  if (!normalized) {
    throw new Error(
      `${label} is required.`,
    );
  }

  return normalized;
}

function optionalString(
  value:
    | string
    | undefined,
): string | undefined {
  if (
    value === undefined
  ) {
    return undefined;
  }

  const normalized =
    value.trim();

  return normalized ||
    undefined;
}
