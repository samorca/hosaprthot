import {
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";

import {
  useNavigate,
} from "react-router-dom";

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
  MaintenanceActions,
} from "@/features/maintenance/MaintenanceActions";

import {
  MaintenanceIssueModal,
} from "@/features/maintenance/MaintenanceIssueModal";

import {
  maintenanceApi,
} from "@/features/maintenance/api";

import {
  isOpenMaintenanceIssue,
  isResolvedMaintenanceIssue,
  maintenanceAssigneeName,
  maintenanceRoomName,
  normalizeMaintenanceCategory,
  normalizeMaintenancePriority,
  normalizeMaintenanceStatus,
  type MaintenanceIssue,
} from "@/features/maintenance/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useProperty,
} from "@/hooks/useProperty";
import {
  usePermission,
} from "@/hooks/useAuth";

import {
  formatDateTime,
} from "@/lib/date";

const PAGE_SIZE = 20;

type MaintenanceStatusFilter =
  | ""
  | "OPEN"
  | "ASSIGNED"
  | "IN_PROGRESS"
  | "ON_HOLD"
  | "RESOLVED"
  | "CLOSED"
  | "CANCELLED";

type MaintenancePriorityFilter =
  | ""
  | "LOW"
  | "NORMAL"
  | "HIGH"
  | "URGENT";

type MaintenanceCategoryFilter =
  | ""
  | "ELECTRICAL"
  | "PLUMBING"
  | "HVAC"
  | "FURNITURE"
  | "APPLIANCE"
  | "SAFETY"
  | "STRUCTURAL"
  | "IT"
  | "GENERAL"
  | "OTHER";

