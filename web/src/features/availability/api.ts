import {
  apiClient,
} from "@/api/client";

import type {
  ID,
} from "@/types/api";

import {
  normalizeAvailabilitySearchInput,
  type AvailabilityCheckInput,
  type AvailabilityCheckResult,
  type AvailabilityResult,
  type AvailabilitySearchInput,
} from "@/features/availability/types";

export async function checkAvailability(
  propertyId: ID,
  input: AvailabilityCheckInput,
  signal?: AbortSignal,
  isPublic = false,
): Promise<AvailabilityCheckResult> {
  const normalizedPropertyId =
    requiredId(propertyId, "Property ID");

  return apiClient.post<
    AvailabilityCheckResult,
    AvailabilityCheckInput
  >(
    `${isPublic ? "/api/v1/public" : "/api/v1"}/properties/${encodeURIComponent(
      normalizedPropertyId,
    )}/availability/check`,
    input,
    {
      signal,
    },
  );
}

/**
 * Adapts the aggregate availability API to the legacy room-list shape used by
 * the reservation and public booking screens.
 */
export async function searchAvailability(
  propertyId: ID,
  input: AvailabilitySearchInput,
  signal?: AbortSignal,
  isPublic = false,
): Promise<AvailabilityResult> {
  const normalized =
    normalizeAvailabilitySearchInput(input);

  const roomTypeId =
    requiredId(
      normalized.room_type ?? "",
      "Room type ID",
    );

  const requestedRooms =
    normalized.rooms ?? 1;

  const result =
    await checkAvailability(
      propertyId,
      {
        room_type_id: roomTypeId,
        check_in: dateOnly(normalized.from, "Arrival"),
        check_out: dateOnly(normalized.to, "Departure"),
        adults: normalized.adults ?? 1,
        children: normalized.children ?? 0,
      },
      signal,
      isPublic,
    );

  const available =
    result.available &&
    result.minimum_remaining_inventory >= requestedRooms;

  return {
    property_id: result.property_id,
    from: normalized.from,
    to: normalized.to,
    adults: result.adults,
    children: result.children,
    requested_rooms: requestedRooms,
    total_available: result.minimum_remaining_inventory,
    available_rooms: [
      {
        room_id: result.room_type_id,
        property_id: result.property_id,
        room_name: "Room-type inventory",
        room_type: normalized.room_type,
        status: available
          ? "AVAILABLE"
          : "UNAVAILABLE",
        unavailable_reason: available
          ? undefined
          : `Only ${result.minimum_remaining_inventory} room(s) remain for this stay.`,
      },
    ],
  };
}

export const availabilityApi = {
  search: searchAvailability,
  check: checkAvailability,
} as const;

function dateOnly(
  value: string,
  label: string,
): string {
  const date =
    value.trim().slice(0, 10);

  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) {
    throw new Error(
      `${label} date is invalid.`,
    );
  }

  return date;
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
