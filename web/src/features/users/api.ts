import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreateUserInput,
  normalizeGrantPropertyAccessInput,
  normalizeUpdateUserInput,
  normalizeUpdateUserRolesInput,
  normalizeUserStatus,
  type CreateUserInput,
  type GrantPropertyAccessInput,
  type UpdateUserInput,
  type UpdateUserRolesInput,
  type User,
} from "@/features/users/types";

export interface ListUsersQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  role?: string;

  propertyId?: ID;
}

export interface UserListResult {
  users: User[];

  meta: PageMeta;
}

/**
 * Lists administrative/staff users visible to the caller.
 *
 * The backend must enforce the appropriate user-management permission.
 */
export async function listUsers(
  query: ListUsersQuery = {},
  signal?: AbortSignal,
): Promise<UserListResult> {
  const result =
    await apiClient.getWithMeta<
      User[],
      PageMeta
    >(
      usersPath(),
      {
        signal,

        query:
          userListQuery(
            query,
          ),
      },
    );

  return {
    users:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one user.
 */
export async function getUser(
  userId: ID,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.get<User>(
    userPath(
      userId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates or invites a staff account.
 *
 * This contract intentionally does not accept a reusable administrator-chosen
 * password. Initial credential establishment should use the backend's
 * invitation/account-setup flow where available.
 */
export async function createUser(
  input: CreateUserInput,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.post<
    User,
    CreateUserInput
  >(
    usersPath(),
    normalizeCreateUserInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates general account information.
 *
 * Role and property-access management remain explicit operations below.
 */
export async function updateUser(
  userId: ID,
  input: UpdateUserInput,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.put<
    User,
    UpdateUserInput
  >(
    userPath(
      userId,
    ),
    normalizeUpdateUserInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Replaces/updates account-level role assignments.
 *
 * The backend must prevent callers from granting roles or permissions beyond
 * their own administrative authority.
 */
export async function updateUserRoles(
  userId: ID,
  input: UpdateUserRolesInput,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.put<
    User,
    UpdateUserRolesInput
  >(
    `${userPath(
      userId,
    )}/roles`,
    normalizeUpdateUserRolesInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Grants property access to a user.
 *
 * Browser-side property selection is not authorization. This is an explicit
 * administrative mutation and must be enforced by the backend.
 */
export async function grantPropertyAccess(
  userId: ID,
  input: GrantPropertyAccessInput,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.post<
    User,
    GrantPropertyAccessInput
  >(
    `${userPath(
      userId,
    )}/properties`,
    normalizeGrantPropertyAccessInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Revokes one property membership.
 */
export async function revokePropertyAccess(
  userId: ID,
  propertyId: ID,
  signal?: AbortSignal,
): Promise<User> {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return apiClient.delete<User>(
    `${userPath(
      userId,
    )}/properties/${encodeURIComponent(
      normalizedPropertyId,
    )}`,
    {
      signal,
    },
  );
}

/**
 * Activates an account through an explicit lifecycle operation.
 */
export async function activateUser(
  userId: ID,
  signal?: AbortSignal,
): Promise<User> {
  return emptyUserAction(
    userId,
    "activate",
    signal,
  );
}

/**
 * Suspends an account through an explicit lifecycle operation.
 */
export async function suspendUser(
  userId: ID,
  signal?: AbortSignal,
): Promise<User> {
  return emptyUserAction(
    userId,
    "suspend",
    signal,
  );
}

/**
 * Deactivates an account without assuming the underlying user record should
 * be physically deleted.
 */
export async function deactivateUser(
  userId: ID,
  signal?: AbortSignal,
): Promise<User> {
  return emptyUserAction(
    userId,
    "deactivate",
    signal,
  );
}

/**
 * Deletes a user only when the backend user-domain contract explicitly
 * permits deletion.
 *
 * Staff accounts referenced by audit records should generally be preserved
 * rather than physically removed.
 */
export async function deleteUser(
  userId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    userPath(
      userId,
    ),
    {
      signal,
    },
  );
}

export const usersApi = {
  list:
    listUsers,

  get:
    getUser,

  create:
    createUser,

  update:
    updateUser,

  roles: {
    update:
      updateUserRoles,
  },

  properties: {
    grant:
      grantPropertyAccess,

    revoke:
      revokePropertyAccess,
  },

  activate:
    activateUser,

  suspend:
    suspendUser,

  deactivate:
    deactivateUser,

  delete:
    deleteUser,
} as const;

type UserAction =
  | "activate"
  | "suspend"
  | "deactivate";

function usersPath(): string {
  return "/api/v1/users";
}

function userPath(
  userId: ID,
): string {
  const normalizedUserId =
    requiredId(
      userId,
      "User ID",
    );

  return `${usersPath()}/${encodeURIComponent(
    normalizedUserId,
  )}`;
}

function userActionPath(
  userId: ID,
  action: UserAction,
): string {
  return `${userPath(
    userId,
  )}/${action}`;
}

async function emptyUserAction(
  userId: ID,
  action: UserAction,
  signal?: AbortSignal,
): Promise<User> {
  return apiClient.post<
    User,
    Record<string, never>
  >(
    userActionPath(
      userId,
      action,
    ),
    {},
    {
      signal,
    },
  );
}

function userListQuery(
  query: ListUsersQuery,
): ApiQuery {
  const result:
    ApiQuery = {};

  if (
    query.page !== undefined
  ) {
    result.page =
      query.page;
  }

  if (
    query.pageSize !==
    undefined
  ) {
    result.page_size =
      query.pageSize;
  }

  const search =
    query.search?.trim();

  if (search) {
    result.search =
      search;
  }

  const status =
    normalizeUserStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const role =
    query.role?.trim();

  if (role) {
    result.role =
      role;
  }

  const propertyId =
    query.propertyId?.trim();

  if (propertyId) {
    result.property_id =
      propertyId;
  }

  return result;
}

function requiredId(
  value: ID,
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