export function MaintenancePage() {
  const navigate =
    useNavigate();

  const {
    selectedPropertyId,
  } = useProperty();
  const canManageMaintenance =
    usePermission("maintenance.manage");

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] =
    useState<MaintenanceStatusFilter>(
      "",
    );

  const [
    priorityFilter,
    setPriorityFilter,
  ] =
    useState<MaintenancePriorityFilter>(
      "",
    );

  const [
    categoryFilter,
    setCategoryFilter,
  ] =
    useState<MaintenanceCategoryFilter>(
      "",
    );

  const [
    createOpen,
    setCreateOpen,
  ] = useState(false);

  const [
    recentlyChangedIssue,
    setRecentlyChangedIssue,
  ] =
    useState<MaintenanceIssue | null>(
      null,
    );

  const loadIssues =
    useAsync<
      Awaited<
        ReturnType<
          typeof maintenanceApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        MaintenanceStatusFilter,
        MaintenancePriorityFilter,
        MaintenanceCategoryFilter,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedPriority,
        requestedCategory,
      ) =>
        maintenanceApi.list(
          propertyId,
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

            priority:
              requestedPriority ||
              undefined,

            category:
              requestedCategory ||
              undefined,
          },
          signal,
        ),
      {
        keepPreviousData: true,
      },
    );

  const refresh =
    useCallback(() => {
      if (!selectedPropertyId) {
        return;
      }

      void loadIssues.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        priorityFilter,
        categoryFilter,
      );
    }, [
      categoryFilter,
      loadIssues.execute,
      page,
      priorityFilter,
      search,
      selectedPropertyId,
      statusFilter,
    ]);

  useEffect(() => {
    if (!selectedPropertyId) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          void loadIssues.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            priorityFilter,
            categoryFilter,
          );
        },
        search ? 250 : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    categoryFilter,
    loadIssues.execute,
    page,
    priorityFilter,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  /**
   * Property changes invalidate open property-scoped state.
   */
  useEffect(() => {
    setPage(1);

    setCreateOpen(false);

    setRecentlyChangedIssue(
      null,
    );
  }, [selectedPropertyId]);

  /**
   * Success confirmation is transient operational feedback.
   */
  useEffect(() => {
    if (!recentlyChangedIssue) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          setRecentlyChangedIssue(
            null,
          );
        },
        5000,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [recentlyChangedIssue]);

  const issues =
    loadIssues.data?.issues ??
    [];

  const meta =
    loadIssues.data?.meta;

  const totalItems =
    meta?.total_items ??
    issues.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const openCount =
    useMemo(
      () =>
        issues.filter(
          isOpenMaintenanceIssue,
        ).length,
      [issues],
    );

  const urgentCount =
    useMemo(
      () =>
        issues.filter(
          (issue) =>
            isOpenMaintenanceIssue(
              issue,
            ) &&
            normalizeMaintenancePriority(
              issue.priority,
            ) === "URGENT",
        ).length,
      [issues],
    );

  const onHoldCount =
    useMemo(
      () =>
        countStatus(
          issues,
          "ON_HOLD",
        ),
      [issues],
    );

  const resolvedCount =
    useMemo(
      () =>
        issues.filter(
          isResolvedMaintenanceIssue,
        ).length,
      [issues],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    priorityFilter !== "" ||
    categoryFilter !== "";

  const handleIssueChanged =
    useCallback(
      (
        issue:
          MaintenanceIssue,
      ) => {
        setRecentlyChangedIssue(
          issue,
        );

        refresh();
      },
      [refresh],
    );

  if (!selectedPropertyId) {
    return (
      <div className="page maintenance-page">
        <PageHeader
          title="Maintenance"
          description="Track room and property maintenance work."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing maintenance issues."
          action={
            <Button
              variant="secondary"
              onClick={() => {
                navigate(
                  "/properties",
                );
              }}
            >
              Go to properties
            </Button>
          }
        />
      </div>
    );
  }

  return (
    <div className="page maintenance-page">
      <PageHeader
        title="Maintenance"
        description="Track faults, assignment, repair progress, holds, resolution, and closure."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "issue"
              : "issues"}
          </Badge>
        }
        actions={canManageMaintenance ? (
          <Button
            onClick={() => {
              setCreateOpen(
                true,
              );
            }}
          >
            Report issue
          </Button>
        ) : undefined}
      />

      {recentlyChangedIssue ? (
        <IssueSuccess
          issue={
            recentlyChangedIssue
          }
          onDismiss={() => {
            setRecentlyChangedIssue(
              null,
            );
          }}
        />
      ) : null}

      <section
        className="page-grid page-grid--4"
        aria-label="Maintenance overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <MaintenanceMetric
          label="Open on page"
          value={openCount}
          tone={
            openCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <MaintenanceMetric
          label="Urgent"
          value={urgentCount}
          tone={
            urgentCount > 0
              ? "danger"
              : "neutral"
          }
        />

        <MaintenanceMetric
          label="On hold"
          value={onHoldCount}
          tone={
            onHoldCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <MaintenanceMetric
          label="Resolved / closed"
          value={resolvedCount}
          tone="success"
        />
      </section>

      <Card>
        <CardHeader
          title="Maintenance queue"
          description="Maintenance workflow remains independent from room operational state."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadIssues.isLoading &&
                issues.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="maintenance-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) repeat(3, minmax(10rem, 13rem))",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Issue, room, or assignee"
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
                    .value as MaintenanceStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="OPEN">
                Open
              </option>

              <option value="ASSIGNED">
                Assigned
              </option>

              <option value="IN_PROGRESS">
                In progress
              </option>

              <option value="ON_HOLD">
                On hold
              </option>

              <option value="RESOLVED">
                Resolved
              </option>

              <option value="CLOSED">
                Closed
              </option>

              <option value="CANCELLED">
                Cancelled
              </option>
            </Select>

            <Select
              label="Priority"
              value={
                priorityFilter
              }
              onChange={(
                event,
              ) => {
                setPage(1);

                setPriorityFilter(
                  event.target
                    .value as MaintenancePriorityFilter,
                );
              }}
            >
              <option value="">
                All priorities
              </option>

              <option value="URGENT">
                Urgent
              </option>

              <option value="HIGH">
                High
              </option>

              <option value="NORMAL">
                Normal
              </option>

              <option value="LOW">
                Low
              </option>
            </Select>

            <Select
              label="Category"
              value={
                categoryFilter
              }
              onChange={(
                event,
              ) => {
                setPage(1);

                setCategoryFilter(
                  event.target
                    .value as MaintenanceCategoryFilter,
                );
              }}
            >
              <option value="">
                All categories
              </option>

              <option value="ELECTRICAL">
                Electrical
              </option>

              <option value="PLUMBING">
                Plumbing
              </option>

              <option value="HVAC">
                HVAC
              </option>

              <option value="FURNITURE">
                Furniture
              </option>

              <option value="APPLIANCE">
                Appliance
              </option>

              <option value="SAFETY">
                Safety
              </option>

              <option value="STRUCTURAL">
                Structural
              </option>

              <option value="IT">
                IT
              </option>

              <option value="GENERAL">
                General
              </option>

              <option value="OTHER">
                Other
              </option>
            </Select>
          </div>

          {loadIssues.isLoading &&
          issues.length === 0 ? (
            <LoadingState
              message="Loading maintenance…"
              description="Retrieving the current maintenance queue for this property."
            />
          ) : null}

          {loadIssues.isError ? (
            <ErrorState
              error={
                loadIssues.error
              }
              onRetry={
                loadIssues.retry
              }
            />
          ) : null}

          {loadIssues.isSuccess &&
          issues.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching maintenance issues"
                  : "No maintenance issues"
              }
              description={
                hasFilters
                  ? "No maintenance issues match the current filters."
                  : "There are no maintenance issues available for this property."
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
                      setPriorityFilter(
                        "",
                      );
                      setCategoryFilter(
                        "",
                      );
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : canManageMaintenance ? (
                  <Button
                    onClick={() => {
                      setCreateOpen(
                        true,
                      );
                    }}
                  >
                    Report issue
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {issues.length > 0 ? (
            <>
              <MaintenanceTable
                issues={issues}
                onChanged={
                  handleIssueChanged
                }
              />

              <MaintenancePagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadIssues.isLoading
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

      <MaintenanceIssueModal
        open={createOpen}
        onClose={() => {
          setCreateOpen(
            false,
          );
        }}
        onCreated={(
          issue,
        ) => {
          setCreateOpen(
            false,
          );

          handleIssueChanged(
            issue,
          );
        }}
      />
    </div>
  );
}

interface MaintenanceMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "warning"
    | "danger";
}

function MaintenanceMetric({
  label,
  value,
  tone = "neutral",
}: MaintenanceMetricProps) {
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
              metricColor(
                tone,
              ),
          }}
        >
          {value}
        </div>
      </CardBody>
    </Card>
  );
}

