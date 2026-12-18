import assert from "node:assert/strict";
import test from "node:test";
import { diningApi } from "../src/features/dining/api";
import { menuPriceInput, parseMenuPrice } from "../src/features/dining/price";

test("menu prices retain exact currency minor units", () => {
  assert.equal(parseMenuPrice("145.50", "ZAR"), 14550);
  assert.equal(menuPriceInput(14550, "ZAR"), "145.50");
  assert.equal(parseMenuPrice("120", "JPY"), 120);
  assert.equal(parseMenuPrice("1.234", "BHD"), 1234);
  assert.equal(menuPriceInput(1234, "BHD"), "1.234");
  for (const value of ["-1", "1.234", "abc", "90071992547409.92"]) {
    assert.throws(() => parseMenuPrice(value, "ZAR"));
  }
});

test("menu API handles empty pages and rejects malformed prices", async (t) => {
  t.mock.method(globalThis, "fetch", async () => Response.json({ data: [], meta: { has_next: false } }));
  assert.deepEqual(await diningApi.publicList("demo-hotel", 1), { items: [], hasNext: false });
  t.mock.restoreAll();
  t.mock.method(globalThis, "fetch", async () => Response.json({
    data: [{ id: "dish", property_id: "property", name: "Dish", category: "Mains", description: "",
      allergens: "", currency: "ZAR", price_minor: null, available: true, has_photo: false, updated_at: "2026-12-15T00:00:00Z" }],
    meta: { has_next: false },
  }));
  await assert.rejects(diningApi.publicList("demo-hotel", 1), /menu response was invalid/);
});
