import assert from "node:assert/strict";
import test from "node:test";

import { getInvoice, issueInvoice, listInvoices } from "../src/features/billing/api";
import { hasOutstandingBalance, invoiceDisplayNumber } from "../src/features/billing/types";
import { sumMoneyByCurrency } from "../src/lib/money";

const invoice = {
  id: "invoice-1",
  property_id: "property-1",
  invoice_number: "INV-001",
  status: "PARTIALLY_PAID",
  currency: "ZAR",
  subtotal_minor: 120000,
  discount_minor: 10000,
  tax_minor: 15000,
  total_minor: 125000,
  paid_minor: 25000,
  balance_minor: 100000,
  due_at: "2026-12-15T12:00:00Z",
};

test("billing list, detail and actions convert API amounts to money", async (t) => {
  t.mock.method(globalThis, "fetch", async (_input, options) => {
    const data = options?.method === "GET" && String(_input).endsWith("/invoices")
      ? [invoice, { ...invoice, id: "invoice-2", status: "PAID", balance_minor: 0 }]
      : invoice;
    return Response.json({ data, meta: { page: 1, total_items: 2 } });
  });

  const result = await listInvoices("property-1");
  assert.equal(invoiceDisplayNumber(result.invoices[0]), "INV-001");
  assert.deepEqual(result.invoices[0].total, { currency: "ZAR", minor: 125000 });
  assert.deepEqual(result.invoices[0].paid, { currency: "ZAR", minor: 25000 });
  assert.deepEqual(result.invoices[0].outstanding, { currency: "ZAR", minor: 100000 });
  assert.deepEqual(result.invoices.map(hasOutstandingBalance), [true, false]);
  assert.deepEqual(sumMoneyByCurrency(result.invoices.map((item) => item.outstanding)), [
    { currency: "ZAR", minor: 100000 },
  ]);
  assert.deepEqual((await getInvoice("property-1", "invoice-1")).outstanding, result.invoices[0].outstanding);
  assert.deepEqual((await issueInvoice("property-1", "invoice-1")).total, result.invoices[0].total);
});

test("billing rejects missing or unsafe monetary amounts rather than displaying zero", async (t) => {
  for (const balance of [undefined, Number.MAX_SAFE_INTEGER + 1]) {
    t.mock.method(globalThis, "fetch", async () =>
      Response.json({ data: [{ ...invoice, balance_minor: balance }], meta: {} }));
    await assert.rejects(listInvoices("property-1"), /balance_minor must be a safe integer/);
    t.mock.restoreAll();
  }
});
