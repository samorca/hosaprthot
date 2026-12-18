import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCancelReservationInput,
  normalizeCreateReservationInput,
  normalizeReservationStatus,
  normalizeUpdateReservationInput,
  type CancelReservationInput,
  type CreateReservationInput,
  type Reservation,
  type UpdateReservationInput,
} from "@/features/reservations/types";

export interface ListReservationsQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  arrivalFrom?: string;

  arrivalTo?: string;

  departureFrom?: string;

  departureTo?: string;

  guestId?: ID;

  roomId?: ID;
}

export interface ReservationListResult {
  reservations: Reservation[];

  meta: PageMeta;
}

/**
 * Lists reservations for one property.
 */
export async function listReservations(
  propertyId: ID,
  query: ListReservationsQuery = {},
  signal?: AbortSignal,
): Promise<ReservationListResult> {
  const result =
    await apiClient.getWithMeta<
      Reservation[],
      PageMeta
    >(
      reservationsPath(
        propertyId,
      ),
      {
        signal,

        query:
          reservationListQuery(
            query,
          ),
      },
    );

  return {
    reservations:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one reservation within a property.
 *
 * Keeping propertyId in the route preserves the property boundary in the
 * frontend request as well as in the backend authorization layer.
 */
export async function getReservation(
  propertyId: ID,
  reservationId: ID,
  signal?: AbortSignal,
): Promise<Reservation> {
  return apiClient.get<
    Reservation
  >(
    reservationPath(
      propertyId,
      reservationId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a reservation.
 *
 * This operation must be treated as authoritative on the backend. A previous
 * availability search or pricing quote can become stale due to concurrent
 * bookings or rate changes.
 *
 * The backend therefore needs to revalidate:
 *
 *   - property access
 *   - guest
 *   - room/property ownership
 *   - requested stay period
 *   - availability
 *   - pricing
 *   - lifecycle rules
 */
export async function createReservation(
  propertyId: ID,
  input: CreateReservationInput,
  signal?: AbortSignal,
): Promise<Reservation> {
  const normalized =
    normalizeCreateReservationInput(
      input,
    );

  return apiClient.post<
    Reservation,
    CreateReservationInput
  >(
    reservationsPath(
      propertyId,
    ),
    normalized,
    {
      signal,
    },
  );
}

/**
 * Updates editable reservation details.
 *
 * Lifecycle transitions should use explicit action endpoints below instead of
 * arbitrary status mutation.
 */
export async function updateReservation(
  propertyId: ID,
  reservationId: ID,
  input: UpdateReservationInput,
  signal?: AbortSignal,
): Promise<Reservation> {
  return apiClient.put<
    Reservation,
    UpdateReservationInput
  >(
    reservationPath(
      propertyId,
      reservationId,
    ),
    normalizeUpdateReservationInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Confirms a reservation through an explicit lifecycle operation.
 */
export async function confirmReservation(
  propertyId: ID,
  reservationId: ID,
  signal?: AbortSignal,
): Promise<Reservation> {
  return apiClient.post<
    Reservation,
    Record<string, never>
  >(
    reservationActionPath(
      propertyId,
      reservationId,
      "confirm",
    ),
    {},
    {
      signal,
    },
  );
}

/**
 * Cancels a reservation through an explicit lifecycle operation.
 */
export async function cancelReservation(
  propertyId: ID,
  reservationId: ID,
  input: CancelReservationInput = {},
  signal?: AbortSignal,
): Promise<Reservation> {
  return apiClient.post<
    Reservation,
    CancelReservationInput
  >(
    reservationActionPath(
      propertyId,
      reservationId,
      "cancel",
    ),
    normalizeCancelReservationInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Deletes a reservation only if the backend domain permits deletion.
 *
 * Normal operational cancellation should use cancelReservation().
 */
export async function deleteReservation(
  propertyId: ID,
  reservationId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    reservationPath(
      propertyId,
      reservationId,
    ),
    {
      signal,
    },
  );
}

export const reservationsApi = {
  list:
    listReservations,

  get:
    getReservation,

  create:
    createReservation,

  update:
    updateReservation,

  confirm:
    confirmReservation,

  cancel:
    cancelReservation,

  delete:
    deleteReservation,
} as const;

function reservationsPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/reservations`;
}

function reservationPath(
  propertyId: ID,
  reservationId: ID,
): string {
  const normalizedReservationId =
    requiredId(
      reservationId,
      "Reservation ID",
    );

  return `${reservationsPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedReservationId,
  )}`;
}

function reservationActionPath(
  propertyId: ID,
  reservationId: ID,
  action: "confirm" | "cancel",
): string {
  return `${reservationPath(
    propertyId,
    reservationId,
  )}/${action}`;
}

function reservationListQuery(
  query: ListReservationsQuery,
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
    normalizeReservationStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const arrivalFrom =
    query.arrivalFrom
      ?.trim();

  if (arrivalFrom) {
    result.arrival_from =
      arrivalFrom;
  }

  const arrivalTo =
    query.arrivalTo
      ?.trim();

  if (arrivalTo) {
    result.arrival_to =
      arrivalTo;
  }

  const departureFrom =
    query.departureFrom
      ?.trim();

  if (departureFrom) {
    result.departure_from =
      departureFrom;
  }

  const departureTo =
    query.departureTo
      ?.trim();

  if (departureTo) {
    result.departure_to =
      departureTo;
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
