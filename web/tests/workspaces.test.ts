import assert from "node:assert/strict";
import test from "node:test";

import type { AuthProperty, AuthUser } from "../src/features/auth/types";
import { formatHubClock } from "../src/features/dashboard/hubClock";
import { financialHubMetrics, operationalHubMetrics } from "../src/features/dashboard/hubMetrics";
import { canOpenWorkspace, visibleWorkspaceItems, workspaces, workspaceFromLocation } from "../src/features/dashboard/workspaces";
import { getDashboardReport } from "../src/features/reporting/api";
import type { DashboardReport, FinancialReport } from "../src/features/reporting/types";

const user: AuthUser = { id: "user", email: "demo@example.test", first_name: "Demo", last_name: "User" };
const property = (role: string, permissions: string[], name = "Gold Crown Demo Showcase"): AuthProperty => ({
  id: "property", name, timezone: "Africa/Johannesburg", role, permissions,
});
const visibleIds = (selected: AuthProperty) => workspaces
  .filter((workspace) => canOpenWorkspace({ ...user, properties: [selected] }, selected, workspace))
  .map((workspace) => workspace.id);

test("staff see role-appropriate workspaces even when their permissions overlap", () => {
  const receptionist = property("RECEPTIONIST", ["reservation.read", "housekeeping.read", "payment.read", "invoice.read"]);
  const cleaner = property("HOUSEKEEPER", ["housekeeping.read", "room.read"]);
  const accountant = property("FINANCE_MANAGER", ["invoice.read", "payment.read", "report.read"]);
  const propertyStaff = property("PROPERTY_STAFF", ["property.read", "room.read"]);
  assert.deepEqual(visibleIds(receptionist), ["front-desk"]);
  assert.deepEqual(visibleIds(cleaner), ["operations"]);
  assert.deepEqual(visibleIds(accountant), ["finance", "analytics"]);
  assert.deepEqual(visibleIds(propertyStaff), ["operations"]);
});

test("owners and platform administrators see all seven workspaces without bypassing item permissions", () => {
  for (const selected of [
    property("RECEPTIONIST", ["organization.owner.manage", "reservation.read"]),
    property("Administrator", ["organization.create", "reservation.read"]),
  ]) {
    const currentUser = { ...user, properties: [selected] };
    assert.equal(visibleIds(selected).length, 7);
    const finance = workspaces.find((workspace) => workspace.id === "finance")!;
    assert.equal(visibleWorkspaceItems(currentUser, selected, finance).some((item) => item.path === "/payments"), false);
  }
});

test("demo entries only appear on the demo property and only in accessible workspaces", () => {
  const frontDesk = workspaces.find((workspace) => workspace.id === "front-desk")!;
  const demo = property("RECEPTIONIST", ["reservation.read"]);
  const normal = property("RECEPTIONIST", ["reservation.read"], "Actual Hotel");
  assert.equal(visibleWorkspaceItems({ ...user, properties: [demo] }, demo, frontDesk).some((item) => item.demo), true);
  assert.equal(visibleWorkspaceItems({ ...user, properties: [normal] }, normal, frontDesk).some((item) => item.demo), false);
  const finance = workspaces.find((workspace) => workspace.id === "finance")!;
  assert.deepEqual(visibleWorkspaceItems({ ...user, properties: [demo] }, demo, finance), []);
});

test("workspace context follows selected workspace and rejects unrelated query values", () => {
  assert.equal(workspaceFromLocation("/reporting", "?workspace=finance")?.id, "finance");
  assert.equal(workspaceFromLocation("/reporting", "?workspace=operations")?.id, "finance");
  assert.equal(workspaceFromLocation("/workspaces/marketing/demo/promotions", "")?.id, "marketing");
});

test("hub clock uses the selected property's local date and greeting", () => {
  const instant = new Date("2026-12-15T22:30:45Z");
  assert.deepEqual(formatHubClock(instant, "Africa/Johannesburg"), {
    time: "00:30:45", date: "Wednesday, 16 December 2026", greeting: "Good morning",
  });
  assert.deepEqual(formatHubClock(instant, "America/New_York"), {
    time: "17:30:45", date: "Tuesday, 15 December 2026", greeting: "Good afternoon",
  });
  assert.equal(formatHubClock(instant, "Invalid/Timezone"), null);
});

