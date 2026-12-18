import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreatePaymentInput,
  normalizeCreateRefundInput,
  normalizePaymentMethod,
  normalizePaymentStatus,
  paymentFromApi,
  type CreatePaymentInput,
  type CreateRefundInput,
  type Payment,
  type PaymentRefund,
} from "@/features/payments/types";

export interface ListPaymentsQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  method?: string;

  invoiceId?: ID;

  reservationId?: ID;

  stayId?: ID;

  guestId?: ID;

  createdFrom?: string;

  createdTo?: string;

  currency?: string;
}

export interface PaymentListResult {
  payments: Payment[];

  meta: PageMeta;
}

export interface ListRefundsQuery {
  page?: number;

  pageSize?: number;

  status?: string;
}

export interface RefundListResult {
  refunds: PaymentRefund[];

  meta: PageMeta;
}

/**
 * Lists payments for one property.
 */
export async function listPayments(
  propertyId: ID,
  query: ListPaymentsQuery = {},
  signal?: AbortSignal,
): Promise<PaymentListResult> {
  const result =
    await apiClient.getWithMeta<
      unknown,
      PageMeta
    >(
      paymentsPath(
        propertyId,
      ),
      {
        signal,

        query:
          paymentListQuery(
            query,
          ),
      },
    );

  if (!Array.isArray(result.data)) {
    throw new Error("Invalid payment response: expected a list.");
  }

  return {
    payments:
      result.data.map(paymentFromApi),

    meta:
      result.meta,
  };
}

/**
 * Retrieves one payment while preserving property scope.
 */
export async function getPayment(
  propertyId: ID,
  paymentId: ID,
  signal?: AbortSignal,
): Promise<Payment> {
  const result = await apiClient.get<unknown>(
    paymentPath(
      propertyId,
      paymentId,
    ),
    {
      signal,
    },
  );
  return paymentFromApi(result);
}

/**
 * Initiates a payment.
 *
 * The request contains safe application/provider references only. Raw card
 * numbers, CVVs, bank passwords, provider API secrets, and comparable
 * credentials must not be added to this generic API boundary.
 *
 * The backend remains authoritative for:
 *
 *   - invoice/property ownership
 *   - amount validation
 *   - currency validation
 *   - idempotency
 *   - provider invocation
 *   - payment lifecycle transitions
 */
export async function createPayment(
  propertyId: ID,
  input: CreatePaymentInput,
  signal?: AbortSignal,
): Promise<Payment> {
  const result = await apiClient.post<
    unknown,
    CreatePaymentInput
  >(
    paymentsPath(
      propertyId,
    ),
    normalizeCreatePaymentInput(
      input,
    ),
    {
      signal,
    },
  );
  return paymentFromApi(result);
}

/**
 * Cancels a payment that has not reached an irreversible successful state,
 * when the backend payment/provider lifecycle permits cancellation.
 */
export async function cancelPayment(
  propertyId: ID,
  paymentId: ID,
  signal?: AbortSignal,
): Promise<Payment> {
  return emptyPaymentAction(
    propertyId,
    paymentId,
    "cancel",
    signal,
  );
}

/**
 * Requests a refund against a successful payment.
 *
 * A refund is a payment-domain operation. It does not void the associated
 * invoice automatically unless the backend business workflow explicitly
 * coordinates that behavior.
 */
export async function createRefund(
  propertyId: ID,
  paymentId: ID,
  input: CreateRefundInput,
  paymentCurrency?: string,
  signal?: AbortSignal,
): Promise<PaymentRefund> {
  return apiClient.post<
    PaymentRefund,
    CreateRefundInput
  >(
    refundsPath(
      propertyId,
      paymentId,
    ),
    normalizeCreateRefundInput(
      input,
      paymentCurrency,
    ),
    {
      signal,
    },
  );
}

/**
 * Lists refunds associated with one payment.
 */
