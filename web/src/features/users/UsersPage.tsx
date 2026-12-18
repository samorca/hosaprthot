import {
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";

import {
  EmptyState,
} from "@/components/common/EmptyState";

import {
  ErrorState,
} from "@/components/common/ErrorState";

import {
  LoadingState,
} from "@/components/common/LoadingState";

import {
  PageHeader,
} from "@/components/common/PageHeader";

import {
  Badge,
  StatusBadge,
} from "@/components/ui/Badge";

import {
  Button,
} from "@/components/ui/Button";

import {
  Card,
  CardBody,
  CardHeader,
} from "@/components/ui/Card";

import {
  Input,
} from "@/components/ui/Input";

import {
  Select,
} from "@/components/ui/Select";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "@/components/ui/Table";

import {
  usersApi,
} from "@/features/users/api";

import {
  normalizeUserStatus,
  userDisplayName,
  userInitials,
  type User,
} from "@/features/users/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useAuth,
  usePermission,
} from "@/hooks/useAuth";

import {
  formatDateTime,
} from "@/lib/date";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type UserStatusFilter =
  | ""
  | "ACTIVE"
  | "INACTIVE"
  | "SUSPENDED"
  | "INVITED";

export function UsersPage() {
  const {
    user: currentUser,
  } = useAuth();

  /**
   * This controls frontend presentation only.
   *
   * The backend remains authoritative for user-management access.
   */
  const canManageUsers =
    usePermission(
      "staff.manage",
    );

  const [
    selectedPropertyId,
  ] = useState<string | null>(
    getSelectedPropertyId,
  );

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] =
    useState<UserStatusFilter>(
      "",
    );

  const [roleFilter, setRoleFilter] =
    useState("");

  const [
    propertyOnly,
    setPropertyOnly,
  ] = useState(false);

  const loadUsers =
    useAsync<
      Awaited<
        ReturnType<
          typeof usersApi.list
        >
      >,
      readonly [
        number,
        string,
        UserStatusFilter,
        string,
        string | undefined,
      ]
    >(
      (
        signal,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedRole,
        requestedPropertyId,
      ) =>
        usersApi.list(
          {
            page:
              requestedPage,

            pageSize:
              PAGE_SIZE,

            search:
              requestedSearch ||
              undefined,

            status:
              requestedStatus ||
              undefined,

            role:
              requestedRole ||
              undefined,

            propertyId:
              requestedPropertyId,
          },
          signal,
        ),
      {
        keepPreviousData: true,
      },
    );

  const effectivePropertyFilter =
    propertyOnly
      ? selectedPropertyId ??
        undefined
      : undefined;

  const refresh =
    useCallback(() => {
      void loadUsers.execute(
        page,
        search,
        statusFilter,
        roleFilter,
        effectivePropertyFilter,
      );
    }, [
      effectivePropertyFilter,
      loadUsers.execute,
      page,
      roleFilter,
      search,
      statusFilter,
    ]);

  useEffect(() => {
    const timeout =
      window.setTimeout(
        () => {
          void loadUsers.execute(
            page,
            search,
            statusFilter,
            roleFilter,
            effectivePropertyFilter,
          );
        },
        search || roleFilter
          ? 250
          : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    effectivePropertyFilter,
    loadUsers.execute,
    page,
    roleFilter,
    search,
    statusFilter,
  ]);

  const users =
    loadUsers.data?.users ??
    [];

  const meta =
    loadUsers.data?.meta;

  const totalItems =
    meta?.total_items ??
    users.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const activeCount =
    useMemo(
      () =>
        countUserStatus(
          users,
          "ACTIVE",
        ),
      [users],
    );

  const invitedCount =
    useMemo(
      () =>
        countUserStatus(
          users,
          "INVITED",
        ),
      [users],
    );

  const suspendedCount =
    useMemo(
      () =>
        countUserStatus(
          users,
          "SUSPENDED",
        ),
      [users],
    );

  const uniqueRoles =
    useMemo(
      () =>
        Array.from(
          new Set(
            users.flatMap(
              (user) =>
                user.roles ??
                [],
            ),
          ),
        )
          .filter(Boolean)
          .sort(),
      [users],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    roleFilter.trim() !== "" ||
    propertyOnly;

  return (
    <div className="page users-page">
      <PageHeader
        title="Users"
        description="Manage Gold Crown Intl staff accounts, roles, and property access."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "user"
              : "users"}
          </Badge>
        }
        actions={
          <Button
            disabled={
              !canManageUsers
            }
            title={
              canManageUsers
                ? "User invitation will be enabled after the invitation workflow is verified end to end."
                : "Your current frontend session does not expose users.manage."
            }
          >
            Invite user
          </Button>
        }
      />

      <section
        className="page-grid page-grid--4"
        aria-label="User overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <UserMetric
          label="Active on page"
          value={activeCount}
          tone="success"
        />

        <UserMetric
          label="Invited on page"
          value={invitedCount}
          tone="info"
        />

        <UserMetric
          label="Suspended on page"
          value={suspendedCount}
          tone={
            suspendedCount > 0
              ? "danger"
              : "neutral"
          }
        />

        <UserMetric
          label="Roles on page"
          value={
            uniqueRoles.length
          }
          detail={
            uniqueRoles.length > 0
              ? uniqueRoles.join(
                  ", ",
                )
              : "No roles returned"
          }
        />
      </section>

      {!canManageUsers ? (
        <Card
          variant="subtle"
          style={{
            marginBottom:
              "1rem",
          }}
        >
          <CardHeader
            title="Administration access"
            description="Frontend permissions affect presentation only."
          />

          <CardBody>
            <p
              style={{
                margin: 0,
                color:
                  "var(--text-secondary)",
                fontSize:
                  "0.78rem",
              }}
            >
              Your current session does not
              expose the{" "}
              <code>
                users.manage
              </code>{" "}
              permission. The API must still
              independently authorize every user,
              role, and property-access mutation.
            </p>
          </CardBody>
        </Card>
      ) : null}

      <Card>
        <CardHeader
          title="Staff directory"
          description="Passwords, authentication secrets, session credentials, and MFA secrets are never part of this directory."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadUsers.isLoading &&
                users.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="users-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(11rem, 14rem) minmax(11rem, 14rem) auto",
              alignItems: "end",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Name or email"
              value={search}
              onChange={(
                event,
              ) => {
                setPage(1);

                setSearch(
                  event.target.value,
                );
              }}
            />

            <Select
              label="Status"
              value={statusFilter}
              onChange={(
                event,
              ) => {
                setPage(1);

                setStatusFilter(
                  event.target
                    .value as UserStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="ACTIVE">
                Active
              </option>

              <option value="INVITED">
                Invited
              </option>

              <option value="INACTIVE">
                Inactive
              </option>

              <option value="SUSPENDED">
                Suspended
              </option>
            </Select>

            <Input
              label="Role"
              placeholder="Any role"
              value={roleFilter}
              onChange={(
                event,
              ) => {
                setPage(1);

                setRoleFilter(
                  event.target.value,
                );
              }}
            />

            <label
              style={{
                display: "flex",
                alignItems:
                  "center",
                minHeight:
                  "2.5rem",
                gap: "0.45rem",
                color:
                  "var(--text-secondary)",
                fontSize:
                  "0.75rem",
                fontWeight:
                  700,
              }}
            >
              <input
                type="checkbox"
                checked={
                  propertyOnly
                }
                disabled={
                  !selectedPropertyId
                }
                onChange={(
                  event,
                ) => {
                  setPage(1);

                  setPropertyOnly(
                    event.target
                      .checked,
                  );
                }}
              />

              Selected property
            </label>
          </div>

          {loadUsers.isLoading &&
          users.length === 0 ? (
            <LoadingState
              message="Loading users…"
              description="Retrieving the staff directory."
            />
          ) : null}

          {loadUsers.isError ? (
            <ErrorState
              error={
                loadUsers.error
              }
              onRetry={
                loadUsers.retry
              }
            />
          ) : null}

          {loadUsers.isSuccess &&
          users.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching users"
                  : "No users available"
              }
              description={
                hasFilters
                  ? "No staff accounts match the current filters."
                  : "There are no staff accounts available through this API."
              }
              action={
                hasFilters ? (
                  <Button
                    variant="secondary"
                    onClick={() => {
                      setSearch("");
                      setStatusFilter(
                        "",
                      );
                      setRoleFilter(
                        "",
                      );
                      setPropertyOnly(
                        false,
                      );
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {users.length > 0 ? (
            <>
              <UserTable
                users={users}
                currentUserId={
                  currentUser?.id
                }
              />

              <UserPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadUsers.isLoading
                }
                onPrevious={() => {
                  setPage(
                    (current) =>
                      Math.max(
                        1,
                        current - 1,
                      ),
                  );
                }}
                onNext={() => {
                  setPage(
                    (current) =>
                      Math.min(
                        totalPages,
                        current + 1,
                      ),
                  );
                }}
              />
            </>
          ) : null}
        </CardBody>
      </Card>
    </div>
  );
}

interface UserMetricProps {
  label: string;

  value: number;

  detail?: string;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "danger";
}

function UserMetric({
  label,
  value,
  detail,
  tone = "neutral",
}: UserMetricProps) {
  return (
    <Card>
      <CardHeader
        title={label}
      />

      <CardBody>
        <div
          style={{
            fontSize:
              "1.75rem",
            fontWeight: 800,
            letterSpacing:
              "-0.025em",
            color:
              userMetricColor(
                tone,
              ),
          }}
        >
          {value}
        </div>

        {detail ? (
          <div
            style={{
              marginTop:
                "0.25rem",
              overflow:
                "hidden",
              color:
                "var(--text-muted)",
              fontSize:
                "0.68rem",
              textOverflow:
                "ellipsis",
              whiteSpace:
                "nowrap",
            }}
            title={detail}
          >
            {detail}
          </div>
        ) : null}
      </CardBody>
    </Card>
  );
}

function UserTable({
  users,
  currentUserId,
}: {
  users: readonly User[];

  currentUserId?:
    string;
}) {
  return (
    <Table
      caption="Gold Crown Intl staff users"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            User
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell>
            Roles
          </TableHeaderCell>

          <TableHeaderCell>
            Properties
          </TableHeaderCell>

          <TableHeaderCell>
            Last sign in
          </TableHeaderCell>

          <TableHeaderCell>
            Created
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {users.map(
          (user) => {
            const isCurrent =
              user.id ===
              currentUserId;

            return (
              <TableRow
                key={user.id}
              >
                <TableCell>
                  <div
                    style={{
                      display:
                        "flex",
                      alignItems:
                        "center",
                      gap:
                        "0.65rem",
                    }}
                  >
                    <div
                      aria-hidden="true"
                      style={{
                        display:
                          "flex",
                        flex:
                          "0 0 auto",
                        alignItems:
                          "center",
                        justifyContent:
                          "center",
                        width:
                          "2rem",
                        height:
                          "2rem",
                        borderRadius:
                          "9999px",
                        background:
                          "var(--color-brand-950)",
                        color:
                          "var(--color-gold-400)",
                        fontSize:
                          "0.65rem",
                        fontWeight:
                          800,
                      }}
                    >
                      {userInitials(
                        user,
                      )}
                    </div>

                    <div
                      style={{
                        minWidth:
                          0,
                      }}
                    >
                      <div
                        style={{
                          display:
                            "flex",
                          alignItems:
                            "center",
                          gap:
                            "0.4rem",
                          color:
                            "var(--color-gray-900)",
                          fontWeight:
                            750,
                        }}
                      >
                        <span>
                          {userDisplayName(
                            user,
                          )}
                        </span>

                        {isCurrent ? (
                          <Badge
                            variant="info"
                            size="sm"
                          >
                            You
                          </Badge>
                        ) : null}
                      </div>

                      <div
                        style={{
                          marginTop:
                            "0.1rem",
                          color:
                            "var(--text-muted)",
                          fontSize:
                            "0.68rem",
                        }}
                      >
                        {user.email}
                      </div>
                    </div>
                  </div>
                </TableCell>

                <TableCell>
                  <StatusBadge
                    status={
                      user.status
                    }
                  />
                </TableCell>

                <TableCell>
                  <RoleList
                    roles={
                      user.roles
                    }
                  />
                </TableCell>

                <TableCell>
                  <PropertyAccessList
                    user={user}
                  />
                </TableCell>

                <TableCell
                  noWrap
                >
                  {formatDateTime(
                    user.last_login_at,
                  )}
                </TableCell>

                <TableCell
                  noWrap
                >
                  {formatDateTime(
                    user.created_at,
                  )}
                </TableCell>
              </TableRow>
            );
          },
        )}
      </TableBody>
    </Table>
  );
}

function RoleList({
  roles,
}: {
  roles:
    | readonly string[]
    | undefined;
}) {
  if (
    !roles ||
    roles.length === 0
  ) {
    return <>—</>;
  }

  const visible =
    roles.slice(
      0,
      2,
    );

  const remaining =
    roles.length -
    visible.length;

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        flexWrap: "wrap",
        gap: "0.3rem",
      }}
    >
      {visible.map(
        (role) => (
          <Badge
            key={role}
            variant="neutral"
            size="sm"
          >
            {displayRole(
              role,
            )}
          </Badge>
        ),
      )}

      {remaining > 0 ? (
        <Badge
          variant="neutral"
          size="sm"
        >
          +{remaining}
        </Badge>
      ) : null}
    </div>
  );
}

function PropertyAccessList({
  user,
}: {
  user: User;
}) {
  const properties =
    user.properties ??
    [];

  if (
    properties.length === 0
  ) {
    return <>—</>;
  }

  const visible =
    properties.slice(
      0,
      2,
    );

  const remaining =
    properties.length -
    visible.length;

  return (
    <div
      style={{
        display: "flex",
        flexDirection:
          "column",
        gap: "0.2rem",
      }}
    >
      {visible.map(
        (property) => (
          <div
            key={
              property.property_id
            }
            style={{
              fontSize:
                "0.72rem",
            }}
          >
            {property.property_name ||
              property.property_id}

            {property.role ? (
              <span
                style={{
                  color:
                    "var(--text-muted)",
                }}
              >
                {" · "}
                {
                  property.role
                }
              </span>
            ) : null}
          </div>
        ),
      )}

      {remaining > 0 ? (
        <span
          style={{
            color:
              "var(--text-muted)",
            fontSize:
              "0.65rem",
          }}
        >
          +{remaining} more
        </span>
      ) : null}
    </div>
  );
}

interface UserPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function UserPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: UserPaginationProps) {
  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent:
          "space-between",
        flexWrap: "wrap",
        gap: "1rem",
        marginTop: "1rem",
      }}
    >
      <div
        style={{
          color:
            "var(--text-muted)",
          fontSize:
            "0.72rem",
        }}
      >
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div
        style={{
          display: "flex",
          gap: "0.5rem",
        }}
      >
        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page <= 1
          }
          onClick={onPrevious}
        >
          Previous
        </Button>

        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page >= totalPages
          }
          onClick={onNext}
        >
          Next
        </Button>
      </div>
    </div>
  );
}

function countUserStatus(
  users: readonly User[],
  expected: string,
): number {
  return users.filter(
    (user) =>
      normalizeUserStatus(
        user.status,
      ) === expected,
  ).length;
}

function displayRole(
  value: string,
): string {
  const normalized =
    value.trim();

  if (!normalized) {
    return "Unnamed";
  }

  return normalized
    .replace(
      /[\s_.-]+/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /\b\w/g,
      (character) =>
        character.toUpperCase(),
    );
}

function userMetricColor(
  tone:
    UserMetricProps["tone"],
): string {
  switch (tone) {
    case "success":
      return "var(--color-success-700)";

    case "info":
      return "var(--color-info-700)";

    case "danger":
      return "var(--color-danger-700)";

    default:
      return "var(--color-gray-950)";
  }
}
