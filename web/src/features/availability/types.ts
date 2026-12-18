import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

import type {
  Money,
} from "@/types/api";

/**
 * A requested availability period.
 *
 * The backend remains authoritative for:
 *
 *   - minimum/maximum stay rules
 *   - arrival/departure boundaries
 *   - timezone interpretation
 *   - same-day booking rules
 */
export interface AvailabilityPeriod {
  from: RFC3339Timestamp;

  to: RFC3339Timestamp;
}

/**
 * Input used to search property inventory.
 */
export interface AvailabilitySearchInput {
  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  adults?: number;

  children?: number;

  room_type?: ID;

  /**
   * Optional requested number of rooms.
   */
  rooms?: number;
}

export interface AvailabilityCheckInput {
  room_type_id: ID;

  check_in: string;

  check_out: string;

  adults: number;

  children: number;
}

export interface AvailabilityNight {
  date: string;

  baseline_inventory: number;

  sellable_inventory: number;

  consumed_inventory: number;

  remaining_inventory: number;

  closed: boolean;

  closed_to_arrival: boolean;

  closed_to_departure: boolean;
}

export interface AvailabilityCheckResult {
  property_id: ID;

  room_type_id: ID;

  check_in: string;

  check_out: string;

  adults: number;

  children: number;

  available: boolean;

  minimum_remaining_inventory: number;

  nights: AvailabilityNight[];
}

/**
 * Availability state for a specific room over the requested period.
 *
 * This is different from the room's current operational status.
 */
export type AvailabilityStatus =
  | "AVAILABLE"
  | "UNAVAILABLE"
  | "BLOCKED"
  | "RESERVED"
  | "OUT_OF_SERVICE";

/**
 * One room/inventory result returned by an availability search.
 */
export interface RoomAvailability {
  room_id: ID;

  property_id: ID;

  room_number?: string;

  room_name?: string;

  room_type?: string;

  status:
    | AvailabilityStatus
    | string;

  /**
   * Maximum occupancy when exposed by the backend.
   */
  capacity?: number;

  /**
   * Price quoted for the requested period, if pricing participates in the
   * availability response.
   */
  total_price?: Money;

  /**
   * Optional nightly rate projection.
   */
  nightly_price?: Money;

  /**
   * Human-readable reason when inventory is unavailable.
   *
   * This should contain a safe public/operational reason, not internal SQL or
   * implementation diagnostics.
   */
  unavailable_reason?: string;
}

/**
 * Property-level availability response.
 */
export interface AvailabilityResult {
  property_id: ID;

  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  adults?: number;

  children?: number;

  requested_rooms?: number;

  available_rooms: RoomAvailability[];

  /**
   * Optional count returned independently of the room collection.
   */
  total_available?: number;
}

/**
 * Calendar-style availability projection.
 *
 * This may be useful for inventory calendars where each date has an aggregate
 * count rather than returning individual rooms.
 */
export interface AvailabilityDay {
  date: string;

  available_rooms: number;

  total_rooms?: number;

  blocked_rooms?: number;

  reserved_rooms?: number;

  out_of_service_rooms?: number;
}

/**
 * Property availability calendar response.
 */
export interface AvailabilityCalendar {
  property_id: ID;

  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  days: AvailabilityDay[];
}

/**
 * Returns true when the availability result explicitly represents bookable
 * inventory.
 *
 * The backend remains authoritative at reservation creation time because
 * availability can change concurrently after the search completes.
 */
export function isAvailable(
  availability:
    | RoomAvailability
    | null
    | undefined,
): boolean {
  return (
    normalizeAvailabilityStatus(
      availability?.status,
    ) === "AVAILABLE"
  );
}

/**
 * Human-readable room identity for availability results.
 */
export function availabilityRoomDisplayName(
  availability:
    | RoomAvailability
    | null
    | undefined,
): string {
  if (!availability) {
    return "";
  }

  const number =
    availability.room_number
      ?.trim();

  const name =
    availability.room_name
      ?.trim();

  if (
    number &&
    name
  ) {
    return `${number} · ${name}`;
  }

  return (
    number ||
    name ||
    availability.room_id
  );
}

/**
 * Normalizes search values before they are sent to the API.
 */
export function normalizeAvailabilitySearchInput(
  input: AvailabilitySearchInput,
): AvailabilitySearchInput {
  if (
    !input.from.trim() ||
    !input.to.trim()
  ) {
    throw new Error(
      "Availability period is required.",
    );
  }

  const result:
    AvailabilitySearchInput = {
    from:
      input.from.trim(),

    to:
      input.to.trim(),
  };

  if (
    input.adults !== undefined
  ) {
    result.adults =
      positiveInteger(
        input.adults,
        "Adults",
      );
  }

  if (
    input.children !==
    undefined
  ) {
    result.children =
      nonNegativeInteger(
        input.children,
        "Children",
      );
  }

  if (
    input.rooms !== undefined
  ) {
    result.rooms =
      positiveInteger(
        input.rooms,
        "Rooms",
      );
  }

  const roomType =
    input.room_type?.trim();

  if (roomType) {
    result.room_type =
      roomType;
  }

  return result;
}

export function normalizeAvailabilityStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return (
    status
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    ""
  );
}

/**
 * Checks whether a transport-level period is chronologically valid.
 *
 * Domain rules such as same-day stays or maximum booking length remain owned
 * by the backend.
 */
export function isValidAvailabilityPeriod(
  period: AvailabilityPeriod,
): boolean {
  const from =
    new Date(period.from);

  const to =
    new Date(period.to);

  if (
    Number.isNaN(
      from.getTime(),
    ) ||
    Number.isNaN(
      to.getTime(),
    )
  ) {
    return false;
  }

  return (
    from.getTime() <
    to.getTime()
  );
}

function positiveInteger(
  value: number,
  label: string,
): number {
  if (
    !Number.isInteger(
      value,
    ) ||
    value < 1
  ) {
    throw new Error(
      `${label} must be a positive integer.`,
    );
  }

  return value;
}

function nonNegativeInteger(
  value: number,
  label: string,
): number {
  if (
    !Number.isInteger(
      value,
    ) ||
    value < 0
  ) {
    throw new Error(
      `${label} must be a non-negative integer.`,
    );
  }

  return value;
}
