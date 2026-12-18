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
  notificationsApi,
} from "@/features/notifications/api";

import {
  isFailedNotification,
  isPendingNotification,
  isSentNotification,
  normalizeNotificationChannel,
  notificationRecipient,
  type Notification,
} from "@/features/notifications/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDateTime,
} from "@/lib/date";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type NotificationStatusFilter =
  | ""
  | "PENDING"
  | "PROCESSING"
  | "SENT"
  | "FAILED"
  | "CANCELLED";

type NotificationChannelFilter =
  | ""
  | "EMAIL"
  | "SMS"
  | "PUSH"
  | "IN_APP";

export function NotificationsPage() {
  const navigate =
    useNavigate();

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
    useState<NotificationStatusFilter>(
      "",
    );

  const [
    channelFilter,
    setChannelFilter,
  ] =
    useState<NotificationChannelFilter>(
      "",
    );

  const loadNotifications =
    useAsync<
      Awaited<
        ReturnType<
          typeof notificationsApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        NotificationStatusFilter,
        NotificationChannelFilter,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedChannel,
      ) =>
        notificationsApi.list(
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

            channel:
              requestedChannel ||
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

      void loadNotifications.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        channelFilter,
      );
    }, [
      channelFilter,
      loadNotifications.execute,
      page,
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
          void loadNotifications.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            channelFilter,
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
    channelFilter,
    loadNotifications.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const notifications =
    loadNotifications.data
      ?.notifications ??
    [];

  const meta =
    loadNotifications.data
      ?.meta;

  const totalItems =
    meta?.total_items ??
    notifications.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const pendingCount =
    useMemo(
      () =>
        notifications.filter(
          isPendingNotification,
        ).length,
      [notifications],
    );

  const sentCount =
    useMemo(
      () =>
        notifications.filter(
          isSentNotification,
        ).length,
      [notifications],
    );

  const failedCount =
    useMemo(
      () =>
        notifications.filter(
          isFailedNotification,
        ).length,
      [notifications],
    );

  const retryScheduledCount =
    useMemo(
      () =>
        notifications.filter(
          (notification) =>
            isFailedNotification(
              notification,
            ) &&
            Boolean(
              notification.next_attempt_at,
            ),
        ).length,
      [notifications],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    channelFilter !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page notifications-page">
        <PageHeader
          title="Notifications"
          description="Monitor property notification creation and delivery."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing its notifications."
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
    <div className="page notifications-page">
      <PageHeader
        title="Notifications"
        description="Monitor durable guest and operational notifications, delivery attempts, failures, and retries."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "notification"
              : "notifications"}
          </Badge>
        }
        actions={
          <Button
            disabled
            title="Notification composition will be enabled after recipient/template selection is wired end to end."
          >
            New notification
          </Button>
        }
      />

      <section
        className="page-grid page-grid--4"
        aria-label="Notification overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <NotificationMetric
          label="Pending / processing"
          value={pendingCount}
          tone={
            pendingCount > 0
              ? "info"
              : "neutral"
          }
        />

        <NotificationMetric
          label="Sent on page"
          value={sentCount}
          tone="success"
        />

        <NotificationMetric
          label="Failed on page"
          value={failedCount}
          tone={
            failedCount > 0
              ? "danger"
              : "neutral"
          }
        />

        <NotificationMetric
          label="Retry scheduled"
          value={
            retryScheduledCount
          }
          tone={
            retryScheduledCount > 0
              ? "warning"
              : "neutral"
          }
        />
      </section>

      <Card>
        <CardHeader
          title="Delivery activity"
          description="Rendered notification content is durable so retries are not changed by later template edits."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadNotifications
                  .isLoading &&
                notifications.length >
                  0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="notifications-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(11rem, 14rem) minmax(10rem, 13rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Recipient, subject, or notification"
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
                    .value as NotificationStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="PENDING">
                Pending
              </option>

              <option value="PROCESSING">
                Processing
              </option>

              <option value="SENT">
                Sent
              </option>

              <option value="FAILED">
                Failed
              </option>

              <option value="CANCELLED">
                Cancelled
              </option>
            </Select>

            <Select
              label="Channel"
              value={
                channelFilter
              }
              onChange={(
                event,
              ) => {
                setPage(1);

                setChannelFilter(
                  event.target
                    .value as NotificationChannelFilter,
                );
              }}
            >
              <option value="">
                All channels
              </option>

              <option value="EMAIL">
                Email
              </option>

              <option value="SMS">
                SMS
              </option>

              <option value="PUSH">
                Push
              </option>

              <option value="IN_APP">
                In app
              </option>
            </Select>
          </div>

          {loadNotifications
            .isLoading &&
          notifications.length ===
            0 ? (
            <LoadingState
              message="Loading notifications…"
              description="Retrieving property notification delivery activity."
            />
          ) : null}

          {loadNotifications
            .isError ? (
            <ErrorState
              error={
                loadNotifications.error
              }
              onRetry={
                loadNotifications.retry
              }
            />
          ) : null}

          {loadNotifications
            .isSuccess &&
          notifications.length ===
            0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching notifications"
                  : "No notification activity"
              }
              description={
                hasFilters
                  ? "No notifications match the current filters."
                  : "There are no notification records available for this property."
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
                      setChannelFilter(
                        "",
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

          {notifications.length >
          0 ? (
            <>
              <NotificationTable
                notifications={
                  notifications
                }
              />

              <NotificationPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadNotifications
                    .isLoading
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

interface NotificationMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "warning"
    | "danger";
}

function NotificationMetric({
  label,
  value,
  tone = "neutral",
}: NotificationMetricProps) {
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

interface NotificationTableProps {
  notifications:
    readonly Notification[];
}

function NotificationTable({
  notifications,
}: NotificationTableProps) {
  return (
    <Table
      caption="Property notifications"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Recipient
          </TableHeaderCell>

          <TableHeaderCell>
            Channel
          </TableHeaderCell>

          <TableHeaderCell>
            Subject
          </TableHeaderCell>

          <TableHeaderCell>
            Attempts
          </TableHeaderCell>

          <TableHeaderCell>
            Next attempt
          </TableHeaderCell>

          <TableHeaderCell>
            Updated
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {notifications.map(
          (
            notification,
          ) => (
            <TableRow
              key={
                notification.id
              }
            >
              <TableCell>
                <div
                  style={{
                    color:
                      "var(--color-gray-900)",
                    fontWeight:
                      750,
                  }}
                >
                  {notificationRecipient(
                    notification,
                  )}
                </div>

                {notification.failure_message ? (
                  <div
                    style={{
                      maxWidth:
                        "24rem",
                      marginTop:
                        "0.15rem",
                      overflow:
                        "hidden",
                      color:
                        "var(--color-danger-700)",
                      fontSize:
                        "0.65rem",
                      textOverflow:
                        "ellipsis",
                      whiteSpace:
                        "nowrap",
                    }}
                  >
                    {
                      notification.failure_message
                    }
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                <Badge variant="neutral">
                  {displayEnum(
                    normalizeNotificationChannel(
                      notification.channel,
                    ),
                  )}
                </Badge>
              </TableCell>

              <TableCell>
                <div
                  style={{
                    maxWidth:
                      "24rem",
                    overflow:
                      "hidden",
                    textOverflow:
                      "ellipsis",
                    whiteSpace:
                      "nowrap",
                  }}
                >
                  {notification.subject ||
                    "—"}
                </div>
              </TableCell>

              <TableCell
                noWrap
              >
                {
                  notification.attempt_count
                }
                {notification.max_attempts !==
                undefined
                  ? ` / ${notification.max_attempts}`
                  : ""}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDateTime(
                  notification.next_attempt_at,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDateTime(
                  notification.sent_at ??
                    notification.failed_at ??
                    notification.updated_at ??
                    notification.created_at,
                )}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    notification.status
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

interface NotificationPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function NotificationPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: NotificationPaginationProps) {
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
          fontSize: "0.72rem",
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

function metricColor(
  tone:
    NotificationMetricProps["tone"],
): string {
  switch (tone) {
    case "success":
      return "var(--color-success-700)";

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
