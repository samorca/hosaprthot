import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCheckInInput,
  normalizeCheckOutInput,
  normalizeStayStatus,
  type CheckInInput,
  type CheckOutInput,
  type Stay,
} from "@/features/stays/types";

export interface ListStaysQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  guestId?: ID;

  roomId?: ID;

  reservationId?: ID;

  from?: string;

  to?: string;
}

export interface StayListResult {
  stays: Stay[];

  meta: PageMeta;
}

/**
 * Lists stays for a property.
 */
export async function listStays(
  propertyId: ID,
  query: ListStaysQuery = {},
  signal?: AbortSignal,
): Promise<StayListResult> {
  const result =
    await apiClient.getWithMeta<
      Stay[],
      PageMeta
    >(
      staysPath(
        propertyId,
      ),
      {
        signal,

        query:
          stayListQuery(
            query,
          ),
      },
    );

  return {
    stays:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one stay while preserving property scope.
 */
export async function getStay(
  propertyId: ID,
  stayId: ID,
  signal?: AbortSignal,
): Promise<Stay> {
  return apiClient.get<Stay>(
    stayPath(
      propertyId,
      stayId,
    ),
    {
      signal,
    },
  );
}

/**
 * Starts a stay/checks a guest in.
 *
 * The backend must verify:
 *
 *   - property access
 *   - reservation state, when present
 *   - guest
 *   - room/property relationship
 *   - room availability/operational constraints
 *   - duplicate or conflicting active stays
 */
export async function checkIn(
  propertyId: ID,
  input: CheckInInput,
  signal?: AbortSignal,
): Promise<Stay> {
  return apiClient.post<
    Stay,
    CheckInInput
  >(
    checkInPath(
      propertyId,
    ),
    normalizeCheckInInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Completes an active stay.
 *
 * Checkout is modeled as an explicit lifecycle operation rather than an
 * arbitrary status update.
 */
export async function checkOut(
  propertyId: ID,
  stayId: ID,
  input: CheckOutInput = {},
  signal?: AbortSignal,
): Promise<Stay> {
  return apiClient.post<
    Stay,
    CheckOutInput
  >(
    stayActionPath(
      propertyId,
      stayId,
      "checkout",
    ),
    normalizeCheckOutInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Cancels an expected stay if the backend lifecycle permits it.
 *
 * This is distinct from cancelling a reservation.
 */
export async function cancelStay(
  propertyId: ID,
  stayId: ID,
  signal?: AbortSignal,
): Promise<Stay> {
  return apiClient.post<
    Stay,
    Record<string, never>
  >(
    stayActionPath(
      propertyId,
      stayId,
      "cancel",
    ),
    {},
    {
      signal,
    },
  );
}

export const staysApi = {
  list:
    listStays,

  get:
    getStay,

  checkIn,

  checkOut,

  cancel:
    cancelStay,
} as const;

function staysPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/stays`;
}

/**
 * Check-in is a collection-level action because the Stay may not exist until
 * the check-in workflow succeeds.
 */
function checkInPath(
  propertyId: ID,
): string {
  return `${staysPath(
    propertyId,
  )}/check-in`;
}

function stayPath(
  propertyId: ID,
  stayId: ID,
): string {
  const normalizedStayId =
    requiredId(
      stayId,
      "Stay ID",
    );

  return `${staysPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedStayId,
  )}`;
}

function stayActionPath(
  propertyId: ID,
  stayId: ID,
  action:
    | "checkout"
    | "cancel",
): string {
  return `${stayPath(
    propertyId,
    stayId,
  )}/${action}`;
}

function stayListQuery(
  query: ListStaysQuery,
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
    normalizeStayStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const guestId =
    query.guestId?.trim();

  if (guestId) {
    result.guest_id =
      guestId;
  }

  const roomId =
    query.roomId?.trim();

  if (roomId) {
    result.room_id =
      roomId;
  }

  const reservationId =
    query.reservationId
      ?.trim();

  if (reservationId) {
    result.reservation_id =
      reservationId;
  }

  const from =
    query.from?.trim();

  if (from) {
    result.from =
      from;
  }

  const to =
    query.to?.trim();

  if (to) {
    result.to =
      to;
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
