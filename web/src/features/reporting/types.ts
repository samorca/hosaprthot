import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Reporting period supplied to property report endpoints.
 */
export interface ReportingPeriod {
  from: RFC3339Timestamp;

  to: RFC3339Timestamp;
}

/**
 * Dashboard projection for one property.
 *
 * These figures should come from server-side reporting queries rather than
 * being reconstructed independently from multiple paginated browser requests.
 */
export interface DashboardReport {
  property_id: ID;
  generated_at: RFC3339Timestamp;
  period: ReportingPeriod;
  occupancy?: PropertyReport["occupancy"];
  reservations?: Required<Pick<ReservationSummary, "total" | "pending" | "confirmed" | "cancelled">>;
  stays?: Required<Pick<StaySummary, "total" | "checked_in" | "checked_out" | "in_house">>;
  housekeeping?: Required<Pick<HousekeepingSummary, "total" | "pending" | "in_progress" | "completed">> & { cancelled: number };
  maintenance?: Required<Pick<MaintenanceSummary, "total" | "open" | "in_progress" | "resolved">> & { cancelled: number };
}

/**
 * Room inventory summary.
 */
export interface RoomSummary {
  total: number;

  available?: number;

  occupied?: number;

  dirty?: number;

  cleaning?: number;

  inspecting?: number;

  out_of_service?: number;

  /**
   * Occupancy percentage as supplied by the reporting service.
   *
   * Do not independently reinterpret its denominator in the browser.
   */
  occupancy_percentage?: number;
}

/**
 * Reservation report summary.
 */
export interface ReservationSummary {
  total: number;

  pending?: number;

  confirmed?: number;

  cancelled?: number;

  checked_in?: number;

  checked_out?: number;

  no_show?: number;

  arrivals?: number;

  departures?: number;
}

/**
 * Stay/occupancy report summary.
 */
export interface StaySummary {
  total?: number;

  expected?: number;

  in_house?: number;

  checked_in?: number;

  checked_out?: number;
}

/**
 * Housekeeping operational summary.
 */
export interface HousekeepingSummary {
  total?: number;

  pending?: number;

  assigned?: number;

  in_progress?: number;

  inspection_required?: number;

  completed?: number;

  urgent?: number;
}

/**
 * Maintenance operational summary.
 */
export interface MaintenanceSummary {
  total?: number;

  open?: number;

  assigned?: number;

  in_progress?: number;

  on_hold?: number;

  resolved?: number;

  closed?: number;

  urgent?: number;
}

/**
 * Currency-specific financial totals.
 *
 * Values in different currencies must not be merged unless a separate
 * currency-conversion policy explicitly defines that operation.
 */
export interface CurrencyFinancialSummary {
  currency: string;

  invoices: {
    currency: string;
    invoice_count: number;
    invoiced_minor: number;
    paid_minor: number;
    outstanding_minor: number;
  };

  payments: {
    currency: string;
    successful_payments: number;
    gross_collected_minor: number;
    refunded_minor: number;
    net_collected_minor: number;
  };
}

/**
 * Financial reporting projection.
 */
export interface FinancialReport {
  property_id: ID;
  period: ReportingPeriod;
  generated_at: RFC3339Timestamp;
  summaries:
    CurrencyFinancialSummary[];
}

/**
 * One time-bucket in a reporting trend.
 *
 * The bucket label may represent a day, week, or month depending on the
 * backend report endpoint.
 */
export interface ReportingTrendPoint {
  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  label?: string;

  reservations?: number;

  occupancy_percentage?: number;

  arrivals?: number;

  departures?: number;

  /**
   * Revenue values remain currency-specific.
   */
  financial?:
    CurrencyFinancialSummary[];
}

/**
 * Property trend report.
 */
export interface TrendReport {
  property_id: ID;

  period: ReportingPeriod;

  interval?: string;

  generated_at?: RFC3339Timestamp;

  points:
    ReportingTrendPoint[];
}

/**
 * Full property report composed from multiple operational projections.
 */
export interface PropertyReport {
  property_id: ID;

  generated_at: RFC3339Timestamp;
  period: ReportingPeriod;
  rooms: RoomSummary;
  reservations: ReservationSummary;
  stays: StaySummary;
  occupancy: {
    total_rooms: number;
    occupied_room_nights: number;
    available_room_nights: number;
    occupancy_rate: number;
  };
  housekeeping: HousekeepingSummary;
  maintenance: MaintenanceSummary;
}

/**
 * Query input shared by reporting endpoints.
 */
export interface ReportingQuery {
  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  interval?: string;
}

/**
 * Normalizes and validates a report period before transport.
 *
 * Maximum supported report range remains a backend policy.
 */
export function normalizeReportingQuery(
  input: ReportingQuery,
): ReportingQuery {
  const from =
    requiredString(
      input.from,
      "Report start",
    );

  const to =
    requiredString(
      input.to,
      "Report end",
    );

  const fromDate =
    new Date(from);

  const toDate =
    new Date(to);

  if (
    Number.isNaN(
      fromDate.getTime(),
    ) ||
    Number.isNaN(
      toDate.getTime(),
    )
  ) {
    throw new Error(
      "Reporting period contains an invalid date.",
    );
  }

  if (
    toDate.getTime() <=
    fromDate.getTime()
  ) {
    throw new Error(
      "Report end must be after report start.",
    );
  }

  const result:
    ReportingQuery = {
    from,
    to,
  };

  const interval =
    input.interval
      ?.trim()
      .toLowerCase();

  if (interval) {
    result.interval =
      interval;
  }

  return result;
}

/**
 * Returns one currency summary without ever falling back to another currency.
 */
export function financialSummaryForCurrency(
  summary:
    | FinancialReport
    | null
    | undefined,
  currency: string,
):
  | CurrencyFinancialSummary
  | undefined {
  const normalized =
    currency
      .trim()
      .toUpperCase();

  if (!normalized) {
    return undefined;
  }

  return summary
    ?.summaries
    .find(
      (item) =>
        item.currency
          .trim()
          .toUpperCase() ===
        normalized,
    );
}

/**
 * Returns the currencies represented by a financial report.
 */
export function reportingCurrencies(
  summary:
    | FinancialReport
    | null
    | undefined,
): string[] {
  if (!summary) {
    return [];
  }

  return Array.from(
    new Set(
      summary.summaries
        .map(
          (item) =>
            item.currency
              .trim()
              .toUpperCase(),
        )
        .filter(Boolean),
    ),
  ).sort();
}

/**
 * Verifies that the invoice and payment currencies match the summary.
 *
 * The backend/database remain authoritative, but this prevents silently
 * presenting inconsistent transport data.
 */
export function hasConsistentFinancialCurrency(
  summary:
    CurrencyFinancialSummary,
): boolean {
  const expected =
    summary.currency
      .trim()
      .toUpperCase();

  if (!expected) {
    return false;
  }

  return [summary.invoices.currency, summary.payments.currency].every(
    (currency) => currency.trim().toUpperCase() === expected,
  );
}

function requiredString(
  value: string,
  label: string,
): string {
  const normalized =
    value.trim();

  if (!normalized) {
    throw new Error(
      `${label} is required.`,
    );
  }

  return normalized;
}
