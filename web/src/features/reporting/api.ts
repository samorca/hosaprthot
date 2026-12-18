import {
  apiClient,
} from "@/api/client";

import { ApiError } from "@/api/errors";

import type {
  ApiQuery,
  ID,
} from "@/types/api";

import {
  normalizeReportingQuery,
  type DashboardReport,
  type FinancialReport,
  type PropertyReport,
  type ReportingQuery,
  type TrendReport,
} from "@/features/reporting/types";

/**
 * Retrieves the property operational dashboard.
 *
 * Dashboard aggregation belongs on the backend rather than being reconstructed
 * from multiple paginated frontend requests.
 */
export async function getDashboardReport(
  propertyId: ID,
  query?: ReportingQuery,
  signal?: AbortSignal,
): Promise<DashboardReport> {
  const report = await apiClient.get<unknown>(
    dashboardReportPath(
      propertyId,
    ),
    {
      signal,

      query:
        query
          ? reportingQuery(
              normalizeReportingQuery(
                query,
              ),
            )
          : undefined,
    },
  );

  if (!isDashboardReport(report) || report.property_id !== propertyId.trim()) {
    throw new ApiError({
      message: "The dashboard response was invalid. Please try again.",
    });
  }
  return report;
}

/**
 * Retrieves property operational trends across a reporting period.
 *
 * Examples may include:
 *
 *   - reservation volume
 *   - occupancy
 *   - arrivals
 *   - departures
 *
 * Financial trend fields remain subject to stronger backend authorization
 * where applicable.
 */
export async function getTrendReport(
  propertyId: ID,
  query: ReportingQuery,
  signal?: AbortSignal,
): Promise<TrendReport> {
  const normalized =
    normalizeReportingQuery(
      query,
    );

  return apiClient.get<
    TrendReport
  >(
    trendReportPath(
      propertyId,
    ),
    {
      signal,

      query:
        reportingQuery(
          normalized,
        ),
    },
  );
}

/**
 * Retrieves the operational property report.
 *
 * This may combine multiple operational reporting domains into one
 * server-generated response. The browser should not attempt to reproduce this
 * by independently summing paginated feature lists.
 */
export async function getPropertyReport(
  propertyId: ID,
  query: ReportingQuery,
  signal?: AbortSignal,
): Promise<PropertyReport> {
  const normalized =
    normalizeReportingQuery(
      query,
    );

  const report = await apiClient.get<unknown>(
    propertyReportPath(
      propertyId,
    ),
    {
      signal,

      query:
        reportingQuery(
          normalized,
        ),
    },
  );

  if (!isPropertyReport(report) || report.property_id !== propertyId.trim()) {
    throw new ApiError({
      message: "The operational report response was invalid. Please try again.",
    });
  }

  return report;
}

/**
 * Retrieves financial reporting for a property.
 *
 * This endpoint should remain behind the stronger financial reporting
 * permission boundary on the backend.
 */
export async function getFinancialReport(
  propertyId: ID,
  query: ReportingQuery,
  signal?: AbortSignal,
): Promise<FinancialReport> {
  const normalized =
    normalizeReportingQuery(
      query,
    );

  const report = await apiClient.get<unknown>(
    financialReportPath(propertyId),
    {
      signal,
      query: reportingQuery(normalized),
    },
  );

  if (!isFinancialReport(report) || report.property_id !== propertyId.trim()) {
    throw new ApiError({
      message: "The financial report response was invalid. Please try again.",
    });
  }

  return report;
}

function isPropertyReport(value: unknown): value is PropertyReport {
  return isRecord(value) && isDashboardReport(value) &&
    ["occupancy", "reservations", "stays", "housekeeping", "maintenance"].every((section) => value[section] !== undefined) &&
    hasNumericFields(value.rooms, ["total", "available", "occupied", "out_of_service"]);
}

function isDashboardReport(value: unknown): value is DashboardReport {
  if (!isRecord(value) || typeof value.property_id !== "string" ||
      typeof value.generated_at !== "string" || !isRecord(value.period) ||
      typeof value.period.from !== "string" || typeof value.period.to !== "string") {
    return false;
  }
  const fields: Record<string, string[]> = {
    reservations: ["total", "pending", "confirmed", "cancelled"],
    stays: ["total", "checked_in", "checked_out", "in_house"],
    occupancy: ["total_rooms", "occupied_room_nights", "available_room_nights", "occupancy_rate"],
    housekeeping: ["total", "pending", "in_progress", "completed", "cancelled"],
    maintenance: ["total", "open", "in_progress", "resolved", "cancelled"],
  };
  return Object.entries(fields).every(([section, keys]) =>
    value[section] === undefined || hasNumericFields(value[section], keys),
  );
}

function hasNumericFields(value: unknown, keys: readonly string[]): boolean {
  return isRecord(value) && keys.every((key) =>
    typeof value[key] === "number" && Number.isFinite(value[key]),
  );
}

function isFinancialReport(value: unknown): value is FinancialReport {
  if (!isRecord(value) || typeof value.property_id !== "string" ||
      typeof value.generated_at !== "string" || !isRecord(value.period) ||
      typeof value.period.from !== "string" || typeof value.period.to !== "string" ||
      !Array.isArray(value.summaries)) {
    return false;
  }
  return value.summaries.every((summary: unknown) => {
    if (!isRecord(summary) || typeof summary.currency !== "string" ||
        !isRecord(summary.invoices) || !isRecord(summary.payments)) {
      return false;
    }
    const invoices = summary.invoices;
    const payments = summary.payments;
    return typeof invoices.currency === "string" &&
      typeof payments.currency === "string" &&
      ["invoice_count", "invoiced_minor", "paid_minor", "outstanding_minor"]
        .every((key) => Number.isSafeInteger(invoices[key])) &&
      ["successful_payments", "gross_collected_minor", "refunded_minor", "net_collected_minor"]
        .every((key) => Number.isSafeInteger(payments[key]));
  });
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export const reportingApi = {
  dashboard:
    getDashboardReport,

  trend:
    getTrendReport,

  property:
    getPropertyReport,

  financial:
    getFinancialReport,
} as const;

function reportsBasePath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/reports`;
}

function dashboardReportPath(
  propertyId: ID,
): string {
  return `${reportsBasePath(
    propertyId,
  )}/dashboard`;
}

function trendReportPath(
  propertyId: ID,
): string {
  return `${reportsBasePath(
    propertyId,
  )}/trends`;
}

function propertyReportPath(
  propertyId: ID,
): string {
  return `${reportsBasePath(
    propertyId,
  )}/operational`;
}

function financialReportPath(
  propertyId: ID,
): string {
  return `${reportsBasePath(
    propertyId,
  )}/financial`;
}

function reportingQuery(
  query: ReportingQuery,
): ApiQuery {
  const result:
    ApiQuery = {
    from:
      query.from,

    to:
      query.to,
  };

  const interval =
    query.interval?.trim();

  if (interval) {
    result.interval =
      interval;
  }

  return result;
}

function requiredId(
  value: ID,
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
