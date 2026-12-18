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
  paymentsApi,
} from "@/features/payments/api";

import {
  isFailedPayment,
  isSuccessfulPayment,
  normalizePaymentStatus,
  paymentDisplayReference,
  paymentMethodDisplay,
  paymentNetAmount,
  type Payment,
} from "@/features/payments/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDateTime,
} from "@/lib/date";

import {
  formatMoney,
  sumMoneyByCurrency,
} from "@/lib/money";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type PaymentStatusFilter =
  | ""
  | "PENDING"
  | "PROCESSING"
  | "SUCCEEDED"
  | "FAILED"
  | "CANCELLED"
  | "PARTIALLY_REFUNDED"
  | "REFUNDED";

type PaymentMethodFilter =
  | ""
  | "CARD"
  | "CASH"
  | "BANK_TRANSFER"
  | "MOBILE"
  | "VOUCHER"
  | "OTHER";

export function PaymentsPage() {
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
    useState<PaymentStatusFilter>(
      "",
    );

  const [
    methodFilter,
    setMethodFilter,
  ] =
    useState<PaymentMethodFilter>(
      "",
    );

  const [currency, setCurrency] =
    useState("");

  const loadPayments =
    useAsync<
      Awaited<
        ReturnType<
          typeof paymentsApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        PaymentStatusFilter,
        PaymentMethodFilter,
        string,
      ]
    >(
      (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
        requestedMethod,
        requestedCurrency,
      ) =>
        paymentsApi.list(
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

            method:
              requestedMethod ||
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

      void loadPayments.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
        methodFilter,
        currency,
      );
    }, [
      currency,
      loadPayments.execute,
      methodFilter,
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
          void loadPayments.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
            methodFilter,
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
    loadPayments.execute,
    methodFilter,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const payments =
    loadPayments.data
      ?.payments ??
    [];

  const meta =
    loadPayments.data?.meta;

  const totalItems =
    meta?.total_items ??
    payments.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const successfulCount =
    useMemo(
      () =>
        payments.filter(
          isSuccessfulPayment,
        ).length,
      [payments],
    );

  const failedCount =
    useMemo(
      () =>
        payments.filter(
          isFailedPayment,
        ).length,
      [payments],
    );

  const processingCount =
    useMemo(
      () =>
        countPaymentStatus(
          payments,
          "PROCESSING",
        ) +
        countPaymentStatus(
          payments,
          "PENDING",
        ),
      [payments],
    );

  /**
   * These are current-page totals only.
   *
   * Property-wide authoritative financial totals belong to the reporting API.
   */
  const grossByCurrency =
    useMemo(
      () =>
        sumMoneyByCurrency(
          payments
            .filter(
              isSuccessfulPayment,
            )
            .map(
              (payment) =>
                payment.amount,
            ),
        ),
      [payments],
    );

  const refundedByCurrency =
    useMemo(
      () =>
        sumMoneyByCurrency(
          payments
            .map(
              (payment) =>
                payment.refunded_amount,
            )
            .filter(
              (
                amount,
              ): amount is NonNullable<
                Payment["refunded_amount"]
              > =>
                amount !==
                undefined,
            ),
        ),
      [payments],
    );

  const netByCurrency =
    useMemo(
      () =>
        sumMoneyByCurrency(
          payments
            .filter(
              isSuccessfulPayment,
            )
            .map(
              paymentNetAmount,
            ),
        ),
      [payments],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "" ||
    methodFilter !== "" ||
    currency.trim() !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page payments-page">
        <PageHeader
          title="Payments"
          description="Track collection attempts, successful payments, failures, and refunds."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property before viewing payment activity."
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
    <div className="page payments-page">
      <PageHeader
        title="Payments"
        description="Track actual property collection and refund activity independently from invoice obligations."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "payment"
              : "payments"}
          </Badge>
        }
        actions={
          <Button
            disabled
            title="Payment initiation will be enabled after the payment-provider workflow is verified end to end."
          >
            Record payment
          </Button>
        }
      />

      <section
        className="page-grid page-grid--4"
        aria-label="Payment overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <PaymentMetric
          label="Payments"
          value={totalItems}
        />

        <PaymentMetric
          label="Successful on page"
          value={successfulCount}
          tone="success"
        />

        <PaymentMetric
          label="Processing / pending"
          value={processingCount}
          tone={
            processingCount > 0
              ? "info"
              : "neutral"
          }
        />

        <PaymentMetric
          label="Failed on page"
          value={failedCount}
          tone={
            failedCount > 0
              ? "danger"
              : "neutral"
          }
        />
      </section>

      {(grossByCurrency.length >
        0 ||
        refundedByCurrency.length >
          0 ||
        netByCurrency.length >
          0) ? (
        <PaymentSummary
          gross={
            grossByCurrency
          }
          refunded={
            refundedByCurrency
          }
          net={
            netByCurrency
          }
        />
      ) : null}

      <Card>
        <CardHeader
          title="Payment activity"
          description="Only safe provider references and masked payment-method descriptions should appear in this view."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadPayments.isLoading &&
                payments.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="payments-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) repeat(3, minmax(9rem, 13rem))",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Transaction, invoice, or reservation"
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
                    .value as PaymentStatusFilter,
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

              <option value="SUCCEEDED">
                Succeeded
              </option>

              <option value="FAILED">
                Failed
              </option>

              <option value="PARTIALLY_REFUNDED">
                Partially refunded
              </option>

              <option value="REFUNDED">
                Refunded
              </option>

              <option value="CANCELLED">
                Cancelled
              </option>
            </Select>

            <Select
              label="Method"
              value={methodFilter}
              onChange={(
                event,
              ) => {
                setPage(1);

                setMethodFilter(
                  event.target
                    .value as PaymentMethodFilter,
                );
              }}
            >
              <option value="">
                All methods
              </option>

              <option value="CARD">
                Card
              </option>

              <option value="CASH">
                Cash
              </option>

              <option value="BANK_TRANSFER">
                Bank transfer
              </option>

              <option value="MOBILE">
                Mobile
              </option>

              <option value="VOUCHER">
                Voucher
              </option>

              <option value="OTHER">
                Other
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

          {loadPayments.isLoading &&
          payments.length === 0 ? (
            <LoadingState
              message="Loading payments…"
              description="Retrieving property payment activity."
            />
          ) : null}

          {loadPayments.isError ? (
            <ErrorState
              error={
                loadPayments.error
              }
              onRetry={
                loadPayments.retry
              }
            />
          ) : null}

          {loadPayments.isSuccess &&
          payments.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching payments"
                  : "No payment activity"
              }
              description={
                hasFilters
                  ? "No payments match the current filters."
                  : "There is no payment activity available for this property."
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
                      setMethodFilter(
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

          {payments.length > 0 ? (
            <>
              <PaymentTable
                payments={
                  payments
                }
              />

              <PaymentPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadPayments.isLoading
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

interface PaymentMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "danger";
}

function PaymentMetric({
  label,
  value,
  tone = "neutral",
}: PaymentMetricProps) {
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

function PaymentSummary({
  gross,
  refunded,
  net,
}: {
  gross: ReturnType<
    typeof sumMoneyByCurrency
  >;

  refunded: ReturnType<
    typeof sumMoneyByCurrency
  >;

  net: ReturnType<
    typeof sumMoneyByCurrency
  >;
}) {
  const currencies =
    Array.from(
      new Set([
        ...gross.map(
          (value) =>
            value.currency,
        ),
        ...refunded.map(
          (value) =>
            value.currency,
        ),
        ...net.map(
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
        title="Current page collections"
        description="Gross, refunds, and net collections remain separated by currency. Property-wide totals belong to Reporting."
      />

      <CardBody>
        <div
          style={{
            display: "grid",
            gridTemplateColumns:
              "repeat(auto-fit, minmax(14rem, 1fr))",
            gap: "0.75rem",
          }}
        >
          {currencies.map(
            (
              currencyCode,
            ) => {
              const grossAmount =
                findCurrency(
                  gross,
                  currencyCode,
                );

              const refundAmount =
                findCurrency(
                  refunded,
                  currencyCode,
                );

              const netAmount =
                findCurrency(
                  net,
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

                  <SummaryLine
                    label="Gross"
                    value={
                      grossAmount
                        ? formatMoney(
                            grossAmount,
                          )
                        : "—"
                    }
                  />

                  <SummaryLine
                    label="Refunded"
                    value={
                      refundAmount
                        ? formatMoney(
                            refundAmount,
                          )
                        : "—"
                    }
                  />

                  <SummaryLine
                    label="Net"
                    value={
                      netAmount
                        ? formatMoney(
                            netAmount,
                          )
                        : "—"
                    }
                    strong
                  />
                </div>
              );
            },
          )}
        </div>
      </CardBody>
    </Card>
  );
}

function SummaryLine({
  label,
  value,
  strong = false,
}: {
  label: string;

  value: string;

  strong?: boolean;
}) {
  return (
    <div
      style={{
        display: "flex",
        justifyContent:
          "space-between",
        gap: "1rem",
        marginTop: "0.35rem",
        fontSize: "0.75rem",
      }}
    >
      <span
        style={{
          color:
            "var(--text-muted)",
        }}
      >
        {label}
      </span>

      {strong ? (
        <strong>
          {value}
        </strong>
      ) : (
        <span>
          {value}
        </span>
      )}
    </div>
  );
}

function PaymentTable({
  payments,
}: {
  payments:
    readonly Payment[];
}) {
  return (
    <Table
      caption="Property payment activity"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Payment
          </TableHeaderCell>

          <TableHeaderCell>
            Method
          </TableHeaderCell>

          <TableHeaderCell>
            Invoice
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell>
            Processed
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Amount
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Refunded
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Net
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {payments.map(
          (payment) => {
            const net =
              paymentNetAmount(
                payment,
              );

            return (
              <TableRow
                key={
                  payment.id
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
                    {paymentDisplayReference(
                      payment,
                    )}
                  </div>

                  {payment.failure_message ? (
                    <div
                      style={{
                        maxWidth:
                          "22rem",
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
                        payment.failure_message
                      }
                    </div>
                  ) : null}
                </TableCell>

                <TableCell>
                  {paymentMethodDisplay(
                    payment,
                  )}
                </TableCell>

                <TableCell
                  noWrap
                >
                  {payment.invoice_id ||
                    "—"}
                </TableCell>

                <TableCell>
                  <StatusBadge
                    status={
                      payment.status
                    }
                  />
                </TableCell>

                <TableCell
                  noWrap
                >
                  {formatDateTime(
                    payment.processed_at ??
                      payment.created_at,
                  )}
                </TableCell>

                <TableCell
                  align="right"
                  noWrap
                >
                  {formatMoney(
                    payment.amount,
                  )}
                </TableCell>

                <TableCell
                  align="right"
                  noWrap
                >
                  {formatMoney(
                    payment.refunded_amount,
                  )}
                </TableCell>

                <TableCell
                  align="right"
                  noWrap
                >
                  <strong>
                    {formatMoney(
                      net,
                    )}
                  </strong>
                </TableCell>
              </TableRow>
            );
          },
        )}
      </TableBody>
    </Table>
  );
}

interface PaymentPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function PaymentPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: PaymentPaginationProps) {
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

function countPaymentStatus(
  payments:
    readonly Payment[],
  expected: string,
): number {
  return payments.filter(
    (payment) =>
      normalizePaymentStatus(
        payment.status,
      ) === expected,
  ).length;
}

function findCurrency(
  values: ReturnType<
    typeof sumMoneyByCurrency
  >,
  currency: string,
) {
  return values.find(
    (value) =>
      value.currency ===
      currency,
  );
}

function metricColor(
  tone:
    PaymentMetricProps["tone"],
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
