import {
  useCallback,
  useState,
  type FormEvent,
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
  PageHeader,
} from "@/components/common/PageHeader";

import {
  Badge,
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
  StatCard,
} from "@/components/ui/StatCard";

import {
  reportingApi,
} from "@/features/reporting/api";

import {
  hasConsistentFinancialCurrency,
  type CurrencyFinancialSummary,
  type FinancialReport,
  type PropertyReport,
  type ReportingQuery,
} from "@/features/reporting/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  usePermission,
} from "@/hooks/useAuth";

import {
  formatMoney,
} from "@/lib/money";

import {
  useProperty,
} from "@/hooks/useProperty";

type ReportingPreset =
  | "today"
  | "7-days"
  | "30-days"
  | "custom";

interface ReportingForm {
  preset:
    ReportingPreset;

  from: string;

  to: string;

}

interface ReportingFormErrors {
  from?: string;

  to?: string;
}

export function ReportingPage() {
  const { selectedPropertyId } = useProperty();

  return <ReportingContent key={selectedPropertyId ?? "none"} selectedPropertyId={selectedPropertyId} />;
}

function ReportingContent({ selectedPropertyId }: { selectedPropertyId: string | null }) {
  const navigate =
    useNavigate();

  const canViewFinancial =
    usePermission(
      "reporting.financial.read",
    );

  const [form, setForm] =
    useState<ReportingForm>(
      createDefaultForm,
    );

  const [errors, setErrors] =
    useState<ReportingFormErrors>(
      {},
    );

  const propertyReport =
    useAsync<
      PropertyReport,
      readonly [
        string,
        ReportingQuery,
      ]
    >(
      (
        signal,
        propertyId,
        query,
      ) =>
        reportingApi.property(
          propertyId,
          query,
          signal,
        ),
      {
        keepPreviousData: false,
      },
    );

  const financialReport =
    useAsync<
      FinancialReport,
      readonly [
        string,
        ReportingQuery,
      ]
    >(
      (
        signal,
        propertyId,
        query,
      ) =>
        reportingApi.financial(
          propertyId,
          query,
          signal,
        ),
      {
        keepPreviousData: false,
      },
    );

  const runReport =
    useCallback(
      async (
        query: ReportingQuery,
      ) => {
        if (!selectedPropertyId) {
          return;
        }

        const operations: Array<
          Promise<
            PropertyReport |
              FinancialReport |
              null
          >
        > = [
          propertyReport.execute(
            selectedPropertyId,
            query,
          ),
        ];

        if (canViewFinancial) {
          operations.push(
            financialReport.execute(
              selectedPropertyId,
              query,
            ),
          );
        }

        await Promise.all(
          operations,
        );
      },
      [
        canViewFinancial,
        financialReport.execute,
        propertyReport.execute,
        selectedPropertyId,
      ],
    );

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      const validation =
        validateReportingForm(
          form,
        );

      setErrors(
        validation,
      );

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      await runReport(
        reportingQueryFromForm(
          form,
        ),
      );
    };

  const applyPreset =
    useCallback(
      (
        preset:
          ReportingPreset,
      ) => {
        if (
          preset === "custom"
        ) {
          setForm(
            (current) => ({
              ...current,
              preset,
            }),
          );

          return;
        }

        const range =
          presetRange(
            preset,
          );

        setForm(
          (current) => ({
            ...current,

            preset,

            from:
              toDateInputValue(
                range.from,
              ),

            to:
              toDateInputValue(
                range.to,
              ),
          }),
        );

        setErrors({});
      },
      [],
    );

  const operational =
    propertyReport.data;

  const financial = financialReport.data;

  const loading =
    propertyReport.isLoading ||
    (
      canViewFinancial &&
      financialReport.isLoading
    );

  if (!selectedPropertyId) {
    return (
      <div className="page reporting-page">
        <PageHeader
          title="Reporting"
          description="Operational and financial reporting for Gold Crown Intl properties."
        />

        <EmptyState
          title="Select a property first"
          description="Choose the property whose reports you want to view."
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
    <div className="page reporting-page">
      <PageHeader
        title="Reporting"
        description="Server-generated operational and financial reporting for the selected property."
        context={
          <Badge variant="neutral">
            Server aggregated
          </Badge>
        }
      >
        <form
          onSubmit={
            handleSubmit
          }
          className="reporting-page__filters"
        >
          <Select
            label="Period"
            value={form.preset}
            onChange={(
              event,
            ) => {
              applyPreset(
                event.target
                  .value as ReportingPreset,
              );
            }}
          >
            <option value="today">
              Today
            </option>

            <option value="7-days">
              Last 7 days
            </option>

            <option value="30-days">
              Last 30 days
            </option>

            <option value="custom">
              Custom
            </option>
          </Select>

          <Input
            type="date"
            label="From"
            required
            value={form.from}
            error={
              errors.from
            }
            onChange={(
              event,
            ) => {
              setForm(
                (current) => ({
                  ...current,
                  preset:
                    "custom",
                  from:
                    event.target
                      .value,
                }),
              );

              setErrors(
                (current) => ({
                  ...current,
                  from:
                    undefined,
                }),
              );
            }}
          />

          <Input
            type="date"
            label="To"
            required
            value={form.to}
            error={
              errors.to
            }
            onChange={(
              event,
            ) => {
              setForm(
                (current) => ({
                  ...current,
                  preset:
                    "custom",
                  to:
                    event.target
                      .value,
                }),
              );

              setErrors(
                (current) => ({
                  ...current,
                  to:
                    undefined,
                }),
              );
            }}
          />

          <Button
            type="submit"
            loading={loading}
            loadingLabel="Running…"
          >
            Run report
          </Button>
        </form>
      </PageHeader>

      {propertyReport.isError ? (
        <ErrorState
          error={
            propertyReport.error
          }
          onRetry={
            propertyReport.retry
          }
        />
      ) : null}

      {canViewFinancial &&
      financialReport.isError ? (
        <div
          style={{
            marginTop: "1rem",
          }}
        >
          <ErrorState
            error={
              financialReport.error
            }
            onRetry={
              financialReport.retry
            }
            title="Financial report unavailable"
          />
        </div>
      ) : null}

      {!operational &&
      !propertyReport.isError ? (
        <EmptyState
          title="Choose a reporting period"
          description="Run the report to retrieve server-generated property statistics."
          compact
        />
      ) : null}

      {operational ? (
        <>
          <OperationalOverview
            report={
              operational
            }
          />

          <OperationsDetail
            report={
              operational
            }
          />

          {canViewFinancial && !financialReport.isError ? (
            <FinancialReportSection
              financial={
                financial
              }
            />
          ) : !canViewFinancial ? (
            <Card
              variant="subtle"
              style={{
                marginTop:
                  "1rem",
              }}
            >
              <CardHeader
                title="Financial reporting"
                description="Your current frontend session does not expose the financial reporting permission."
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
                  Financial report access is
                  separate from ordinary
                  operational reporting. The
                  backend remains authoritative
                  even when frontend navigation
                  hides financial information.
                </p>
              </CardBody>
            </Card>
          ) : null}
        </>
      ) : null}
    </div>
  );
}

