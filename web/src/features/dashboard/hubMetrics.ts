import { hasPermission, type WorkspaceId } from "@/features/dashboard/workspaces";
import type { AuthProperty, AuthUser } from "@/features/auth/types";
import type { DashboardReport, FinancialReport } from "@/features/reporting/types";
import { formatMoney } from "@/lib/money";

export function operationalHubMetrics(
  user: AuthUser | null,
  property: AuthProperty | null,
  report: DashboardReport,
): Partial<Record<WorkspaceId, string[]>> {
  if (!property || report.property_id !== property.id) return {};
  const metrics: Partial<Record<WorkspaceId, string[]>> = {};
  if (report.reservations && hasPermission(user, property, "reservation.read")) {
    metrics["front-desk"] = [`${report.reservations.total} reservations created today`];
  }
  const operations: string[] = [];
  if (report.housekeeping && hasPermission(user, property, "housekeeping.team.read")) {
    operations.push(`Cleaning tasks created today still waiting: ${report.housekeeping.pending}`);
  }
  if (report.maintenance && hasPermission(user, property, "maintenance.read")) {
    operations.push(`Work orders created today still open: ${report.maintenance.open}`);
  }
  if (operations.length) metrics.operations = operations;
  return metrics;
}

export function financialHubMetrics(report: FinancialReport): string[] {
  const collections = report.summaries
    .filter((summary) => summary.payments.successful_payments > 0)
    .map((summary) => formatMoney({
      currency: summary.payments.currency,
      minor: summary.payments.gross_collected_minor,
    }));
  return collections.length
    ? [`Gross payments received today: ${collections.join(" · ")}`]
    : ["No payments received today"];
}