export async function listRefunds(
  propertyId: ID,
  paymentId: ID,
  query: ListRefundsQuery = {},
  signal?: AbortSignal,
): Promise<RefundListResult> {
  const result =
    await apiClient.getWithMeta<
      PaymentRefund[],
      PageMeta
    >(
      refundsPath(
        propertyId,
        paymentId,
      ),
      {
        signal,

        query:
          refundListQuery(
            query,
          ),
      },
    );

  return {
    refunds:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one refund.
 */
export async function getRefund(
  propertyId: ID,
  paymentId: ID,
  refundId: ID,
  signal?: AbortSignal,
): Promise<PaymentRefund> {
  return apiClient.get<
    PaymentRefund
  >(
    refundPath(
      propertyId,
      paymentId,
      refundId,
    ),
    {
      signal,
    },
  );
}

export const paymentsApi = {
  list:
    listPayments,

  get:
    getPayment,

  create:
    createPayment,

  cancel:
    cancelPayment,

  refunds: {
    list:
      listRefunds,

    get:
      getRefund,

    create:
      createRefund,
  },
} as const;

type PaymentAction =
  | "cancel";

function paymentsPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/payments`;
}

function paymentPath(
  propertyId: ID,
  paymentId: ID,
): string {
  const normalizedPaymentId =
    requiredId(
      paymentId,
      "Payment ID",
    );

  return `${paymentsPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedPaymentId,
  )}`;
}

function paymentActionPath(
  propertyId: ID,
  paymentId: ID,
  action: PaymentAction,
): string {
  return `${paymentPath(
    propertyId,
    paymentId,
  )}/${action}`;
}

function refundsPath(
  propertyId: ID,
  paymentId: ID,
): string {
  return `${paymentPath(
    propertyId,
    paymentId,
  )}/refunds`;
}

function refundPath(
  propertyId: ID,
  paymentId: ID,
  refundId: ID,
): string {
  const normalizedRefundId =
    requiredId(
      refundId,
      "Refund ID",
    );

  return `${refundsPath(
    propertyId,
    paymentId,
  )}/${encodeURIComponent(
    normalizedRefundId,
  )}`;
}

async function emptyPaymentAction(
  propertyId: ID,
  paymentId: ID,
  action: PaymentAction,
  signal?: AbortSignal,
): Promise<Payment> {
  const result = await apiClient.post<
    unknown,
    Record<string, never>
  >(
    paymentActionPath(
      propertyId,
      paymentId,
      action,
    ),
    {},
    {
      signal,
    },
  );
  return paymentFromApi(result);
}

function paymentListQuery(
  query: ListPaymentsQuery,
): ApiQuery {
  const result:
    ApiQuery = {};

  if (
    query.page !== undefined
  ) {
    result.page =
      query.page;
  }

  if (
    query.pageSize !==
    undefined
  ) {
    result.page_size =
      query.pageSize;
  }

  const search =
    query.search?.trim();

  if (search) {
    result.search =
      search;
  }

  const status =
    normalizePaymentStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const method =
    normalizePaymentMethod(
      query.method,
    );

  if (method) {
    result.method =
      method;
  }

  const invoiceId =
    query.invoiceId?.trim();

  if (invoiceId) {
    result.invoice_id =
      invoiceId;
  }

  const reservationId =
    query.reservationId
      ?.trim();

  if (reservationId) {
    result.reservation_id =
      reservationId;
  }

  const stayId =
    query.stayId?.trim();

  if (stayId) {
    result.stay_id =
      stayId;
  }

  const guestId =
    query.guestId?.trim();

  if (guestId) {
    result.guest_id =
      guestId;
  }

  const createdFrom =
    query.createdFrom
      ?.trim();

  if (createdFrom) {
    result.created_from =
      createdFrom;
  }

  const createdTo =
    query.createdTo?.trim();

  if (createdTo) {
    result.created_to =
      createdTo;
  }

  const currency =
    query.currency
      ?.trim()
      .toUpperCase();

  if (currency) {
    result.currency =
      currency;
  }

  return result;
}

function refundListQuery(
  query: ListRefundsQuery,
): ApiQuery {
  const result:
    ApiQuery = {};

  if (
    query.page !== undefined
  ) {
    result.page =
      query.page;
  }

  if (
    query.pageSize !==
    undefined
  ) {
    result.page_size =
      query.pageSize;
  }

  const status =
    normalizePaymentStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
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