function OperationalOverview({
  report,
}: {
  report: PropertyReport;
}) {
  const reservations =
    report.reservations;

  const stays =
    report.stays;

  return (
    <section
      className="page-grid page-grid--4"
      aria-label="Operational report overview"
      style={{
        marginTop: "1rem",
      }}
    >
      <StatCard
        label="Occupancy"
        value={
          formatPercentage(
            report.occupancy?.occupancy_rate,
          )
        }
        description="Server-reported occupancy for the selected period."
        tone="info"
      />

      <StatCard
        label="Reservations"
        value={
          reservations
            ?.total ??
          "—"
        }
        description="Reservations represented by the report period."
      />

      <StatCard
        label="Check-ins"
        value={
          stays
            ?.checked_in ??
          "—"
        }
        description="Check-ins recorded in the selected period."
        tone="success"
      />

      <StatCard
        label="In house"
        value={
          stays?.in_house ??
          stays?.checked_in ??
          "—"
        }
        description="Guests represented as currently in house by the report."
        tone="info"
      />
    </section>
  );
}

function OperationsDetail({
  report,
}: {
  report: PropertyReport;
}) {
  const dashboard = report;

  return (
    <section
      className="page-grid page-grid--2"
      style={{
        marginTop: "1rem",
      }}
    >
      <Card>
        <CardHeader
          title="Rooms and reservations"
          description="Operational totals are calculated by the reporting service."
        />

        <CardBody>
          <ReportRow
            label="Rooms"
            value={
              dashboard
                ?.rooms
                ?.total
            }
          />

          <ReportRow
            label="Available rooms"
            value={
              dashboard
                ?.rooms
                ?.available
            }
          />

          <ReportRow
            label="Occupied rooms"
            value={
              dashboard
                ?.rooms
                ?.occupied
            }
          />

          <ReportRow
            label="Out of service"
            value={
              dashboard
                ?.rooms
                ?.out_of_service
            }
          />

          <ReportRow
            label="Confirmed reservations"
            value={
              dashboard
                ?.reservations
                ?.confirmed
            }
          />

          <ReportRow
            label="Check-outs"
            value={
              dashboard
                ?.stays
                ?.checked_out
            }
          />
        </CardBody>
      </Card>

      <Card>
        <CardHeader
          title="Operations workload"
          description="Housekeeping and maintenance reporting."
        />

        <CardBody>
          <ReportRow
            label="Housekeeping pending"
            value={
              dashboard
                ?.housekeeping
                ?.pending
            }
          />

          <ReportRow
            label="Housekeeping in progress"
            value={
              dashboard
                ?.housekeeping
                ?.in_progress
            }
          />

          <ReportRow
            label="Housekeeping completed"
            value={
              dashboard
                ?.housekeeping
                ?.completed
            }
          />

          <ReportRow
            label="Maintenance open"
            value={
              dashboard
                ?.maintenance
                ?.open
            }
          />

          <ReportRow
            label="Maintenance in progress"
            value={
              dashboard
                ?.maintenance
                ?.in_progress
            }
          />

          <ReportRow
            label="Maintenance resolved"
            value={
              dashboard
                ?.maintenance
                ?.resolved
            }
          />
        </CardBody>
      </Card>
    </section>
  );
}