function MaintenanceTable({
  issues,
  onChanged,
}: {
  issues:
    readonly MaintenanceIssue[];

  onChanged: (
    issue:
      MaintenanceIssue,
  ) => void;
}) {
  return (
    <Table
      caption="Property maintenance issues"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Issue
          </TableHeaderCell>

          <TableHeaderCell>
            Location
          </TableHeaderCell>

          <TableHeaderCell>
            Category
          </TableHeaderCell>

          <TableHeaderCell>
            Priority
          </TableHeaderCell>

          <TableHeaderCell>
            Assignee
          </TableHeaderCell>

          <TableHeaderCell>
            Scheduled
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
            actions
          >
            Actions
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {issues.map(
          (issue) => (
            <TableRow
              key={issue.id}
            >
              <TableCell>
                <div className="maintenance-page__primary">
                  {issue.title}
                </div>

                {issue.description ? (
                  <div className="maintenance-page__secondary maintenance-page__description">
                    {
                      issue.description
                    }
                  </div>
                ) : null}
              </TableCell>

              <TableCell noWrap>
                {maintenanceRoomName(
                  issue,
                )}
              </TableCell>

              <TableCell>
                {displayEnum(
                  normalizeMaintenanceCategory(
                    issue.category,
                  ),
                )}
              </TableCell>

              <TableCell>
                <MaintenancePriorityBadge
                  priority={
                    issue.priority
                  }
                />
              </TableCell>

              <TableCell>
                {maintenanceAssigneeName(
                  issue,
                )}
              </TableCell>

              <TableCell noWrap>
                {issue.scheduled_for
                  ? formatDateTime(
                      issue.scheduled_for,
                    )
                  : "—"}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    issue.status
                  }
                />
              </TableCell>

              <TableCell
                align="right"
                actions
              >
                <MaintenanceActions
                  issue={issue}
                  compact
                  onChanged={
                    onChanged
                  }
                />
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function MaintenancePriorityBadge({
  priority,
}: {
  priority:
    | string
    | null
    | undefined;
}) {
  const normalized =
    normalizeMaintenancePriority(
      priority,
    );

  switch (normalized) {
    case "URGENT":
      return (
        <Badge
          variant="danger"
          dot
        >
          Urgent
        </Badge>
      );

    case "HIGH":
      return (
        <Badge
          variant="warning"
          dot
        >
          High
        </Badge>
      );

    case "NORMAL":
      return (
        <Badge
          variant="info"
          dot
        >
          Normal
        </Badge>
      );

    case "LOW":
      return (
        <Badge
          variant="neutral"
          dot
        >
          Low
        </Badge>
      );

    default:
      return (
        <Badge variant="neutral">
          Unspecified
        </Badge>
      );
  }
}

function IssueSuccess({
  issue,
  onDismiss,
}: {
  issue:
    MaintenanceIssue;

  onDismiss:
    () => void;
}) {
  return (
    <div
      className="maintenance-page__success"
      role="status"
      aria-live="polite"
    >
      <div>
        <strong>
          Maintenance updated
        </strong>

        <div>
          {issue.title}
          {" · "}
          {displayEnum(
            issue.status,
          )}
        </div>
      </div>

      <button
        type="button"
        aria-label="Dismiss confirmation"
        onClick={
          onDismiss
        }
      >
        ×
      </button>
    </div>
  );
}

interface MaintenancePaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function MaintenancePagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: MaintenancePaginationProps) {
  return (
    <div className="maintenance-page__pagination">
      <div className="maintenance-page__pagination-copy">
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div className="maintenance-page__pagination-actions">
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

function countStatus(
  issues:
    readonly MaintenanceIssue[],
  expected: string,
): number {
  return issues.filter(
    (issue) =>
      normalizeMaintenanceStatus(
        issue.status,
      ) === expected,
  ).length;
}

function metricColor(
  tone:
    MaintenanceMetricProps["tone"],
): string {
  switch (tone) {
    case "success":
      return "var(--color-success-700)";

    case "warning":
      return "var(--color-warning-800)";

    case "danger":
      return "var(--color-danger-700)";

    default:
      return "var(--color-gray-950)";
  }
}

function displayEnum(
  value:
    | string
    | null
    | undefined,
): string {
  if (!value?.trim()) {
    return "—";
  }

  return value
    .trim()
    .replace(
      /[\s_-]+/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /^./,
      (character) =>
        character.toUpperCase(),
    );
}
