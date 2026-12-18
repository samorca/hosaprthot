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
  guestsApi,
} from "@/features/guests/api";

import {
  guestContactLabel,
  guestDisplayName,
  normalizeGuestStatus,
  type Guest,
} from "@/features/guests/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDate,
} from "@/lib/date";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type GuestStatusFilter =
  | ""
  | "ACTIVE"
  | "INACTIVE"
  | "BLOCKED";

export function GuestsPage() {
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
  ] = useState<GuestStatusFilter>(
    "",
  );

  const loadGuests =
    useAsync<
      Awaited<
        ReturnType<
          typeof guestsApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        GuestStatusFilter,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
      ) =>
        guestsApi.list(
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

      void loadGuests.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
      );
    }, [
      loadGuests.execute,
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
          void loadGuests.execute(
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
    loadGuests.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const guests =
    loadGuests.data
      ?.guests ??
    [];

  const meta =
    loadGuests.data
      ?.meta;

  const totalItems =
    meta?.total_items ??
    guests.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const activeCount =
    useMemo(
      () =>
        countGuestStatus(
          guests,
          "ACTIVE",
        ),
      [guests],
    );

  const blockedCount =
    useMemo(
      () =>
        countGuestStatus(
          guests,
          "BLOCKED",
        ),
      [guests],
    );

  const contactableCount =
    useMemo(
      () =>
        guests.filter(
          (guest) =>
            Boolean(
              guest.email?.trim() ||
              guest.phone?.trim(),
            ),
        ).length,
      [guests],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page guests-page">
        <PageHeader
          title="Guests"
          description="Manage guest profiles and reservation contact information."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing its guest directory."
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
    <div className="page guests-page">
      <PageHeader
        title="Guests"
        description="Manage guest profiles used by reservations and stays."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "guest"
              : "guests"}
          </Badge>
        }
        actions={
          <Button
            disabled
            title="Guest creation will be enabled after the create/edit form is wired to the verified backend route."
          >
            Add guest
          </Button>
        }
      />

      <section
        className="page-grid page-grid--3"
        aria-label="Guest overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <GuestMetric
          label="Active on page"
          value={activeCount}
          tone="success"
        />

        <GuestMetric
          label="Contactable on page"
          value={contactableCount}
          tone="info"
        />

        <GuestMetric
          label="Blocked on page"
          value={blockedCount}
          tone={
            blockedCount > 0
              ? "danger"
              : "neutral"
          }
        />
      </section>

      <Card>
        <CardHeader
          title="Guest directory"
          description="The directory shows routine operational contact information only."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadGuests.isLoading &&
                guests.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="guests-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(11rem, 15rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Name, email, or phone"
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
                    .value as GuestStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="ACTIVE">
                Active
              </option>

              <option value="INACTIVE">
                Inactive
              </option>

              <option value="BLOCKED">
                Blocked
              </option>
            </Select>
          </div>

          {loadGuests.isLoading &&
          guests.length === 0 ? (
            <LoadingState
              message="Loading guests…"
              description="Retrieving the guest directory for this property."
            />
          ) : null}

          {loadGuests.isError ? (
            <ErrorState
              error={
                loadGuests.error
              }
              onRetry={
                loadGuests.retry
              }
            />
          ) : null}

          {loadGuests.isSuccess &&
          guests.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching guests"
                  : "No guests available"
              }
              description={
                hasFilters
                  ? "No guest profiles match the current filters."
                  : "No guest profiles are currently available for this property."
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
                ) : undefined
              }
            />
          ) : null}

          {guests.length > 0 ? (
            <>
              <GuestTable
                guests={guests}
              />

              <GuestPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadGuests.isLoading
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

interface GuestMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "danger";
}

function GuestMetric({
  label,
  value,
  tone = "neutral",
}: GuestMetricProps) {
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
              guestMetricColor(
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

interface GuestTableProps {
  guests: readonly Guest[];
}

function GuestTable({
  guests,
}: GuestTableProps) {
  return (
    <Table
      caption="Property guests"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Guest
          </TableHeaderCell>

          <TableHeaderCell>
            Contact
          </TableHeaderCell>

          <TableHeaderCell>
            Nationality
          </TableHeaderCell>

          <TableHeaderCell>
            Language
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell>
            Created
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {guests.map(
          (guest) => (
            <TableRow
              key={guest.id}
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
                  {guestDisplayName(
                    guest,
                  )}
                </div>

              </TableCell>

              <TableCell>
                <GuestContact
                  guest={guest}
                />
              </TableCell>

              <TableCell>
                {guest.nationality ||
                  "—"}
              </TableCell>

              <TableCell>
                {guest.preferred_language ||
                  "—"}
              </TableCell>

              <TableCell>
                {guest.status ? (
                  <StatusBadge
                    status={
                      guest.status
                    }
                  />
                ) : (
                  <Badge variant="neutral">
                    Unspecified
                  </Badge>
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  guest.created_at,
                )}
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function GuestContact({
  guest,
}: {
  guest: Guest;
}) {
  const label =
    guestContactLabel(
      guest,
    );

  if (!label) {
    return <>—</>;
  }

  return (
    <div>
      {guest.email ? (
        <div>
          {guest.email}
        </div>
      ) : null}

      {guest.phone ? (
        <div
          style={{
            marginTop:
              guest.email
                ? "0.15rem"
                : 0,
            color:
              guest.email
                ? "var(--text-muted)"
                : undefined,
            fontSize:
              guest.email
                ? "0.68rem"
                : undefined,
          }}
        >
          {guest.phone}
        </div>
      ) : null}
    </div>
  );
}

interface GuestPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function GuestPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: GuestPaginationProps) {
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

function countGuestStatus(
  guests: readonly Guest[],
  status: string,
): number {
  return guests.filter(
    (guest) =>
      normalizeGuestStatus(
        guest.status,
      ) === status,
  ).length;
}

function guestMetricColor(
  tone:
    GuestMetricProps["tone"],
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