function FinancialReportSection({
  financial,
}: {
  financial:
    | FinancialReport
    | null;
}) {
  if (!financial) {
    return (
      <Card
        style={{
          marginTop: "1rem",
        }}
      >
        <CardHeader
          title="Financial reporting"
          description="No financial projection was returned."
        />

        <CardBody>
          <p
            style={{
              margin: 0,
              color:
                "var(--text-muted)",
              fontSize:
                "0.78rem",
            }}
          >
            Run the report again or review the
            financial reporting API response.
          </p>
        </CardBody>
      </Card>
    );
  }

  return (
    <Card
      style={{
        marginTop: "1rem",
      }}
    >
      <CardHeader
        title="Financial reporting"
        description="Invoice obligations and actual collections remain distinct and currency-specific."
      />

      <CardBody>
        {financial.summaries.length === 0 ? (
          <EmptyState
            title="No financial totals"
            description="The report returned no currency-specific financial totals for this period."
            compact
          />
        ) : (
          <div
            style={{
              display: "grid",
              gridTemplateColumns:
                "repeat(auto-fit, minmax(16rem, 1fr))",
              gap: "0.75rem",
            }}
          >
            {financial.summaries.map(
              (
                summary,
              ) => (
                <CurrencyReport
                  key={
                    summary.currency
                  }
                  summary={
                    summary
                  }
                />
              ),
            )}
          </div>
        )}
      </CardBody>
    </Card>
  );
}

function CurrencyReport({
  summary,
}: {
  summary:
    CurrencyFinancialSummary;
}) {
  const consistent =
    hasConsistentFinancialCurrency(
      summary,
    );

  return (
    <div
      style={{
        padding: "1rem",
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
          display: "flex",
          alignItems: "center",
          justifyContent:
            "space-between",
          gap: "0.75rem",
          marginBottom:
            "0.7rem",
        }}
      >
        <strong>
          {summary.currency
            .trim()
            .toUpperCase()}
        </strong>

        {!consistent ? (
          <Badge variant="danger">
            Currency mismatch
          </Badge>
        ) : null}
      </div>

      <FinancialRow
        label="Invoiced"
        value={
          {currency: summary.invoices.currency, minor: summary.invoices.invoiced_minor}
        }
      />

      <FinancialRow
        label="Paid against invoices"
        value={
          {currency: summary.invoices.currency, minor: summary.invoices.paid_minor}
        }
      />

      <FinancialRow
        label="Outstanding"
        value={
          {currency: summary.invoices.currency, minor: summary.invoices.outstanding_minor}
        }
      />

      <FinancialRow
        label="Gross collections"
        value={
          {currency: summary.payments.currency, minor: summary.payments.gross_collected_minor}
        }
      />

      <FinancialRow
        label="Refunded"
        value={
          {currency: summary.payments.currency, minor: summary.payments.refunded_minor}
        }
      />

      <FinancialRow
        label="Net collections"
        value={
          {currency: summary.payments.currency, minor: summary.payments.net_collected_minor}
        }
        strong
      />
    </div>
  );
}

