import assert from "node:assert/strict";
import test from "node:test";

import { cancelPayment, getPayment, listPayments } from "../src/features/payments/api";
import { paymentDisplayReference, paymentNetAmount } from "../src/features/payments/types";
import { sumMoneyByCurrency } from "../src/lib/money";

const payment = {
  id: "payment-1",
  property_id: "property-1",
  status: "SUCCEEDED",
  method: "CARD",
  currency: "ZAR",
  amount_minor: 125000,
  refunded_minor: 25000,
  net_minor: 100000,
  provider: "PAYSTACK",
  provider_payment_id: "transaction-1",
};

test("payment list, detail and cancellation normalize backend money", async (t) => {
  t.mock.method(globalThis, "fetch", async (input) =>
    Response.json({
      data: String(input).endsWith("/payments") ? [payment] : payment,
      meta: { page: 1, total_items: 1 },
    }));

  const result = await listPayments("property-1");
  const item = result.payments[0];
  assert.deepEqual(item.amount, { currency: "ZAR", minor: 125000 });
  assert.deepEqual(item.refunded_amount, { currency: "ZAR", minor: 25000 });
  assert.deepEqual(paymentNetAmount(item), { currency: "ZAR", minor: 100000 });
  assert.deepEqual(sumMoneyByCurrency(result.payments.map((entry) => entry.amount)), [
    { currency: "ZAR", minor: 125000 },
  ]);
  assert.equal(paymentDisplayReference(item), "transaction-1");
  assert.deepEqual((await getPayment("property-1", "payment-1")).amount, item.amount);
  assert.deepEqual((await cancelPayment("property-1", "payment-1")).refunded_amount, item.refunded_amount);
});

test("payment list rejects missing or unsafe amounts and malformed lists", async (t) => {
  for (const amount of [undefined, Number.MAX_SAFE_INTEGER + 1]) {
    t.mock.method(globalThis, "fetch", async () =>
      Response.json({ data: [{ ...payment, amount_minor: amount }], meta: {} }));
    await assert.rejects(listPayments("property-1"), /amount_minor must be a safe integer/);
    t.mock.restoreAll();
  }
  t.mock.method(globalThis, "fetch", async () => Response.json({ data: {}, meta: {} }));
  await assert.rejects(listPayments("property-1"), /expected a list/);
});
