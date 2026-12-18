import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreateGuestInput,
  normalizeGuestStatus,
  normalizeUpdateGuestInput,
  type CreateGuestInput,
  type Guest,
  type UpdateGuestInput,
} from "@/features/guests/types";

export interface ListGuestsQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  email?: string;

  phone?: string;
}

export interface GuestListResult {
  guests: Guest[];

  meta: PageMeta;
}

/**
 * Lists guests belonging to or visible within one property.
 */
export async function listGuests(
  propertyId: ID,
  query: ListGuestsQuery = {},
  signal?: AbortSignal,
): Promise<GuestListResult> {
  const result =
    await apiClient.getWithMeta<
      Guest[],
      PageMeta
    >(
      guestsPath(
        propertyId,
      ),
      {
        signal,

        query:
          guestListQuery(
            query,
          ),
      },
    );

  return {
    guests:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Searches guests for reservation/front-desk selection.
 *
 * The endpoint currently reuses the property guest collection with the
 * shared search query rather than introducing a second guessed HTTP route.
 */
export async function searchGuests(
  propertyId: ID,
  search: string,
  signal?: AbortSignal,
): Promise<Guest[]> {
  const normalizedSearch =
    search.trim();

  if (!normalizedSearch) {
    return [];
  }

  const result =
    await listGuests(
      propertyId,
      {
        page: 1,

        pageSize: 20,

        search:
          normalizedSearch,
      },
      signal,
    );

  return result.guests;
}

/**
 * Retrieves one guest while preserving the property boundary in the URL.
 */
export async function getGuest(
  propertyId: ID,
  guestId: ID,
  signal?: AbortSignal,
): Promise<Guest> {
  return apiClient.get<Guest>(
    guestPath(
      propertyId,
      guestId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a guest within a property.
 *
 * Sensitive fields remain part of the explicit guest contract rather than
 * being copied into generic metadata.
 */
export async function createGuest(
  propertyId: ID,
  input: CreateGuestInput,
  signal?: AbortSignal,
): Promise<Guest> {
  return apiClient.post<
    Guest,
    CreateGuestInput
  >(
    guestsPath(
      propertyId,
    ),
    normalizeCreateGuestInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates mutable guest information.
 */
export async function updateGuest(
  propertyId: ID,
  guestId: ID,
  input: UpdateGuestInput,
  signal?: AbortSignal,
): Promise<Guest> {
  return apiClient.put<
    Guest,
    UpdateGuestInput
  >(
    guestPath(
      propertyId,
      guestId,
    ),
    normalizeUpdateGuestInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Deletes/deactivates a guest only according to the backend guest-domain
 * contract.
 *
 * Guest records may be referenced by reservations, stays, billing, payments,
 * or audit records, so the frontend does not assume physical deletion.
 */
export async function deleteGuest(
  propertyId: ID,
  guestId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    guestPath(
      propertyId,
      guestId,
    ),
    {
      signal,
    },
  );
}

export const guestsApi = {
  list:
    listGuests,

  search:
    searchGuests,

  get:
    getGuest,

  create:
    createGuest,

  update:
    updateGuest,

  delete:
    deleteGuest,
} as const;

function guestsPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/guests`;
}

function guestPath(
  propertyId: ID,
  guestId: ID,
): string {
  const normalizedGuestId =
    requiredId(
      guestId,
      "Guest ID",
    );

  return `${guestsPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedGuestId,
  )}`;
}

function guestListQuery(
  query: ListGuestsQuery,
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
    normalizeGuestStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const email =
    query.email
      ?.trim()
      .toLowerCase();

  if (email) {
    result.email =
      email;
  }

  const phone =
    query.phone?.trim();

  if (phone) {
    result.phone =
      phone;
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