function FinancialRow({
  label,
  value,
  strong = false,
}: {
  label: string;

  value:
    { currency: string; minor: number };

  strong?: boolean;
}) {
  const formatted =
    formatMoney(value);

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent:
          "space-between",
        gap: "1rem",
        padding:
          "0.35rem 0",
        borderBottom:
          "1px solid var(--border-color)",
        fontSize:
          "0.76rem",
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
          {formatted}
        </strong>
      ) : (
        <span>
          {formatted}
        </span>
      )}
    </div>
  );
}

function ReportRow({
  label,
  value,
}: {
  label: string;

  value:
    | number
    | undefined;
}) {
  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent:
          "space-between",
        gap: "1rem",
        padding:
          "0.45rem 0",
        borderBottom:
          "1px solid var(--border-color)",
        fontSize:
          "0.78rem",
      }}
    >
      <span
        style={{
          color:
            "var(--text-secondary)",
        }}
      >
        {label}
      </span>

      <strong>
        {value ?? "—"}
      </strong>
    </div>
  );
}

function formatPercentage(
  value:
    | number
    | undefined,
): string {
  if (
    value === undefined ||
    !Number.isFinite(value)
  ) {
    return "—";
  }

  return `${value.toLocaleString(
    "en-ZA",
    {
      maximumFractionDigits:
        1,
    },
  )}%`;
}

function createDefaultForm():
  ReportingForm {
  const range =
    presetRange(
      "7-days",
    );

  return {
    preset: "7-days",

    from:
      toDateInputValue(
        range.from,
      ),

    to:
      toDateInputValue(
        range.to,
      ),

  };
}

function validateReportingForm(
  form: ReportingForm,
): ReportingFormErrors {
  const result:
    ReportingFormErrors = {};

  const from =
    parseDateInput(
      form.from,
    );

  const to =
    parseDateInput(
      form.to,
    );

  if (!from) {
    result.from =
      "Start date is required.";
  }

  if (!to) {
    result.to =
      "End date is required.";
  }

  if (
    from &&
    to &&
    to.getTime() <
      from.getTime()
  ) {
    result.to =
      "End date must be on or after the start date.";
  }

  return result;
}

function reportingQueryFromForm(
  form: ReportingForm,
): ReportingQuery {
  const from =
    parseDateInput(
      form.from,
    );

  const to =
    parseDateInput(
      form.to,
    );

  if (
    !from ||
    !to
  ) {
    throw new Error(
      "A valid reporting period is required.",
    );
  }

  from.setHours(
    0,
    0,
    0,
    0,
  );

  to.setHours(
    23,
    59,
    59,
    999,
  );

  return {
    from:
      from.toISOString(),

    to:
      to.toISOString(),

  };
}

function presetRange(
  preset:
    Exclude<
      ReportingPreset,
      "custom"
    >,
): {
  from: Date;
  to: Date;
} {
  const to =
    new Date();

  const from =
    new Date(to);

  switch (preset) {
    case "today":
      break;

    case "7-days":
      from.setDate(
        from.getDate() - 6,
      );
      break;

    case "30-days":
      from.setDate(
        from.getDate() - 29,
      );
      break;
  }

  return {
    from,
    to,
  };
}

function parseDateInput(
  value: string,
): Date | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})$/.exec(
      value,
    );

  if (!match) {
    return null;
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
    return null;
  }

  return result;
}

function toDateInputValue(
  value: Date,
): string {
  const year =
    value.getFullYear();

  const month =
    String(
      value.getMonth() + 1,
    ).padStart(
      2,
      "0",
    );

  const day =
    String(
      value.getDate(),
    ).padStart(
      2,
      "0",
    );

  return `${year}-${month}-${day}`;
}
