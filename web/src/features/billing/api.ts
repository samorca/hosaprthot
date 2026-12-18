import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  invoiceFromApi,
  normalizeCreateInvoiceInput,
  normalizeInvoiceStatus,
  normalizeUpdateInvoiceInput,
  normalizeVoidInvoiceInput,
  type CreateInvoiceInput,
  type Invoice,
  type UpdateInvoiceInput,
  type VoidInvoiceInput,
} from "@/features/billing/types";

export interface ListInvoicesQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  guestId?: ID;

  reservationId?: ID;

  stayId?: ID;

  issuedFrom?: string;

  issuedTo?: string;

  dueFrom?: string;

  dueTo?: string;

  currency?: string;
}

export interface InvoiceListResult {
  invoices: Invoice[];

  meta: PageMeta;
}

/**
 * Lists invoices belonging to one property.
 */
export async function listInvoices(
  propertyId: ID,
  query: ListInvoicesQuery = {},
  signal?: AbortSignal,
): Promise<InvoiceListResult> {
  const result =
    await apiClient.getWithMeta<
      unknown,
      PageMeta
    >(
      invoicesPath(
        propertyId,
      ),
      {
        signal,

        query:
          invoiceListQuery(
            query,
          ),
      },
    );

  if (!Array.isArray(result.data)) {
    throw new Error("Invalid invoice response: expected a list.");
  }

  return {
    invoices:
      result.data.map(invoiceFromApi),

    meta:
      result.meta,
  };
}

/**
 * Retrieves one invoice within its property boundary.
 */
export async function getInvoice(
  propertyId: ID,
  invoiceId: ID,
  signal?: AbortSignal,
): Promise<Invoice> {
  const result = await apiClient.get<unknown>(
    invoicePath(
      propertyId,
      invoiceId,
    ),
    {
      signal,
    },
  );
  return invoiceFromApi(result);
}

/**
 * Creates an invoice.
 *
 * The backend remains authoritative for:
 *
 *   - reservation/stay/property ownership
 *   - invoice calculations
 *   - taxes
 *   - discounts
 *   - duplicate billing prevention
 *   - currency policy
 */
export async function createInvoice(
  propertyId: ID,
  input: CreateInvoiceInput,
  signal?: AbortSignal,
): Promise<Invoice> {
  const result = await apiClient.post<
    unknown,
    CreateInvoiceInput
  >(
    invoicesPath(
      propertyId,
    ),
    normalizeCreateInvoiceInput(
      input,
    ),
    {
      signal,
    },
  );
  return invoiceFromApi(result);
}

/**
 * Updates editable invoice fields.
 *
 * Lifecycle transitions such as issue/void are modeled explicitly below.
 */
export async function updateInvoice(
  propertyId: ID,
  invoiceId: ID,
  input: UpdateInvoiceInput,
  currency?: string,
  signal?: AbortSignal,
): Promise<Invoice> {
  const result = await apiClient.put<
    unknown,
    UpdateInvoiceInput
  >(
    invoicePath(
      propertyId,
      invoiceId,
    ),
    normalizeUpdateInvoiceInput(
      input,
      currency,
    ),
    {
      signal,
    },
  );
  return invoiceFromApi(result);
}

/**
 * Issues/finalizes a draft invoice.
 *
 * This is intentionally represented as a lifecycle action rather than
 * directly setting:
 *
 *   status = OPEN
 */
export async function issueInvoice(
  propertyId: ID,
  invoiceId: ID,
  signal?: AbortSignal,
): Promise<Invoice> {
  return emptyInvoiceAction(
    propertyId,
    invoiceId,
    "issue",
    signal,
  );
}

/**
 * Voids an invoice through the billing domain.
 *
 * This should not be confused with refunding a payment. A void affects the
 * billing obligation; refunds belong to the payments domain.
 */
export async function voidInvoice(
  propertyId: ID,
  invoiceId: ID,
  input: VoidInvoiceInput = {},
  signal?: AbortSignal,
): Promise<Invoice> {
  const result = await apiClient.post<
    unknown,
    VoidInvoiceInput
  >(
    invoiceActionPath(
      propertyId,
      invoiceId,
      "void",
    ),
    normalizeVoidInvoiceInput(
      input,
    ),
    {
      signal,
    },
  );
  return invoiceFromApi(result);
}

/**
 * Deletes an invoice only when the backend billing contract permits it.
 *
 * Normal finalized financial records should generally use lifecycle actions
 * such as void rather than arbitrary deletion.
 */
export async function deleteInvoice(
  propertyId: ID,
  invoiceId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    invoicePath(
      propertyId,
      invoiceId,
    ),
    {
      signal,
    },
  );
}

export const billingApi = {
  list:
    listInvoices,

  get:
    getInvoice,

  create:
    createInvoice,

  update:
    updateInvoice,

  issue:
    issueInvoice,

  void:
    voidInvoice,

  delete:
    deleteInvoice,
} as const;

type InvoiceAction =
  | "issue"
  | "void";

function invoicesPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/billing/invoices`;
}

function invoicePath(
  propertyId: ID,
  invoiceId: ID,
): string {
  const normalizedInvoiceId =
    requiredId(
      invoiceId,
      "Invoice ID",
    );

  return `${invoicesPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedInvoiceId,
  )}`;
}

function invoiceActionPath(
  propertyId: ID,
  invoiceId: ID,
  action: InvoiceAction,
): string {
  return `${invoicePath(
    propertyId,
    invoiceId,
  )}/${action}`;
}

async function emptyInvoiceAction(
  propertyId: ID,
  invoiceId: ID,
  action: Exclude<
    InvoiceAction,
    "void"
  >,
  signal?: AbortSignal,
): Promise<Invoice> {
  const result = await apiClient.post<
    unknown,
    Record<string, never>
  >(
    invoiceActionPath(
      propertyId,
      invoiceId,
      action,
    ),
    {},
    {
      signal,
    },
  );
  return invoiceFromApi(result);
}

function invoiceListQuery(
  query: ListInvoicesQuery,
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
    normalizeInvoiceStatus(
      query.status,
    );

  if (status && status !== "OVERDUE") {
    result.status =
      status;
  }

  if (status === "OVERDUE") {
    result.outstanding_only = true;
  }

  const guestId =
    query.guestId?.trim();

  if (guestId) {
    result.guest_id =
      guestId;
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

  const issuedFrom =
    query.issuedFrom?.trim();

  if (issuedFrom) {
    result.issued_from =
      issuedFrom;
  }

  const issuedTo =
    query.issuedTo?.trim();

  if (issuedTo) {
    result.issued_to =
      issuedTo;
  }

  const dueFrom =
    query.dueFrom?.trim();

  if (dueFrom) {
    result.due_from =
      dueFrom;
  }

  const dueTo =
    query.dueTo?.trim();

  if (dueTo) {
    result.due_to =
      dueTo;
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
