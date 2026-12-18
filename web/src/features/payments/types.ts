import type {
  ID,
  Money,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common payment lifecycle states understood by the frontend.
 *
 * The backend payments domain remains authoritative for the definitive state
 * machine and provider-specific transitions.
 */
export type PaymentStatus =
  | "PENDING"
  | "PROCESSING"
  | "SUCCEEDED"
  | "FAILED"
  | "CANCELLED"
  | "PARTIALLY_REFUNDED"
  | "REFUNDED";

/**
 * High-level payment method categories.
 *
 * Never place full card numbers, CVVs, bank credentials, or provider secret
 * material into this frontend model.
 */
export type PaymentMethod =
  | "CARD"
  | "CASH"
  | "BANK_TRANSFER"
  | "MOBILE"
  | "VOUCHER"
  | "OTHER";

/**
 * Common refund lifecycle states.
 */
export type RefundStatus =
  | "PENDING"
  | "PROCESSING"
  | "SUCCEEDED"
  | "FAILED"
  | "CANCELLED";

/**
 * Safe provider/payment reference information.
 *
 * This structure deliberately excludes sensitive payment credentials.
 */
export interface PaymentProviderReference {
  provider?: string;

  /**
   * Safe provider-generated transaction identifier.
   */
  transaction_id?: string;

  /**
   * Non-sensitive display description.
   *
   * Example:
   *
   *   Visa ending 4242
   *
   * This must never contain a full payment credential.
   */
  method_display?: string;
}

/**
 * Refund projection associated with a payment.
 */
export interface PaymentRefund {
  id: ID;

  payment_id: ID;

  amount: Money;

  status:
    | RefundStatus
    | string;

  reason?: string;

  provider_reference?:
    PaymentProviderReference;

  requested_at?:
    RFC3339Timestamp;

  completed_at?:
    RFC3339Timestamp;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Gold Crown International Hotel payment projection.
 *
 * Payment records represent actual collection activity. They are not the same
 * thing as invoice/billing obligations.
 */
export interface Payment {
  id: ID;

  property_id: ID;

  invoice_id?: ID;

  reservation_id?: ID;

  stay_id?: ID;

  guest_id?: ID;

  amount: Money;

  /**
   * Amount successfully refunded against this payment.
   */
  refunded_amount?: Money;

  status:
    | PaymentStatus
    | string;

  method?:
    | PaymentMethod
    | string;

  provider_reference?:
    PaymentProviderReference;

  /**
   * Backend-controlled idempotency reference when safe to expose.
   */
  idempotency_key?: string;

  failure_code?: string;

  /**
   * Safe human-readable provider/application failure message.
   *
   * It must not contain credentials or unrestricted provider payloads.
   */
  failure_message?: string;

  processed_at?:
    RFC3339Timestamp;

  failed_at?:
    RFC3339Timestamp;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;

  refunds?: PaymentRefund[];
}

export function paymentFromApi(value: unknown): Payment {
  if (!isPaymentRecord(value)) {
    throw new Error("Invalid payment response: expected an object.");
  }

  const record = value;
  const requiredString = (field: string): string => {
    const result = record[field];
    if (typeof result !== "string" || !result.trim()) {
      throw new Error(`Invalid payment response: ${field} must be a non-empty string.`);
    }
    return result;
  };
  const optionalString = (field: string): string | undefined => {
    const result = record[field];
    if (result === undefined || result === null) return undefined;
    if (typeof result !== "string") {
      throw new Error(`Invalid payment response: ${field} must be a string.`);
    }
    return result;
  };
  const minor = (field: string): number => {
    const result = record[field];
    if (typeof result !== "number" || !Number.isSafeInteger(result)) {
      throw new Error(`Invalid payment response: ${field} must be a safe integer.`);
    }
    return result;
  };
  const currency = requiredString("currency").trim().toUpperCase();
  if (!/^[A-Z]{3}$/.test(currency)) {
    throw new Error("Invalid payment response: currency must be a three-letter code.");
  }

  const provider = optionalString("provider");
  const transactionId = optionalString("provider_payment_id");
  return {
    id: requiredString("id"),
    property_id: requiredString("property_id"),
    guest_id: optionalString("guest_id"),
    reservation_id: optionalString("reservation_id"),
    status: requiredString("status"),
    method: optionalString("method"),
    amount: { currency, minor: minor("amount_minor") },
    refunded_amount: { currency, minor: minor("refunded_minor") },
    provider_reference: provider || transactionId
      ? { provider, transaction_id: transactionId }
      : undefined,
    idempotency_key: optionalString("idempotency_key"),
    failure_code: optionalString("failure_code"),
    failure_message: optionalString("failure_message"),
    processed_at: optionalString("succeeded_at"),
    failed_at: optionalString("failed_at"),
    created_at: optionalString("created_at"),
    updated_at: optionalString("updated_at"),
  };
}

function isPaymentRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

/**
 * Input for creating/initiating a payment.
 *
 * Provider-specific sensitive payment credentials should not be added to this
 * generic model. A concrete PCI/payment-provider integration should own that
 * credential boundary.
 */
export interface CreatePaymentInput {
  invoice_id?: ID;

  reservation_id?: ID;

  stay_id?: ID;

  guest_id?: ID;

  amount: Money;

  method?:
    | PaymentMethod
    | string;

  /**
   * Client-generated durable idempotency key when supported by the backend.
   */
  idempotency_key?: string;

  /**
   * Safe provider-side payment-method reference/token when the integration
   * uses tokenized payment instruments.
   *
   * Never place raw card or bank credentials here.
   */
  payment_method_reference?: string;
}

/**
 * Input for requesting a refund.
 */
export interface CreateRefundInput {
  amount: Money;

  reason?: string;

  idempotency_key?: string;
}

/**
 * Payment-directory filters.
 */
export interface PaymentFilters {
  search?: string;

  status?: string;

  method?: string;

  invoice_id?: ID;

  reservation_id?: ID;

  guest_id?: ID;

  created_from?: RFC3339Timestamp;

  created_to?: RFC3339Timestamp;

  currency?: string;
}

/**
 * Human-readable payment identifier.
 */
export function paymentDisplayReference(
  payment:
    | Payment
    | null
    | undefined,
): string {
  if (!payment) {
    return "";
  }

  return (
    payment.provider_reference
      ?.transaction_id
      ?.trim() ||
    payment.id
  );
}

/**
 * Safe payment-method display.
 */
export function paymentMethodDisplay(
  payment:
    | Payment
    | null
    | undefined,
): string {
  if (!payment) {
    return "";
  }

  const providerDisplay =
    payment.provider_reference
      ?.method_display
      ?.trim();

  if (providerDisplay) {
    return providerDisplay;
  }

  const method =
    normalizePaymentMethod(
      payment.method,
    );

  return method
    ? displayEnum(method)
    : "Unspecified";
}

export function normalizePaymentStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function normalizeRefundStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function normalizePaymentMethod(
  method:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    method,
  );
}

export function isSuccessfulPayment(
  payment:
    | Payment
    | null
    | undefined,
): boolean {
  const status =
    normalizePaymentStatus(
      payment?.status,
    );

  return (
    status === "SUCCEEDED" ||
    status ===
      "PARTIALLY_REFUNDED" ||
    status === "REFUNDED"
  );
}

export function isFailedPayment(
  payment:
    | Payment
    | null
    | undefined,
): boolean {
  return (
    normalizePaymentStatus(
      payment?.status,
    ) === "FAILED"
  );
}

/**
 * Amount remaining after successful refunds represented by the payment
 * projection.
 */
export function paymentNetAmount(
  payment: Payment,
): Money {
  const refunded =
    payment.refunded_amount;

  if (!refunded) {
    return {
      currency:
        normalizeCurrency(
          payment.amount.currency,
        ),

      minor:
        payment.amount.minor,
    };
  }

  const paymentCurrency =
    normalizeCurrency(
      payment.amount.currency,
    );

  const refundCurrency =
    normalizeCurrency(
      refunded.currency,
    );

  if (
    paymentCurrency !==
    refundCurrency
  ) {
    throw new Error(
      `Payment currency ${paymentCurrency} does not match refund currency ${refundCurrency}.`,
    );
  }

  return {
    currency:
      paymentCurrency,

    minor:
      payment.amount.minor -
      refunded.minor,
  };
}

export function normalizeCreatePaymentInput(
  input: CreatePaymentInput,
): CreatePaymentInput {
  const result:
    CreatePaymentInput = {
    amount:
      normalizeMoney(
        input.amount,
      ),
  };

  const invoiceId =
    optionalString(
      input.invoice_id,
    );

  if (invoiceId) {
    result.invoice_id =
      invoiceId;
  }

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

  const method =
    normalizePaymentMethod(
      input.method,
    );

  if (method) {
    result.method =
      method;
  }

  const idempotencyKey =
    optionalString(
      input.idempotency_key,
    );

  if (idempotencyKey) {
    result.idempotency_key =
      idempotencyKey;
  }

  const paymentMethodReference =
    optionalString(
      input.payment_method_reference,
    );

  if (paymentMethodReference) {
    result.payment_method_reference =
      paymentMethodReference;
  }

  return result;
}

export function normalizeCreateRefundInput(
  input: CreateRefundInput,
  paymentCurrency?: string,
): CreateRefundInput {
  const amount =
    normalizeMoney(
      input.amount,
    );

  if (paymentCurrency) {
    const expected =
      normalizeCurrency(
        paymentCurrency,
      );

    if (
      amount.currency !==
      expected
    ) {
      throw new Error(
        `Refund currency ${amount.currency} does not match payment currency ${expected}.`,
      );
    }
  }

  const result:
    CreateRefundInput = {
    amount,
  };

  const reason =
    optionalString(
      input.reason,
    );

  if (reason) {
    result.reason =
      reason;
  }

  const idempotencyKey =
    optionalString(
      input.idempotency_key,
    );

  if (idempotencyKey) {
    result.idempotency_key =
      idempotencyKey;
  }

  return result;
}

function normalizeMoney(
  value: Money,
): Money {
  const currency =
    normalizeCurrency(
      value.currency,
    );

  if (
    !/^[A-Z]{3}$/.test(
      currency,
    )
  ) {
    throw new Error(
      "Currency must be a three-letter code.",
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

  if (value.minor < 0) {
    throw new Error(
      "Payment amount cannot be negative.",
    );
  }

  return {
    currency,
    minor:
      value.minor,
  };
}

function normalizeCurrency(
  value: string,
): string {
  return value
    .trim()
    .toUpperCase();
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

function displayEnum(
  value: string,
): string {
  return value
    .replace(
      /_/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /^./,
      (character) =>
        character.toUpperCase(),
    );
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
