import assert from "node:assert/strict";
import { after, before, test } from "node:test";
import { createServer } from "vite";

let server;
let api;
const originalFetch = globalThis.fetch;
const period = { from: "2026-12-01T00:00:00Z", to: "2026-12-02T00:00:00Z" };
const base = { property_id: "hotel-1", period, generated_at: "2026-12-02T01:00:00Z" };

before(async () => {
  server = await createServer({ server: { middlewareMode: true }, appType: "custom" });
  api = await server.ssrLoadModule("/src/features/reporting/api.ts");
});

after(async () => {
  globalThis.fetch = originalFetch;
  await server?.close();
});

function respond(data) {
  globalThis.fetch = async () => new Response(JSON.stringify({ data }), {
    status: 200,
    headers: { "content-type": "application/json" },
  });
}

test("operational report accepts the server projection and rejects invalid responses", async () => {
  const report = {
    ...base,
    rooms: { total: 10, available: 5, occupied: 4, out_of_service: 1 },
    reservations: { total: 6, pending: 1, confirmed: 5, cancelled: 0 },
    stays: { total: 4, checked_in: 3, checked_out: 1, in_house: 2 },
    occupancy: { total_rooms: 10, occupied_room_nights: 4, available_room_nights: 10, occupancy_rate: 40 },
    housekeeping: { total: 2, pending: 1, in_progress: 0, completed: 1, cancelled: 0 },
    maintenance: { total: 1, open: 1, in_progress: 0, resolved: 0, cancelled: 0 },
  };
  respond(report);
  assert.deepEqual(await api.getPropertyReport("hotel-1", period), report);
  respond({ ...report, rooms: undefined });
  await assert.rejects(api.getPropertyReport("hotel-1", period), /operational report response was invalid/);
  respond({ ...report, property_id: "other-hotel" });
  await assert.rejects(api.getPropertyReport("hotel-1", period), /operational report response was invalid/);
});

test("financial report accepts currency summaries and rejects malformed totals", async () => {
  const report = {
    ...base,
    summaries: [{
      currency: "ZAR",
      invoices: { currency: "ZAR", invoice_count: 2, invoiced_minor: 125050, paid_minor: 100000, outstanding_minor: 25050 },
      payments: { currency: "ZAR", successful_payments: 1, gross_collected_minor: 100000, refunded_minor: 5000, net_collected_minor: 95000 },
    }],
  };
  respond(report);
  assert.deepEqual(await api.getFinancialReport("hotel-1", period), report);
  respond({ ...base, summaries: [] });
  assert.deepEqual((await api.getFinancialReport("hotel-1", period)).summaries, []);
  respond({ ...base });
  await assert.rejects(api.getFinancialReport("hotel-1", period), /financial report response was invalid/);
  respond({ ...report, summaries: [{ ...report.summaries[0], payments: { ...report.summaries[0].payments, net_collected_minor: null } }] });
  await assert.rejects(api.getFinancialReport("hotel-1", period), /financial report response was invalid/);
});
