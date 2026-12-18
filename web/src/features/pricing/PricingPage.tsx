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
  pricingApi,
} from "@/features/pricing/api";

import {
  pricingRateDisplayName,
  type PricingRate,
} from "@/features/pricing/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDate,
} from "@/lib/date";

import {
  formatMoney,
} from "@/lib/money";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type PricingStatusFilter =
  | ""
  | "ACTIVE"
  | "INACTIVE"
  | "SCHEDULED"
  | "EXPIRED";

export function PricingPage() {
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
    useState<PricingStatusFilter>(
      "",
    );

  const [roomType, setRoomType] =
    useState("");

  const loadRates =
    useAsync<
      Awaited<
        ReturnType<
          typeof pricingApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        PricingStatusFilter,
        string,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedRoomType,
      ) =>
        pricingApi.list(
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

            roomType:
              requestedRoomType ||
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

      void loadRates.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        roomType,
      );
    }, [
      loadRates.execute,
      page,
      roomType,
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
          void loadRates.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            roomType,
          );
        },
        search || roomType
          ? 250
          : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    loadRates.execute,
    page,
    roomType,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const rates =
    loadRates.data?.rates ??
    [];

  const meta =
    loadRates.data?.meta;

  const totalItems =
    meta?.total_items ??
    rates.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const activeCount =
    useMemo(
      () =>
        rates.filter(
          (rate) =>
            normalizeStatus(
              rate.status,
            ) === "ACTIVE",
        ).length,
      [rates],
    );

  const scheduledCount =
    useMemo(
      () =>
        rates.filter(
          (rate) =>
            normalizeStatus(
              rate.status,
            ) === "SCHEDULED",
        ).length,
      [rates],
    );

  const currencies =
    useMemo(
      () =>
        Array.from(
          new Set(
            rates
              .map(
                (rate) =>
                  rate.nightly_price
                    .currency
                    .trim()
                    .toUpperCase(),
              )
              .filter(Boolean),
          ),
        ).sort(),
      [rates],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    roomType.trim() !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page pricing-page">
        <PageHeader
          title="Pricing"
          description="Manage property rates and pricing rules."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before managing pricing."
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
    <div className="page pricing-page">
      <PageHeader
        title="Pricing"
        description="Manage nightly rates, effective periods, and stay restrictions for this property."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "rate"
              : "rates"}
          </Badge>
        }
        actions={
          <Button
            disabled
            title="Rate creation will be enabled after the pricing mutation route is verified end to end."
          >
            Add rate
          </Button>
        }
      />

      <section
        className="page-grid page-grid--3"
        aria-label="Pricing overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <PricingMetric
          label="Active on page"
          value={activeCount}
          tone="success"
        />

        <PricingMetric
          label="Scheduled on page"
          value={scheduledCount}
          tone="info"
        />

        <PricingMetric
          label="Currencies on page"
          value={
            currencies.length
          }
          detail={
            currencies.length > 0
              ? currencies.join(", ")
              : "No rates loaded"
          }
        />
      </section>

      <Card>
        <CardHeader
          title="Rate directory"
          description="Prices are stored and transmitted as exact integer minor units with explicit currency."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadRates.isLoading &&
                rates.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="pricing-page__filters"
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
              placeholder="Search loaded rates"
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
                    .value as PricingStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="ACTIVE">
                Active
              </option>

              <option value="SCHEDULED">
                Scheduled
              </option>

              <option value="INACTIVE">
                Inactive
              </option>

              <option value="EXPIRED">
                Expired
              </option>
            </Select>

            <Select
              label="Room type"
              value={roomType}
              onChange={(
                event,
              ) => {
                setPage(1);

                setRoomType(
                  event.target.value,
                );
              }}
            >
              <option value="">
                All room types
              </option>

              {loadRates.data?.roomTypes.map(
                (roomTypeOption) => (
                  <option
                    key={roomTypeOption.id}
                    value={roomTypeOption.id}
                  >
                    {roomTypeOption.name}
                  </option>
                ),
              )}
            </Select>
          </div>

          {loadRates.isLoading &&
          rates.length === 0 ? (
            <LoadingState
              message="Loading pricing…"
              description="Retrieving property rates and pricing rules."
            />
          ) : null}

          {loadRates.isError ? (
            <ErrorState
              error={
                loadRates.error
              }
              onRetry={
                loadRates.retry
              }
            />
          ) : null}

          {loadRates.isSuccess &&
          rates.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching rates"
                  : "No pricing rates available"
              }
              description={
                hasFilters
                  ? "No pricing rates match the current filters."
                  : "No pricing rates are currently available for this property."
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
                      setRoomType("");
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {rates.length > 0 ? (
            <>
              <PricingTable
                rates={rates}
              />

              <PricingPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadRates.isLoading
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

interface PricingMetricProps {
  label: string;

  value: number;

  detail?: string;

  tone?:
    | "neutral"
    | "success"
    | "info";
}

function PricingMetric({
  label,
  value,
  detail,
  tone = "neutral",
}: PricingMetricProps) {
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
              tone === "success"
                ? "var(--color-success-700)"
                : tone === "info"
                  ? "var(--color-info-700)"
                  : "var(--color-gray-950)",
          }}
        >
          {value}
        </div>

        {detail ? (
          <div
            style={{
              marginTop:
                "0.25rem",
              color:
                "var(--text-muted)",
              fontSize:
                "0.7rem",
            }}
          >
            {detail}
          </div>
        ) : null}
      </CardBody>
    </Card>
  );
}

