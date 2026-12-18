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
  CheckInModal,
} from "@/features/stays/CheckInModal";

import {
  CheckOutModal,
} from "@/features/stays/CheckOutModal";

import {
  staysApi,
} from "@/features/stays/api";

import {
  isInHouseStay,
  normalizeStayStatus,
  stayGuestName,
  stayReservationReference,
  stayRoomName,
  type Stay,
} from "@/features/stays/types";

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

type StayStatusFilter =
  | ""
  | "EXPECTED"
  | "CHECKED_IN"
  | "IN_HOUSE"
  | "CHECKED_OUT"
  | "CANCELLED";

export function StaysPage() {
  const navigate =
    useNavigate();

  const {
    selectedPropertyId,
  } = useProperty();
  const canCheckIn =
    usePermission("stay.check_in");

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] = useState<StayStatusFilter>(
    "",
  );

  const [
    checkInOpen,
    setCheckInOpen,
  ] = useState(false);

  const [
    checkoutStay,
    setCheckoutStay,
  ] = useState<Stay | null>(
    null,
  );

  const [
    recentlyChangedStay,
    setRecentlyChangedStay,
  ] = useState<Stay | null>(
    null,
  );

  const loadStays =
    useAsync<
      Awaited<
        ReturnType<
          typeof staysApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        StayStatusFilter,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
      ) =>
        staysApi.list(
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

      void loadStays.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
      );
    }, [
      loadStays.execute,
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
          void loadStays.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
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
    loadStays.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  /**
   * A property change invalidates all open property-scoped workflows.
   */
  useEffect(() => {
    setCheckInOpen(false);
    setCheckoutStay(null);
    setRecentlyChangedStay(
      null,
    );
    setPage(1);
  }, [selectedPropertyId]);

  /**
   * Hide the success message after a brief operational confirmation period.
   */
  useEffect(() => {
    if (!recentlyChangedStay) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          setRecentlyChangedStay(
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
  }, [recentlyChangedStay]);

  const stays =
    loadStays.data?.stays ??
    [];

  const meta =
    loadStays.data?.meta;

  const totalItems =
    meta?.total_items ??
    stays.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const expectedCount =
    useMemo(
      () =>
        countStayStatus(
          stays,
          "EXPECTED",
        ),
      [stays],
    );

  const inHouseCount =
    useMemo(
      () =>
        stays.filter(
          isInHouseStay,
        ).length,
      [stays],
    );

  const checkedOutCount =
    useMemo(
      () =>
        countStayStatus(
          stays,
          "CHECKED_OUT",
        ),
      [stays],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "";

  const handleStayChanged =
    useCallback(
      (
        stay: Stay,
      ) => {
        setRecentlyChangedStay(
          stay,
        );

        refresh();
      },
      [refresh],
    );

  if (!selectedPropertyId) {
    return (
      <div className="page stays-page">
        <PageHeader
          title="Stays"
          description="Manage expected arrivals, checked-in guests, and completed stays."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before managing guest stays."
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
    <div className="page stays-page">
      <PageHeader
        title="Stays"
        description="Track actual guest occupancy separately from the reservation lifecycle."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "stay"
              : "stays"}
          </Badge>
        }
        actions={canCheckIn ? <Button
            onClick={() => {
              setCheckInOpen(
                true,
              );
            }}
          >
            Check in guest
          </Button> : undefined}
      />

      {recentlyChangedStay ? (
        <StayActionSuccess
          stay={
            recentlyChangedStay
          }
          onDismiss={() => {
            setRecentlyChangedStay(
              null,
            );
          }}
        />
      ) : null}

      <section
        className="page-grid page-grid--4"
        aria-label="Stay overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <StayMetric
          label="Total"
          value={totalItems}
        />

        <StayMetric
          label="Expected on page"
          value={expectedCount}
          tone={
            expectedCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <StayMetric
          label="In house on page"
          value={inHouseCount}
          tone="info"
        />

        <StayMetric
          label="Checked out on page"
          value={checkedOutCount}
          tone="success"
        />
      </section>

      <Card>
        <CardHeader
          title="Stay directory"
          description="Planned arrival and departure remain separate from actual check-in and checkout timestamps."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadStays.isLoading &&
                stays.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="stays-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(12rem, 16rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Guest, room, or reservation"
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
                    .value as StayStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="EXPECTED">
                Expected
              </option>

              <option value="CHECKED_IN">
                Checked in
              </option>

              <option value="IN_HOUSE">
                In house
              </option>

              <option value="CHECKED_OUT">
                Checked out
              </option>

              <option value="CANCELLED">
                Cancelled
              </option>
            </Select>
          </div>

          {loadStays.isLoading &&
          stays.length === 0 ? (
            <LoadingState
              message="Loading stays…"
              description="Retrieving current and historical property occupancy."
            />
          ) : null}

          {loadStays.isError ? (
            <ErrorState
              error={
                loadStays.error
              }
              onRetry={
                loadStays.retry
              }
            />
          ) : null}

          {loadStays.isSuccess &&
          stays.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching stays"
                  : "No stays available"
              }
              description={
                hasFilters
                  ? "No stays match the current search and status filters."
                  : "There are no stay records available for this property."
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
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : canCheckIn ? (
                  <Button
                    onClick={() => {
                      setCheckInOpen(
                        true,
                      );
                    }}
                  >
                    Check in guest
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {stays.length > 0 ? (
            <>
              <StayTable
                stays={stays}
                onCheckOut={(
                  stay,
                ) => {
                  setCheckoutStay(
                    stay,
                  );
                }}
              />

              <StayPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadStays.isLoading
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

      <CheckInModal
        open={checkInOpen}
        onClose={() => {
          setCheckInOpen(
            false,
          );
        }}
        onCheckedIn={(
          stay,
        ) => {
          handleStayChanged(
            stay,
          );
        }}
      />

      <CheckOutModal
        open={
          checkoutStay !==
          null
        }
        stay={checkoutStay}
        onClose={() => {
          setCheckoutStay(
            null,
          );
        }}
        onCheckedOut={(
          stay,
        ) => {
          setCheckoutStay(
            null,
          );

          handleStayChanged(
            stay,
          );
        }}
      />
    </div>
  );
}

interface StayMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "info"
    | "warning"
    | "success";
}

function StayMetric({
  label,
  value,
  tone = "neutral",
}: StayMetricProps) {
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
              stayMetricColor(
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

interface StayTableProps {
  stays: readonly Stay[];

  onCheckOut: (
    stay: Stay,
  ) => void;
}

function StayTable({
  stays,
  onCheckOut,
}: StayTableProps) {
  const canCheckOut =
    usePermission("stay.check_out");
  return (
    <Table
      caption="Property stays"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Guest
          </TableHeaderCell>

          <TableHeaderCell>
            Room
          </TableHeaderCell>

          <TableHeaderCell>
            Reservation
          </TableHeaderCell>

          <TableHeaderCell>
            Expected arrival
          </TableHeaderCell>

          <TableHeaderCell>
            Checked in
          </TableHeaderCell>

          <TableHeaderCell>
            Departure / checkout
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
        {stays.map(
          (stay) => (
            <TableRow
              key={stay.id}
            >
              <TableCell>
                <div className="stays-page__primary">
                  {stayGuestName(
                    stay,
                  )}
                </div>

                <div className="stays-page__secondary">
                  {stay.status}
                </div>
              </TableCell>

              <TableCell noWrap>
                {stayRoomName(
                  stay,
                )}
              </TableCell>

              <TableCell noWrap>
                {stayReservationReference(
                  stay,
                )}
              </TableCell>

              <TableCell noWrap>
                {formatDateTime(
                  stay.expected_arrival_at,
                )}
              </TableCell>

              <TableCell noWrap>
                {formatDateTime(
                  stay.checked_in_at,
                )}
              </TableCell>

              <TableCell noWrap>
                {stay.checked_out_at
                  ? formatDateTime(
                      stay.checked_out_at,
                    )
                  : formatDateTime(
                      stay.expected_departure_at,
                    )}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    stay.status
                  }
                />
              </TableCell>

              <TableCell
                align="right"
                actions
              >
                {isInHouseStay(stay) && canCheckOut ? (
                  <Button
                    size="sm"
                    onClick={() => {
                      onCheckOut(
                        stay,
                      );
                    }}
                  >
                    Check out
                  </Button>
                ) : (
                  <span className="stays-page__no-action">
                    —
                  </span>
                )}
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function StayActionSuccess({
  stay,
  onDismiss,
}: {
  stay: Stay;

  onDismiss: () => void;
}) {
  const status =
    normalizeStayStatus(
      stay.status,
    );

  const message =
    status === "CHECKED_OUT"
      ? `${stayGuestName(
          stay,
        )} was checked out successfully.`
      : `${stayGuestName(
          stay,
        )} was checked in successfully.`;

  return (
    <div
      className="stays-page__success"
      role="status"
      aria-live="polite"
    >
      <div>
        <strong>
          Stay updated
        </strong>

        <div>
          {message}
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

interface StayPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function StayPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: StayPaginationProps) {
  return (
    <div className="stays-page__pagination">
      <div className="stays-page__pagination-copy">
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div className="stays-page__pagination-actions">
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

function countStayStatus(
  stays: readonly Stay[],
  expected: string,
): number {
  return stays.filter(
    (stay) =>
      normalizeStayStatus(
        stay.status,
      ) === expected,
  ).length;
}

function stayMetricColor(
  tone:
    StayMetricProps["tone"],
): string {
  switch (tone) {
    case "info":
      return "var(--color-info-700)";

    case "warning":
      return "var(--color-warning-800)";

    case "success":
      return "var(--color-success-700)";

    default:
      return "var(--color-gray-950)";
  }
}