const report: DashboardReport = {
  property_id: "property", generated_at: "2026-12-15T12:00:00Z",
  period: { from: "2026-12-14T22:00:00Z", to: "2026-12-15T21:59:59Z" },
  reservations: { total: 8, pending: 2, confirmed: 5, cancelled: 1 },
  occupancy: { total_rooms: 12, occupied_room_nights: 6, available_room_nights: 12, occupancy_rate: 50 },
  stays: { total: 2, checked_in: 2, checked_out: 0, in_house: 2 },
  housekeeping: { total: 6, pending: 3, in_progress: 1, completed: 2, cancelled: 0 },
  maintenance: { total: 3, open: 1, in_progress: 1, resolved: 1, cancelled: 0 },
};

test("hub metrics use the selected property's real report and permitted work areas", () => {
  const receptionist = property("RECEPTIONIST", ["reservation.read"]);
  const cleaner = property("HOUSEKEEPER", ["housekeeping.read"]);
  const manager = property("OPERATIONS_MANAGER", ["housekeeping.team.read", "maintenance.read"]);
  assert.deepEqual(operationalHubMetrics({ ...user, properties: [receptionist] }, receptionist, report), {
    "front-desk": ["8 reservations created today"],
  });
  assert.deepEqual(operationalHubMetrics({ ...user, properties: [cleaner] }, cleaner, report), {});
  assert.deepEqual(operationalHubMetrics({ ...user, properties: [manager] }, manager, report), {
    operations: ["Cleaning tasks created today still waiting: 3", "Work orders created today still open: 1"],
  });
  assert.deepEqual(operationalHubMetrics(user, { ...manager, id: "another" }, report), {});
});

test("finance hub keeps currencies separate and reports no payments honestly", () => {
  const financial: FinancialReport = {
    property_id: "property", generated_at: report.generated_at, period: report.period,
    summaries: [
      { currency: "ZAR", invoices: { currency: "ZAR", invoice_count: 1, invoiced_minor: 10000, paid_minor: 10000, outstanding_minor: 0 },
        payments: { currency: "ZAR", successful_payments: 1, gross_collected_minor: 10000, refunded_minor: 0, net_collected_minor: 10000 } },
      { currency: "USD", invoices: { currency: "USD", invoice_count: 1, invoiced_minor: 0, paid_minor: 0, outstanding_minor: 0 },
        payments: { currency: "USD", successful_payments: 1, gross_collected_minor: 2500, refunded_minor: 0, net_collected_minor: 2500 } },
    ],
  };
  const result = financialHubMetrics(financial).join(" ");
  assert.match(result, /100/);
  assert.match(result, /25/);
  assert.match(result, /·/);
  assert.deepEqual(financialHubMetrics({ ...financial, summaries: [] }), ["No payments received today"]);
});

test("dashboard API accepts omitted unauthorized sections but rejects malformed or mismatched data", async (t) => {
  t.mock.method(globalThis, "fetch", async () => Response.json({ data: report }));
  assert.deepEqual(await getDashboardReport("property", report.period), report);
  t.mock.restoreAll();
  const { housekeeping, maintenance, ...receptionReport } = report;
  t.mock.method(globalThis, "fetch", async () => Response.json({ data: receptionReport }));
  assert.deepEqual(await getDashboardReport("property", report.period), receptionReport);
  assert.deepEqual(operationalHubMetrics({ ...user, properties: [property("RECEPTIONIST", ["reservation.read"])] }, property("RECEPTIONIST", ["reservation.read"]), receptionReport), {
    "front-desk": ["8 reservations created today"],
  });
  t.mock.restoreAll();
  for (const data of [{ ...report, property_id: "another" }, { ...report, housekeeping: {} }]) {
    t.mock.method(globalThis, "fetch", async () => Response.json({ data }));
    await assert.rejects(getDashboardReport("property", report.period), /dashboard response was invalid/);
    t.mock.restoreAll();
  }
});
