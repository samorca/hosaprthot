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
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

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
  Modal,
} from "@/components/ui/Modal";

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
  CancelReservationModal,
} from "@/features/reservations/CancelReservationModal";

import {
  ReservationDetails,
} from "@/features/reservations/ReservationDetails";

import {
  ReservationModal,
} from "@/features/reservations/ReservationModal";

import {
  reservationsApi,
} from "@/features/reservations/api";

import {
  normalizeReservationStatus,
  reservationDisplayReference,
  reservationGuestName,
  reservationRoomName,
  type Reservation,
} from "@/features/reservations/types";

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
  formatDate,
} from "@/lib/date";

import {
  formatMoney,
} from "@/lib/money";

const PAGE_SIZE = 20;

type ReservationStatusFilter =
  | ""
  | "PENDING"
  | "CONFIRMED"
  | "CANCELLED"
  | "CHECKED_IN"
  | "CHECKED_OUT"
  | "NO_SHOW";

export function ReservationsPage() {
  const navigate =
    useNavigate();

  const {
    selectedPropertyId,
  } = useProperty();
  const canCreateReservation =
    usePermission("reservation.create");

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] =
    useState<ReservationStatusFilter>(
      "",
    );

  const [
    arrivalDate,
    setArrivalDate,
  ] = useState("");

  const [
    createOpen,
    setCreateOpen,
  ] = useState(false);

  const [
    detailsReservation,
    setDetailsReservation,
  ] = useState<Reservation | null>(
    null,
  );

  const [
    cancellationReservation,
    setCancellationReservation,
  ] = useState<Reservation | null>(
    null,
  );

  const [
    confirmingId,
    setConfirmingId,
  ] = useState<string | null>(
    null,
  );

  const [
    actionError,
    setActionError,
  ] = useState<ApiError | null>(
    null,
  );

  const loadReservations =
    useAsync<
      Awaited<
        ReturnType<
          typeof reservationsApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        ReservationStatusFilter,
        string,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedArrivalDate,
      ) =>
        reservationsApi.list(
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

            arrivalFrom:
              requestedArrivalDate
                ? startOfDate(
                    requestedArrivalDate,
                  )
                : undefined,

            arrivalTo:
              requestedArrivalDate
                ? endOfDate(
                    requestedArrivalDate,
                  )
                : undefined,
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

      void loadReservations.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        arrivalDate,
      );
    }, [
      arrivalDate,
      loadReservations.execute,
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
          void loadReservations.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            arrivalDate,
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
    arrivalDate,
    loadReservations.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  /**
   * Property changes invalidate any currently opened reservation.
   */
  useEffect(() => {
    setDetailsReservation(
      null,
    );

    setCancellationReservation(
      null,
    );

    setCreateOpen(false);

    setActionError(null);
  }, [selectedPropertyId]);

  const reservations =
    loadReservations.data
      ?.reservations ??
    [];

  const meta =
    loadReservations.data
      ?.meta;

  const totalItems =
    meta?.total_items ??
    reservations.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const pendingCount =
    useMemo(
      () =>
        countStatus(
          reservations,
          "PENDING",
        ),
      [reservations],
    );

  const confirmedCount =
    useMemo(
      () =>
        countStatus(
          reservations,
          "CONFIRMED",
        ),
      [reservations],
    );

  const checkedInCount =
    useMemo(
      () =>
        countStatus(
          reservations,
          "CHECKED_IN",
        ),
      [reservations],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    arrivalDate !== "";

  const handleConfirm =
    async (
      reservation:
        Reservation,
    ) => {
      if (
        !selectedPropertyId ||
        confirmingId
      ) {
        return;
      }

      setConfirmingId(
        reservation.id,
      );

      setActionError(null);

      try {
        const confirmed =
          await reservationsApi.confirm(
            selectedPropertyId,
            reservation.id,
          );

        setDetailsReservation(
          (current) =>
            current?.id ===
            confirmed.id
              ? confirmed
              : current,
        );

        refresh();
      } catch (error) {
        setActionError(
          normalizeApiError(
            error,
          ),
        );
      } finally {
        setConfirmingId(
          null,
        );
      }
    };

  if (!selectedPropertyId) {
    return (
      <div className="page reservations-page">
        <PageHeader
          title="Reservations"
          description="Manage bookings, arrivals, and reservation lifecycle."
        />

        <EmptyState
          title="Select a property first"
          description="Choose the property whose reservations you want to manage."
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
    <div className="page reservations-page">
      <PageHeader
        title="Reservations"
        description="Manage property bookings, stay dates, guests, rooms, confirmation, and cancellation."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "reservation"
              : "reservations"}
          </Badge>
        }
        actions={canCreateReservation ? (
          <Button
            onClick={() => {
              setCreateOpen(
                true,
              );
            }}
          >
            New reservation
          </Button>
        ) : undefined}
      />

      {actionError ? (
        <div
          className="reservations-page__action-error"
          role="alert"
        >
          <div>
            <strong>
              Reservation action failed
            </strong>

            <div>
              {
                actionError.message
              }
            </div>

            {actionError.requestId ? (
              <div className="reservations-page__action-reference">
                Reference:{" "}

                <code>
                  {
                    actionError.requestId
                  }
                </code>
              </div>
            ) : null}
          </div>

          <button
            type="button"
            aria-label="Dismiss error"
            onClick={() => {
              setActionError(
                null,
              );
            }}
          >
            ×
          </button>
        </div>
      ) : null}

      <section
        className="page-grid page-grid--4"
        aria-label="Reservation overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <ReservationMetric
          label="Total"
          value={totalItems}
        />

        <ReservationMetric
          label="Pending on page"
          value={pendingCount}
          tone={
            pendingCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <ReservationMetric
          label="Confirmed on page"
          value={confirmedCount}
          tone="success"
        />

        <ReservationMetric
          label="Checked in on page"
          value={checkedInCount}
          tone="info"
        />
      </section>

      <Card>
        <CardHeader
          title="Reservation directory"
          description="Availability and pricing are revalidated by the backend during authoritative booking operations."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadReservations
                  .isLoading &&
                reservations.length >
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
            className="reservations-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(11rem, 14rem) minmax(11rem, 14rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Reference, guest, or room"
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
                    .value as ReservationStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="PENDING">
                Pending
              </option>

              <option value="CONFIRMED">
                Confirmed
              </option>

              <option value="CHECKED_IN">
                Checked in
              </option>

              <option value="CHECKED_OUT">
                Checked out
              </option>

              <option value="CANCELLED">
                Cancelled
              </option>

              <option value="NO_SHOW">
                No show
              </option>
            </Select>

            <Input
              type="date"
              label="Arrival date"
              value={arrivalDate}
              onChange={(
                event,
              ) => {
                setPage(1);

                setArrivalDate(
                  event.target.value,
                );
              }}
            />
          </div>

          {loadReservations
            .isLoading &&
          reservations.length ===
            0 ? (
            <LoadingState
              message="Loading reservations…"
              description="Retrieving the current reservation directory for this property."
            />
          ) : null}

          {loadReservations
            .isError ? (
            <ErrorState
              error={
                loadReservations.error
              }
              onRetry={
                loadReservations.retry
              }
            />
          ) : null}

          {loadReservations
            .isSuccess &&
          reservations.length ===
            0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching reservations"
                  : "No reservations available"
              }
              description={
                hasFilters
                  ? "No reservations match the current filters."
                  : "Create the first reservation for this property."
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
                      setArrivalDate(
                        "",
                      );
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : canCreateReservation ? (
                  <Button
                    onClick={() => {
                      setCreateOpen(
                        true,
                      );
                    }}
                  >
                    New reservation
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {reservations.length >
          0 ? (
            <>
              <ReservationsTable
                reservations={
                  reservations
                }
                confirmingId={
                  confirmingId
                }
                onView={(
                  reservation,
                ) => {
                  setDetailsReservation(
                    reservation,
                  );
                }}
                onConfirm={(
                  reservation,
                ) => {
                  void handleConfirm(
                    reservation,
                  );
                }}
                onCancel={(
                  reservation,
                ) => {
                  setCancellationReservation(
                    reservation,
                  );
                }}
              />

              <ReservationPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadReservations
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

      <ReservationModal
        open={createOpen}
        onClose={() => {
          setCreateOpen(
            false,
          );
        }}
        onCreated={(
          reservation,
        ) => {
          setDetailsReservation(
            reservation,
          );

          refresh();
        }}
      />

      <Modal
        open={
          detailsReservation !==
          null
        }
        title={
          detailsReservation
            ? `Reservation ${reservationDisplayReference(
                detailsReservation,
              )}`
            : "Reservation"
        }
        description="Reservation details and lifecycle information."
        size="xl"
        onClose={() => {
          setDetailsReservation(
            null,
          );
        }}
        footer={
          detailsReservation ? (
            <ReservationDetailActions
              reservation={
                detailsReservation
              }
              confirming={
                confirmingId ===
                detailsReservation.id
              }
              onConfirm={() => {
                void handleConfirm(
                  detailsReservation,
                );
              }}
              onCancel={() => {
                setCancellationReservation(
                  detailsReservation,
                );
              }}
              onClose={() => {
                setDetailsReservation(
                  null,
                );
              }}
            />
          ) : undefined
        }
      >
        {detailsReservation ? (
          <ReservationDetails
            reservation={
              detailsReservation
            }
            compact
          />
        ) : null}
      </Modal>

      <CancelReservationModal
        open={
          cancellationReservation !==
          null
        }
        reservation={
          cancellationReservation
        }
        onClose={() => {
          setCancellationReservation(
            null,
          );
        }}
        onCancelled={(
          reservation,
        ) => {
          setDetailsReservation(
            (current) =>
              current?.id ===
              reservation.id
                ? reservation
                : current,
          );

          refresh();
        }}
      />
    </div>
  );
}

function ReservationsTable({
  reservations,
  confirmingId,
  onView,
  onConfirm,
  onCancel,
}: {
  reservations:
    readonly Reservation[];

  confirmingId:
    string | null;

  onView: (
    reservation:
      Reservation,
  ) => void;

  onConfirm: (
    reservation:
      Reservation,
  ) => void;

  onCancel: (
    reservation:
      Reservation,
  ) => void;
}) {
  return (
    <Table
      caption="Property reservations"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Reservation
          </TableHeaderCell>

          <TableHeaderCell>
            Guest
          </TableHeaderCell>

          <TableHeaderCell>
            Room
          </TableHeaderCell>

          <TableHeaderCell>
            Arrival
          </TableHeaderCell>

          <TableHeaderCell>
            Departure
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Total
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
        {reservations.map(
          (
            reservation,
          ) => (
            <TableRow
              key={
                reservation.id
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
                  {reservationDisplayReference(
                    reservation,
                  )}
                </div>

                {reservation.source ? (
                  <div className="reservations-page__secondary">
                    {displayEnum(
                      reservation.source,
                    )}
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                {reservationGuestName(
                  reservation,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {reservationRoomName(
                  reservation,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  reservation.arrival_at,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  reservation.departure_at,
                )}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    reservation.status
                  }
                />
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                {formatMoney(
                  reservation.total_price,
                )}
              </TableCell>

              <TableCell
                align="right"
                actions
              >
                <ReservationActions
                  reservation={
                    reservation
                  }
                  confirming={
                    confirmingId ===
                    reservation.id
                  }
                  onView={() => {
                    onView(
                      reservation,
                    );
                  }}
                  onConfirm={() => {
                    onConfirm(
                      reservation,
                    );
                  }}
                  onCancel={() => {
                    onCancel(
                      reservation,
                    );
                  }}
                />
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function ReservationActions({
  reservation,
  confirming,
  onView,
  onConfirm,
  onCancel,
}: {
  reservation:
    Reservation;

  confirming:
    boolean;

  onView: () => void;

  onConfirm: () => void;

  onCancel: () => void;
}) {
  const canUpdateReservation =
    usePermission("reservation.update");
  const canCancelReservation =
    usePermission("reservation.cancel");
  const status =
    normalizeReservationStatus(
      reservation.status,
    );

  return (
    <div className="reservations-page__actions">
      <Button
        variant="secondary"
        size="sm"
        onClick={onView}
      >
        View
      </Button>

      {status === "PENDING" && canUpdateReservation ? (
        <Button
          size="sm"
          loading={
            confirming
          }
          loadingLabel="Confirming…"
          onClick={
            onConfirm
          }
        >
          Confirm
        </Button>
      ) : null}

      {canCancelReservation && isCancellableStatus(
        status,
      ) ? (
        <Button
          variant="ghost"
          size="sm"
          disabled={
            confirming
          }
          onClick={
            onCancel
          }
        >
          Cancel
        </Button>
      ) : null}
    </div>
  );
}

function ReservationDetailActions({
  reservation,
  confirming,
  onConfirm,
  onCancel,
  onClose,
}: {
  reservation:
    Reservation;

  confirming:
    boolean;

  onConfirm: () => void;

  onCancel: () => void;

  onClose: () => void;
}) {
  const canUpdateReservation =
    usePermission("reservation.update");
  const canCancelReservation =
    usePermission("reservation.cancel");
  const status =
    normalizeReservationStatus(
      reservation.status,
    );

  return (
    <>
      <Button
        type="button"
        variant="secondary"
        onClick={
          onClose
        }
      >
        Close
      </Button>

      {canCancelReservation && isCancellableStatus(
        status,
      ) ? (
        <Button
          type="button"
          variant="danger"
          disabled={
            confirming
          }
          onClick={
            onCancel
          }
        >
          Cancel reservation
        </Button>
      ) : null}

      {status === "PENDING" && canUpdateReservation ? (
        <Button
          type="button"
          loading={
            confirming
          }
          loadingLabel="Confirming…"
          onClick={
            onConfirm
          }
        >
          Confirm reservation
        </Button>
      ) : null}
    </>
  );
}

interface ReservationMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "warning";
}

function ReservationMetric({
  label,
  value,
  tone = "neutral",
}: ReservationMetricProps) {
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

interface ReservationPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function ReservationPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: ReservationPaginationProps) {
  return (
    <div className="reservations-page__pagination">
      <div className="reservations-page__pagination-copy">
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div className="reservations-page__pagination-actions">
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
  reservations:
    readonly Reservation[],
  expected: string,
): number {
  return reservations.filter(
    (reservation) =>
      normalizeReservationStatus(
        reservation.status,
      ) === expected,
  ).length;
}

function isCancellableStatus(
  status: string,
): boolean {
  return (
    status === "PENDING" ||
    status === "CONFIRMED"
  );
}

function metricColor(
  tone:
    ReservationMetricProps["tone"],
): string {
  switch (tone) {
    case "success":
      return "var(--color-success-700)";

    case "info":
      return "var(--color-info-700)";

    case "warning":
      return "var(--color-warning-800)";

    default:
      return "var(--color-gray-950)";
  }
}

function displayEnum(
  value: string,
): string {
  const normalized =
    value
      .trim()
      .replace(
        /[\s_-]+/g,
        " ",
      )
      .toLowerCase();

  if (!normalized) {
    return "—";
  }

  return (
    normalized
      .charAt(0)
      .toUpperCase() +
    normalized.slice(1)
  );
}

function startOfDate(
  value: string,
): string {
  const date =
    parseDateInput(
      value,
    );

  date.setHours(
    0,
    0,
    0,
    0,
  );

  return date.toISOString();
}

function endOfDate(
  value: string,
): string {
  const date =
    parseDateInput(
      value,
    );

  date.setHours(
    23,
    59,
    59,
    999,
  );

  return date.toISOString();
}

function parseDateInput(
  value: string,
): Date {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})$/.exec(
      value,
    );

  if (!match) {
    throw new Error(
      "Invalid date filter.",
    );
  }

  const year =
    Number(match[1]);

  const month =
    Number(match[2]);

  const day =
    Number(match[3]);

  const result =
    new Date(
      year,
      month - 1,
      day,
      12,
      0,
      0,
      0,
    );

  if (
    result.getFullYear() !==
      year ||
    result.getMonth() !==
      month - 1 ||
    result.getDate() !==
      day
  ) {
    throw new Error(
      "Invalid date filter.",
    );
  }

  return result;
}
