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
  billingApi,
} from "@/features/billing/api";

import {
  hasOutstandingBalance,
  invoiceDisplayNumber,
  invoiceGuestName,
  normalizeInvoiceStatus,
  type Invoice,
} from "@/features/billing/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDate,
} from "@/lib/date";

import {
  formatMoney,
  sumMoneyByCurrency,
} from "@/lib/money";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type InvoiceStatusFilter =
  | ""
  | "DRAFT"
  | "ISSUED"
  | "PARTIALLY_PAID"
  | "PAID"
  | "OVERDUE"
  | "VOID";

export function BillingPage() {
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
    useState<InvoiceStatusFilter>(
      "",
    );

  const [currency, setCurrency] =
    useState("");

  const loadInvoices =
    useAsync<
      Awaited<
        ReturnType<
          typeof billingApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        InvoiceStatusFilter,
        string,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedCurrency,
      ) =>
        billingApi.list(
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

            currency:
              requestedCurrency ||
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

      void loadInvoices.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        currency,
      );
    }, [
      currency,
      loadInvoices.execute,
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
          void loadInvoices.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            currency,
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
    currency,
    loadInvoices.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const loadedInvoices =
    loadInvoices.data
      ?.invoices ??
    [];

  const invoices =
    statusFilter === "OVERDUE"
      ? loadedInvoices.filter(
          isOverdueInvoice,
        )
      : loadedInvoices;

  const meta =
    loadInvoices.data?.meta;

  const totalItems =
    meta?.total_items ??
    invoices.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const outstandingCount =
    useMemo(
      () =>
        invoices.filter(
          hasOutstandingBalance,
        ).length,
      [invoices],
    );

  const overdueCount =
    useMemo(
      () =>
        countInvoiceStatus(
          invoices,
          "OVERDUE",
        ),
      [invoices],
    );

  const invoicedByCurrency =
    useMemo(
      () =>
        sumMoneyByCurrency(
          invoices.map(
            (invoice) =>
              invoice.total,
          ),
        ),
      [invoices],
    );

  const outstandingByCurrency =
    useMemo(
      () =>
        sumMoneyByCurrency(
          invoices.map(
            (invoice) =>
              invoice.outstanding,
          ),
        ),
      [invoices],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    currency.trim() !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page billing-page">
        <PageHeader
          title="Billing"
          description="Manage invoices and outstanding guest balances."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing billing information."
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
    <div className="page billing-page">
      <PageHeader
        title="Billing"
        description="Track invoiced amounts, amounts applied to invoices, and outstanding balances."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "invoice"
              : "invoices"}
          </Badge>
        }
        actions={
          <Button
            disabled
            title="Invoice creation will be enabled after the billing mutation workflow is verified end to end."
          >
            New invoice
          </Button>
        }
      />

      <section
        className="page-grid page-grid--4"
        aria-label="Billing overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <BillingMetric
          label="Invoices"
          value={String(
            totalItems,
          )}
        />

        <BillingMetric
          label="Outstanding on page"
          value={String(
            outstandingCount,
          )}
          tone={
            outstandingCount > 0
              ? "warning"
              : "neutral"
          }
        />

        <BillingMetric
          label="Overdue on page"
          value={String(
            overdueCount,
          )}
          tone={
            overdueCount > 0
              ? "danger"
              : "neutral"
          }
        />

        <BillingMetric
          label="Currencies on page"
          value={String(
            invoicedByCurrency.length,
          )}
          detail={
            invoicedByCurrency.length >
            0
              ? invoicedByCurrency
                  .map(
                    (amount) =>
                      amount.currency,
                  )
                  .join(", ")
              : "No invoices loaded"
          }
        />
      </section>

      {(invoicedByCurrency.length >
        0 ||
        outstandingByCurrency.length >
          0) ? (
        <FinancialSummary
          invoiced={
            invoicedByCurrency
          }
          outstanding={
            outstandingByCurrency
          }
        />
      ) : null}

      <Card>
        <CardHeader
          title="Invoice directory"
          description="Billing describes financial obligations. Payment provider collections and refunds are tracked separately under Payments."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadInvoices.isLoading &&
                invoices.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="billing-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(12rem, 15rem) minmax(8rem, 11rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Invoice, guest, reservation, or stay"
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
                    .value as InvoiceStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="DRAFT">
                Draft
              </option>

              <option value="ISSUED">
                Issued
              </option>

              <option value="PARTIALLY_PAID">
                Partially paid
              </option>

              <option value="PAID">
                Paid
              </option>

              <option value="OVERDUE">
                Overdue
              </option>

              <option value="VOID">
                Void
              </option>
            </Select>

            <Input
              label="Currency"
              maxLength={3}
              placeholder="ZAR"
              value={currency}
              onChange={(
                event,
              ) => {
                setPage(1);

                setCurrency(
                  event.target.value
                    .toUpperCase()
                    .replace(
                      /[^A-Z]/g,
                      "",
                    )
                    .slice(
                      0,
                      3,
                    ),
                );
              }}
            />
          </div>

          {loadInvoices.isLoading &&
          invoices.length === 0 ? (
            <LoadingState
              message="Loading billing…"
              description="Retrieving property invoices and outstanding balances."
            />
          ) : null}

          {loadInvoices.isError ? (
            <ErrorState
              error={
                loadInvoices.error
              }
              onRetry={
                loadInvoices.retry
              }
            />
          ) : null}

          {loadInvoices.isSuccess &&
          invoices.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching invoices"
                  : "No invoices available"
              }
              description={
                hasFilters
                  ? "No invoices match the current filters."
                  : "There are no billing invoices available for this property."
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
                      setCurrency("");
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {invoices.length > 0 ? (
            <>
              <InvoiceTable
                invoices={
                  invoices
                }
              />

              <BillingPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadInvoices.isLoading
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

interface BillingMetricProps {
  label: string;

  value: string;

  detail?: string;

  tone?:
    | "neutral"
    | "warning"
    | "danger";
}

function BillingMetric({
  label,
  value,
  detail,
  tone = "neutral",
}: BillingMetricProps) {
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
              tone === "warning"
                ? "var(--color-warning-800)"
                : tone ===
                    "danger"
                  ? "var(--color-danger-700)"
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

function FinancialSummary({
  invoiced,
  outstanding,
}: {
  invoiced: ReturnType<
    typeof sumMoneyByCurrency
  >;

  outstanding: ReturnType<
    typeof sumMoneyByCurrency
  >;
}) {
  const currencies =
    Array.from(
      new Set([
        ...invoiced.map(
          (value) =>
            value.currency,
        ),
        ...outstanding.map(
          (value) =>
            value.currency,
        ),
      ]),
    ).sort();

  return (
    <Card
      variant="subtle"
      style={{
        marginBottom: "1rem",
      }}
    >
      <CardHeader
        title="Current page totals"
        description="Currencies remain separate. These totals describe only invoices loaded on the current page."
      />

      <CardBody>
        <div
          style={{
            display: "grid",
            gridTemplateColumns:
              "repeat(auto-fit, minmax(13rem, 1fr))",
            gap: "0.75rem",
          }}
        >
          {currencies.map(
            (
              currencyCode,
            ) => {
              const invoicedAmount =
                invoiced.find(
                  (value) =>
                    value.currency ===
                    currencyCode,
                );

              const outstandingAmount =
                outstanding.find(
                  (value) =>
                    value.currency ===
                    currencyCode,
                );

              return (
                <div
                  key={
                    currencyCode
                  }
                  style={{
                    padding:
                      "0.75rem",
                    border:
                      "1px solid var(--border-color)",
                    borderRadius:
                      "var(--radius-md)",
                    background:
                      "var(--color-white)",
                  }}
                >
                  <div
                    style={{
                      color:
                        "var(--text-muted)",
                      fontSize:
                        "0.68rem",
                      fontWeight:
                        750,
                    }}
                  >
                    {
                      currencyCode
                    }
                  </div>

                  <div
                    style={{
                      marginTop:
                        "0.4rem",
                      fontSize:
                        "0.75rem",
                    }}
                  >
                    Invoiced:{" "}
                    <strong>
                      {invoicedAmount
                        ? formatMoney(
                            invoicedAmount,
                          )
                        : "—"}
                    </strong>
                  </div>

                  <div
                    style={{
                      marginTop:
                        "0.2rem",
                      fontSize:
                        "0.75rem",
                    }}
                  >
                    Outstanding:{" "}
                    <strong>
                      {outstandingAmount
                        ? formatMoney(
                            outstandingAmount,
                          )
                        : "—"}
                    </strong>
                  </div>
                </div>
              );
            },
          )}
        </div>
      </CardBody>
    </Card>
  );
}

function InvoiceTable({
  invoices,
}: {
  invoices:
    readonly Invoice[];
}) {
  return (
    <Table
      caption="Property invoices"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Invoice
          </TableHeaderCell>

          <TableHeaderCell>
            Guest
          </TableHeaderCell>

          <TableHeaderCell>
            Issued
          </TableHeaderCell>

          <TableHeaderCell>
            Due
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Invoiced
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Paid
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Outstanding
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {invoices.map(
          (invoice) => (
            <TableRow
              key={invoice.id}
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
                  {invoiceDisplayNumber(
                    invoice,
                  )}
                </div>

                {invoice.reservation_id ? (
                  <div
                    style={{
                      marginTop:
                        "0.15rem",
                      color:
                        "var(--text-muted)",
                      fontSize:
                        "0.65rem",
                    }}
                  >
                    Reservation:{" "}
                    {
                      invoice.reservation_id
                    }
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                {invoiceGuestName(
                  invoice,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  invoice.issued_at,
                )}
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  invoice.due_at,
                )}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    invoice.status
                  }
                />
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                {formatMoney(
                  invoice.total,
                )}
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                {formatMoney(
                  invoice.paid,
                )}
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                <strong
                  style={{
                    color:
                      hasOutstandingBalance(
                        invoice,
                      )
                        ? "var(--color-warning-800)"
                        : undefined,
                  }}
                >
                  {formatMoney(
                    invoice.outstanding,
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

interface BillingPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function BillingPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: BillingPaginationProps) {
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

function countInvoiceStatus(
  invoices:
    readonly Invoice[],
  expected: string,
): number {
  return invoices.filter(
    (invoice) => {
      if (expected === "OVERDUE") {
        return isOverdueInvoice(invoice);
      }

      return normalizeInvoiceStatus(
        invoice.status,
      ) === expected;
    },
  ).length;
}

function isOverdueInvoice(
  invoice: Invoice,
): boolean {
  const status =
    normalizeInvoiceStatus(
      invoice.status,
    );

  if (
    status !== "ISSUED" &&
    status !== "PARTIALLY_PAID"
  ) {
    return false;
  }

  if (
    !hasOutstandingBalance(invoice) ||
    !invoice.due_at
  ) {
    return false;
  }

  const dueAt =
    Date.parse(invoice.due_at);

  return (
    Number.isFinite(dueAt) &&
    dueAt < Date.now()
  );
}