interface PricingTableProps {
  rates: readonly PricingRate[];
}

function PricingTable({
  rates,
}: PricingTableProps) {
  return (
    <Table
      caption="Property pricing rates"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Rate
          </TableHeaderCell>

          <TableHeaderCell>
            Room type
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell>
            Effective period
          </TableHeaderCell>

          <TableHeaderCell>
            Stay limits
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Nightly price
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {rates.map(
          (rate) => (
            <TableRow
              key={rate.id}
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
                  {pricingRateDisplayName(
                    rate,
                  )}
                </div>

                {rate.description ? (
                  <div
                    style={{
                      maxWidth:
                        "24rem",
                      marginTop:
                        "0.15rem",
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
                  >
                    {
                      rate.description
                    }
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                {rate.room_type ||
                  "All room types"}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    rate.status
                  }
                />
              </TableCell>

              <TableCell
                noWrap
              >
                <EffectivePeriod
                  rate={rate}
                />
              </TableCell>

              <TableCell
                noWrap
              >
                <StayLimits
                  rate={rate}
                />
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                <strong>
                  {formatMoney(
                    rate.nightly_price,
                  )}
                </strong>
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function EffectivePeriod({
  rate,
}: {
  rate: PricingRate;
}) {
  const from =
    formatDate(
      rate.effective_from,
    );

  const to =
    formatDate(
      rate.effective_to,
    );

  if (
    !rate.effective_from &&
    !rate.effective_to
  ) {
    return <>Ongoing</>;
  }

  if (
    rate.effective_from &&
    rate.effective_to
  ) {
    return (
      <>
        {from} to {to}
      </>
    );
  }

  if (rate.effective_from) {
    return (
      <>
        From {from}
      </>
    );
  }

  return (
    <>
      Until {to}
    </>
  );
}

function StayLimits({
  rate,
}: {
  rate: PricingRate;
}) {
  const minimum =
    rate.minimum_nights;

  const maximum =
    rate.maximum_nights;

  if (
    minimum === undefined &&
    maximum === undefined
  ) {
    return <>—</>;
  }

  if (
    minimum !== undefined &&
    maximum !== undefined
  ) {
    return (
      <>
        {minimum}–{maximum} nights
      </>
    );
  }

  if (
    minimum !== undefined
  ) {
    return (
      <>
        Min {minimum}{" "}
        {minimum === 1
          ? "night"
          : "nights"}
      </>
    );
  }

  return (
    <>
      Max {maximum} nights
    </>
  );
}

interface PricingPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function PricingPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: PricingPaginationProps) {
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

function normalizeStatus(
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
