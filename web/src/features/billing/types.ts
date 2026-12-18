import type {
  ID,
  Money,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Invoice lifecycle understood by the frontend.
 *
 * The Go billing domain remains authoritative for valid states and
 * transitions.
 */
export type InvoiceStatus =
  | "DRAFT"
  | "ISSUED"
  | "PARTIALLY_PAID"
  | "PAID"
  | "OVERDUE"
  | "VOID";

/**
 * Common invoice line categories.
 *
 * The backend may return additional categories without breaking the
 * frontend because InvoiceLine.type also accepts string values.
 */
export type InvoiceLineType =
  | "ROOM"
  | "TAX"
  | "FEE"
  | "SERVICE"
  | "DISCOUNT"
  | "ADJUSTMENT"
  | "OTHER";

/**
 * Individual charge represented on an invoice.
 *
 * Monetary values remain exact integer minor units with explicit currency.
 */
export interface InvoiceLine {
  id?: ID;

  type:
    | InvoiceLineType
    | string;

  description: string;

  quantity?: number;

  unit_price?: Money;

  amount: Money;

  created_at?: RFC3339Timestamp;
}

/**
 * Lightweight guest projection embedded in billing responses.
 *
 * Full guest data remains owned by the guests domain.
 */
export interface BillingGuest {
  id: ID;

  first_name?: string;

  last_name?: string;

  email?: string;
}

/**
 * Gold Crown International Hotel invoice projection.
 *
 * Billing represents what is owed or invoiced. Actual cash/provider
 * collection belongs to the payments domain.
 */
export interface Invoice {
  id: ID;

  property_id: ID;

  reservation_id?: ID;

  stay_id?: ID;

  guest_id?: ID;

  guest?: BillingGuest;

  /**
   * Human-readable invoice number/reference.
   */
  number?: string;

  status:
    | InvoiceStatus
    | string;

  currency: string;

  /**
   * Gross amount invoiced.
   */
  total: Money;

  /**
   * Amount applied/paid against the invoice.
   */
  paid: Money;

  /**
   * Remaining balance.
   */
  outstanding: Money;

  subtotal?: Money;

  tax?: Money;

  fees?: Money;

  discounts?: Money;

  lines?: InvoiceLine[];

  issued_at?: RFC3339Timestamp;

  due_at?: RFC3339Timestamp;

  paid_at?: RFC3339Timestamp;

  voided_at?: RFC3339Timestamp;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Convert the billing API's integer minor-unit fields to the UI money shape.
 */
export function invoiceFromApi(value: unknown): Invoice {
  if (!isRecord(value)) {
    throw new Error("Invalid invoice response: expected an object.");
  }

  const currency = requiredCurrency(responseString(value, "currency"));
  const amount = (field: string): Money => ({
    currency,
    minor: responseMinor(value, field),
  });

  return {
    id: responseString(value, "id"),
    property_id: responseString(value, "property_id"),
    reservation_id: optionalResponseString(value, "reservation_id"),
    stay_id: optionalResponseString(value, "stay_id"),
    guest_id: optionalResponseString(value, "guest_id"),
    number: responseString(value, "invoice_number"),
    status: responseString(value, "status"),
    currency,
    subtotal: amount("subtotal_minor"),
    discounts: amount("discount_minor"),
    tax: amount("tax_minor"),
    total: amount("total_minor"),
    paid: amount("paid_minor"),
    outstanding: amount("balance_minor"),
    issued_at: optionalResponseString(value, "issued_at"),
    due_at: optionalResponseString(value, "due_at"),
    voided_at: optionalResponseString(value, "voided_at"),
    created_at: optionalResponseString(value, "created_at"),
    updated_at: optionalResponseString(value, "updated_at"),
  };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function responseString(value: Record<string, unknown>, field: string): string {
  const result = value[field];
  if (typeof result !== "string" || !result.trim()) {
    throw new Error(`Invalid invoice response: ${field} must be a non-empty string.`);
  }
  return result;
}

function optionalResponseString(value: Record<string, unknown>, field: string): string | undefined {
  const result = value[field];
  if (result === undefined || result === null) {
    return undefined;
  }
  return responseString(value, field);
}

function responseMinor(value: Record<string, unknown>, field: string): number {
  const result = value[field];
  if (typeof result !== "number" || !Number.isSafeInteger(result)) {
    throw new Error(`Invalid invoice response: ${field} must be a safe integer.`);
  }
  return result;
}

/**
 * Input for creating an invoice.
 *
 * The backend remains responsible for checking reservation/stay ownership and
 * authoritative financial calculation.
 */
export interface CreateInvoiceInput {
  reservation_id?: ID;

  stay_id?: ID;

  guest_id?: ID;

  currency: string;

  lines: InvoiceLineInput[];

  due_at?: RFC3339Timestamp;
}

/**
 * Input representation for an invoice charge.
 */
export interface InvoiceLineInput {
  type:
    | InvoiceLineType
    | string;

  description: string;

  quantity?: number;

  unit_price?: Money;

  amount?: Money;
}

/**
 * Mutable invoice fields that are not themselves lifecycle transitions.
 */
export interface UpdateInvoiceInput {
  due_at?: RFC3339Timestamp;

  lines?: InvoiceLineInput[];
}

/**
 * Input for explicitly voiding an invoice.
 */
export interface VoidInvoiceInput {
  reason?: string;
}

/**
 * Common invoice-directory filters.
 */
export interface InvoiceFilters {
  search?: string;

  status?: string;

  guest_id?: ID;

  reservation_id?: ID;

  stay_id?: ID;

  issued_from?: RFC3339Timestamp;

  issued_to?: RFC3339Timestamp;

  due_from?: RFC3339Timestamp;

  due_to?: RFC3339Timestamp;
}

/**
 * Staff-facing invoice identity.
 */
export function invoiceDisplayNumber(
  invoice:
    | Invoice
    | null
    | undefined,
): string {
  if (!invoice) {
    return "";
  }

  return (
    invoice.number?.trim() ||
    invoice.id
  );
}

/**
 * Staff-facing guest label.
 */
export function invoiceGuestName(
  invoice:
    | Invoice
    | null
    | undefined,
): string {
  if (!invoice) {
    return "";
  }

  const guest =
    invoice.guest;

  if (guest) {
    const fullName = [
      guest.first_name,
      guest.last_name,
    ]
      .map(
        (value) =>
          value?.trim(),
      )
      .filter(Boolean)
      .join(" ");

    if (fullName) {
      return fullName;
    }

    if (
      guest.email?.trim()
    ) {
      return guest.email.trim();
    }
  }

  return (
    invoice.guest_id ??
    "Unspecified"
  );
}

export function normalizeInvoiceStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

/**
 * Returns true when an invoice still has a balance requiring attention.
 */
export function hasOutstandingBalance(
  invoice:
    | Invoice
    | null
    | undefined,
): boolean {
  if (!invoice) {
    return false;
  }

  return (
    invoice.outstanding.minor >
    0
  );
}

export function normalizeCreateInvoiceInput(
  input: CreateInvoiceInput,
): CreateInvoiceInput {
  const currency =
    requiredCurrency(
      input.currency,
    );

  if (
    input.lines.length === 0
  ) {
    throw new Error(
      "Invoice requires at least one line.",
    );
  }

  const result:
    CreateInvoiceInput = {
    currency,

    lines:
      input.lines.map(
        (line) =>
          normalizeInvoiceLineInput(
            line,
            currency,
          ),
      ),
  };

  const reservationId =
    optionalString(
      input.reservation_id,
    );

  if (reservationId) {
    result.reservation_id =
      reservationId;
  }

  const stayId =
    optionalString(
      input.stay_id,
    );

  if (stayId) {
    result.stay_id =
      stayId;
  }

  const guestId =
    optionalString(
      input.guest_id,
    );

  if (guestId) {
    result.guest_id =
      guestId;
  }

  const dueAt =
    optionalString(
      input.due_at,
    );

  if (dueAt) {
    result.due_at =
      dueAt;
  }

  return result;
}

export function normalizeUpdateInvoiceInput(
  input: UpdateInvoiceInput,
  currency?: string,
): UpdateInvoiceInput {
  const result:
    UpdateInvoiceInput = {};

  if (
    input.due_at !== undefined
  ) {
    result.due_at =
      optionalString(
        input.due_at,
      );
  }

  if (
    input.lines !== undefined
  ) {
    if (
      input.lines.length === 0
    ) {
      throw new Error(
        "Invoice requires at least one line.",
      );
    }

    const expectedCurrency =
      currency
        ? requiredCurrency(
            currency,
          )
        : undefined;

    result.lines =
      input.lines.map(
        (line) =>
          normalizeInvoiceLineInput(
            line,
            expectedCurrency,
          ),
      );
  }

  return result;
}

export function normalizeVoidInvoiceInput(
  input: VoidInvoiceInput,
): VoidInvoiceInput {
  return {
    reason:
      optionalString(
        input.reason,
      ),
  };
}

export function normalizeInvoiceLineInput(
  input: InvoiceLineInput,
  expectedCurrency?: string,
): InvoiceLineInput {
  const result:
    InvoiceLineInput = {
    type:
      requiredEnum(
        input.type,
        "Invoice line type",
      ),

    description:
      requiredString(
        input.description,
        "Invoice line description",
      ),
  };

  if (
    input.quantity !== undefined
  ) {
    if (
      !Number.isFinite(
        input.quantity,
      ) ||
      input.quantity <= 0
    ) {
      throw new Error(
        "Invoice line quantity must be greater than zero.",
      );
    }

    result.quantity =
      input.quantity;
  }

  if (
    input.unit_price !==
    undefined
  ) {
    result.unit_price =
      normalizeMoney(
        input.unit_price,
        expectedCurrency,
      );
  }

  if (
    input.amount !== undefined
  ) {
    result.amount =
      normalizeMoney(
        input.amount,
        expectedCurrency,
      );
  }

  if (
    result.unit_price ===
      undefined &&
    result.amount ===
      undefined
  ) {
    throw new Error(
      "Invoice line requires a unit price or amount.",
    );
  }

  return result;
}

function normalizeMoney(
  value: Money,
  expectedCurrency?: string,
): Money {
  const currency =
    requiredCurrency(
      value.currency,
    );

  if (
    expectedCurrency &&
    currency !==
      expectedCurrency
  ) {
    throw new Error(
      `Invoice line currency ${currency} does not match invoice currency ${expectedCurrency}.`,
    );
  }

  if (
    !Number.isSafeInteger(
      value.minor,
    )
  ) {
    throw new Error(
      "Money minor units must be a safe integer.",
    );
  }

  return {
    currency,
    minor:
      value.minor,
  };
}

function requiredCurrency(
  value: string,
): string {
  const normalized =
    value
      .trim()
      .toUpperCase();

  if (
    !/^[A-Z]{3}$/.test(
      normalized,
    )
  ) {
    throw new Error(
      "Currency must be a three-letter code.",
    );
  }

  return normalized;
}

function normalizeEnum(
  value:
    | string
    | null
    | undefined,
): string {
  return (
    value
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    ""
  );
}

function requiredEnum(
  value: string,
  label: string,
): string {
  const normalized =
    normalizeEnum(
      value,
    );

  if (!normalized) {
    throw new Error(
      `${label} is required.`,
    );
  }

  return normalized;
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

function optionalString(
  value:
    | string
    | undefined,
): string | undefined {
  if (
    value === undefined
  ) {
    return undefined;
  }

  const normalized =
    value.trim();

  return normalized ||
    undefined;
}
