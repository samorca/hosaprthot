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
  HousekeepingActions,
} from "@/features/housekeeping/HousekeepingActions";

import {
  HousekeepingTaskModal,
} from "@/features/housekeeping/HousekeepingTaskModal";

import {
  housekeepingApi,
} from "@/features/housekeeping/api";

import {
  housekeepingAssigneeName,
  housekeepingRoomName,
  isOpenHousekeepingTask,
  normalizeHousekeepingPriority,
  normalizeHousekeepingStatus,
  type HousekeepingTask,
} from "@/features/housekeeping/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useProperty,
} from "@/hooks/useProperty";
import {
  useAuth,
  usePermission,
} from "@/hooks/useAuth";

import {
  formatDateTime,
} from "@/lib/date";

const PAGE_SIZE = 20;

type HousekeepingStatusFilter =
  | ""
  | "PENDING"
  | "ASSIGNED"
  | "IN_PROGRESS"
  | "COMPLETED"
  | "INSPECTION_REQUIRED"
  | "CANCELLED";

type HousekeepingPriorityFilter =
  | ""
  | "LOW"
  | "NORMAL"
  | "HIGH"
  | "URGENT";

export function HousekeepingPage() {
  const navigate =
    useNavigate();

  const {
    selectedPropertyId,
    selectedProperty,
  } = useProperty();
  const { user } = useAuth();
  const isHousekeeper =
    selectedProperty?.role?.toUpperCase() === "HOUSEKEEPER";
  const canManageHousekeeping =
    usePermission("housekeeping.update");

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] =
    useState<HousekeepingStatusFilter>(
      "",
    );

  const [
    priorityFilter,
    setPriorityFilter,
  ] =
    useState<HousekeepingPriorityFilter>(
      "",
    );

  const [
    createOpen,
    setCreateOpen,
  ] = useState(false);

  const [
    recentlyChangedTask,
    setRecentlyChangedTask,
  ] =
    useState<HousekeepingTask | null>(
      null,
    );

  const loadTasks =
    useAsync<
      Awaited<
        ReturnType<
          typeof housekeepingApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        HousekeepingStatusFilter,
        HousekeepingPriorityFilter,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedPriority,
      ) => {
        const query = {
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
        };
        if (isHousekeeper) {
          if (!user) {
            throw new Error("The authenticated user is unavailable.");
          }
          return housekeepingApi.listMine(propertyId, query, signal);
        }
        return housekeepingApi.list(propertyId, query, signal);
      },
      {
        keepPreviousData: true,
      },
    );

  const refresh =
    useCallback(() => {
      if (!selectedPropertyId) {
        return;
      }

      void loadTasks.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        priorityFilter,
      );
    }, [
      loadTasks.execute,
      page,
      priorityFilter,
      search,
      selectedPropertyId,
      statusFilter,
      isHousekeeper,
      user,
    ]);

  useEffect(() => {
    if (!selectedPropertyId) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          void loadTasks.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            priorityFilter,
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
    loadTasks.execute,
    page,
    priorityFilter,
    search,
    selectedPropertyId,
    statusFilter,
    isHousekeeper,
    user,
  ]);

  /**
   * Property changes invalidate open property-specific workflows.
   */
  useEffect(() => {
    setPage(1);

    setCreateOpen(false);

    setRecentlyChangedTask(
      null,
    );
  }, [selectedPropertyId]);

  /**
   * Keep successful task-action feedback visible briefly.
   */
  useEffect(() => {
    if (!recentlyChangedTask) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          setRecentlyChangedTask(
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
  }, [recentlyChangedTask]);

  const tasks =
    loadTasks.data?.tasks ??
    [];

  const meta =
    loadTasks.data?.meta;

  const totalItems =
    meta?.total_items ??
    tasks.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const openCount =
    useMemo(
      () =>
        tasks.filter(
          isOpenHousekeepingTask,
        ).length,
      [tasks],
    );

  const inProgressCount =
    useMemo(
      () =>
        countStatus(
          tasks,
          "IN_PROGRESS",
        ),
      [tasks],
    );

  const inspectionCount =
    useMemo(
      () =>
        countStatus(
          tasks,
          "INSPECTION_REQUIRED",
        ),
      [tasks],
    );

  const urgentCount =
    useMemo(
      () =>
        tasks.filter(
          (task) =>
            normalizeHousekeepingPriority(
              task.priority,
            ) === "URGENT" &&
            isOpenHousekeepingTask(
              task,
            ),
        ).length,
      [tasks],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    priorityFilter !== "";

  const handleTaskChanged =
    useCallback(
      (
        task:
          HousekeepingTask,
      ) => {
        setRecentlyChangedTask(
          task,
        );

        refresh();
      },
      [refresh],
    );

  if (!selectedPropertyId) {
    return (
      <div className="page housekeeping-page">
        <PageHeader
          title="Housekeeping"
          description="Manage room cleaning, preparation, and inspection work."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing housekeeping work."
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
    <div className="page housekeeping-page">
      <PageHeader
        title={isHousekeeper ? "My cleaning tasks" : "Housekeeping"}
        description={isHousekeeper
          ? "View and update housekeeping tasks assigned to you."
          : "Coordinate cleaning, room preparation, assignment, completion, and inspection workflows."}
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "task"
              : "tasks"}
          </Badge>
        }
        actions={canManageHousekeeping && !isHousekeeper ? (
          <Button
            onClick={() => {
              setCreateOpen(
                true,
              );
            }}
          >
            New task
          </Button>
        ) : undefined}
      />

      {recentlyChangedTask ? (
        <TaskSuccess
          task={
            recentlyChangedTask
          }
          onDismiss={() => {
            setRecentlyChangedTask(
              null,
            );
          }}
        />
      ) : null}

      <section
        className="page-grid page-grid--4"
        aria-label="Housekeeping overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <HousekeepingMetric
          label="Open on page"
          value={openCount}
          tone={
            openCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <HousekeepingMetric
          label="In progress"
          value={
            inProgressCount
          }
          tone="info"
        />

        <HousekeepingMetric
          label="Needs inspection"
          value={
            inspectionCount
          }
          tone={
            inspectionCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <HousekeepingMetric
          label="Urgent"
          value={urgentCount}
          tone={
            urgentCount > 0
              ? "danger"
              : "neutral"
          }
        />
      </section>

      <Card>
        <CardHeader
          title="Housekeeping work"
          description="Housekeeping task state remains separate from physical room state."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadTasks.isLoading &&
                tasks.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="housekeeping-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(12rem, 15rem) minmax(11rem, 14rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Room, assignee, or task"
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
                    .value as HousekeepingStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="PENDING">
                Pending
              </option>

              <option value="ASSIGNED">
                Assigned
              </option>

              <option value="IN_PROGRESS">
                In progress
              </option>

              <option value="INSPECTION_REQUIRED">
                Inspection required
              </option>

              <option value="COMPLETED">
                Completed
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
                    .value as HousekeepingPriorityFilter,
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
          </div>

          {loadTasks.isLoading &&
          tasks.length === 0 ? (
            <LoadingState
              message="Loading housekeeping…"
              description="Retrieving current housekeeping work for this property."
            />
          ) : null}

          {loadTasks.isError ? (
            <ErrorState
              error={
                loadTasks.error
              }
              onRetry={
                loadTasks.retry
              }
            />
          ) : null}

          {loadTasks.isSuccess &&
          tasks.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching housekeeping tasks"
                  : "Housekeeping is clear"
              }
              description={
                hasFilters
                  ? "No housekeeping tasks match the current filters."
                  : "There are no housekeeping tasks requiring display for this property."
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
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : canManageHousekeeping && !isHousekeeper ? (
                  <Button
                    onClick={() => {
                      setCreateOpen(
                        true,
                      );
                    }}
                  >
                    New task
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {tasks.length > 0 ? (
            <>
              <HousekeepingTable
                tasks={tasks}
                onChanged={
                  handleTaskChanged
                }
              />

              <HousekeepingPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadTasks.isLoading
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

      <HousekeepingTaskModal
        open={createOpen}
        onClose={() => {
          setCreateOpen(
            false,
          );
        }}
        onCreated={(
          task,
        ) => {
          setCreateOpen(
            false,
          );

          handleTaskChanged(
            task,
          );
        }}
      />
    </div>
  );
}

interface HousekeepingMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "info"
    | "warning"
    | "danger";
}

function HousekeepingMetric({
  label,
  value,
  tone = "neutral",
}: HousekeepingMetricProps) {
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

interface HousekeepingTableProps {
  tasks:
    readonly HousekeepingTask[];

  onChanged: (
    task:
      HousekeepingTask,
  ) => void;
}

function HousekeepingTable({
  tasks,
  onChanged,
}: HousekeepingTableProps) {
  return (
    <Table
      caption="Housekeeping tasks"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Room
          </TableHeaderCell>

          <TableHeaderCell>
            Task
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
            Started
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
        {tasks.map(
          (task) => (
            <TableRow
              key={task.id}
            >
              <TableCell>
                <div className="housekeeping-page__primary">
                  {housekeepingRoomName(
                    task,
                  )}
                </div>

                {task.stay_id ? (
                  <div className="housekeeping-page__secondary">
                    Associated with a guest stay
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                {displayEnum(
                  task.type,
                )}
              </TableCell>

              <TableCell>
                <PriorityBadge
                  priority={
                    task.priority
                  }
                />
              </TableCell>

              <TableCell>
                {housekeepingAssigneeName(
                  task,
                )}
              </TableCell>

              <TableCell noWrap>
                {formatDateTime(
                  task.scheduled_for,
                )}
              </TableCell>

              <TableCell noWrap>
                {formatDateTime(
                  task.started_at,
                )}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    task.status
                  }
                />
              </TableCell>

              <TableCell
                align="right"
                actions
              >
                <HousekeepingActions
                  task={task}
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

function PriorityBadge({
  priority,
}: {
  priority:
    | string
    | null
    | undefined;
}) {
  const normalized =
    normalizeHousekeepingPriority(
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

function TaskSuccess({
  task,
  onDismiss,
}: {
  task:
    HousekeepingTask;

  onDismiss:
    () => void;
}) {
  return (
    <div
      className="housekeeping-page__success"
      role="status"
      aria-live="polite"
    >
      <div>
        <strong>
          Housekeeping updated
        </strong>

        <div>
          {housekeepingRoomName(
            task,
          )}
          {" · "}
          {displayEnum(
            task.status,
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

interface HousekeepingPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function HousekeepingPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: HousekeepingPaginationProps) {
  return (
    <div className="housekeeping-page__pagination">
      <div className="housekeeping-page__pagination-copy">
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div className="housekeeping-page__pagination-actions">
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
  tasks:
    readonly HousekeepingTask[],
  expected: string,
): number {
  return tasks.filter(
    (task) =>
      normalizeHousekeepingStatus(
        task.status,
      ) === expected,
  ).length;
}

function metricColor(
  tone:
    HousekeepingMetricProps["tone"],
): string {
  switch (tone) {
    case "info":
      return "var(--color-info-700)";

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
