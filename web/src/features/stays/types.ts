import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common stay lifecycle states understood by the frontend.
 *
 * The backend stay domain remains authoritative for valid states and
 * transitions.
 */
export type StayStatus =
  | "EXPECTED"
  | "CHECKED_IN"
  | "IN_HOUSE"
  | "CHECKED_OUT"
  | "CANCELLED";

/**
 * Lightweight guest projection embedded in a stay.
 *
 * Full guest data remains owned by the guests domain.
 */
export interface StayGuest {
  id: ID;

  first_name?: string;

  last_name?: string;

  email?: string;

  phone?: string;
}

/**
 * Lightweight room projection embedded in a stay.
 *
 * Full room state remains owned by the rooms domain.
 */
export interface StayRoom {
  id: ID;

  number?: string;

  name?: string;

  room_type?: string;
}

/**
 * Gold Crown International Hotel operational stay projection.
 *
 * A Stay represents actual or expected occupancy. It should not be collapsed
 * into the Reservation model because booking lifecycle and occupancy
 * lifecycle are different business concepts.
 */
export interface Stay {
  id: ID;

  property_id: ID;

  reservation_id?: ID;

  guest_id: ID;

  room_id: ID;

  guest?: StayGuest;

  room?: StayRoom;

  status:
    | StayStatus
    | string;

  /**
   * Planned arrival/departure inherited from or associated with the booking.
   */
  expected_arrival_at?:
    RFC3339Timestamp;

  expected_departure_at?:
    RFC3339Timestamp;

  /**
   * Actual operational timestamps.
   */
  checked_in_at?:
    RFC3339Timestamp;

  checked_out_at?:
    RFC3339Timestamp;

  /**
   * Optional staff notes associated specifically with occupancy.
   */
  notes?: string;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input used when starting a stay/checking in.
 *
 * The backend must verify the reservation, guest, room, property, and current
 * lifecycle state before allowing check-in.
 */
export interface CheckInInput {
  reservation_id?: ID;

  guest_id: ID;

  room_id: ID;

  checked_in_at?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * Input used for checkout.
 */
export interface CheckOutInput {
  checked_out_at?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * General stay list filters.
 */
export interface StayFilters {
  search?: string;

  status?: string;

  guest_id?: ID;

  room_id?: ID;

  reservation_id?: ID;

  from?: RFC3339Timestamp;

  to?: RFC3339Timestamp;
}

/**
 * Human-readable guest identity for normal stay listings.
 */
export function stayGuestName(
  stay:
    | Stay
    | null
    | undefined,
): string {
  if (!stay) {
    return "";
  }

  const guest =
    stay.guest;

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

    if (
      guest.phone?.trim()
    ) {
      return guest.phone.trim();
    }
  }

  return stay.guest_id;
}

/**
 * Human-readable room identity.
 */
export function stayRoomName(
  stay:
    | Stay
    | null
    | undefined,
): string {
  if (!stay) {
    return "";
  }

  const room =
    stay.room;

  if (room) {
    const number =
      room.number?.trim();

    const name =
      room.name?.trim();

    if (
      number &&
      name
    ) {
      return `${number} · ${name}`;
    }

    if (number) {
      return number;
    }

    if (name) {
      return name;
    }
  }

  return stay.room_id;
}

/**
 * Reservation reference for a stay.
 */
export function stayReservationReference(
  stay:
    | Stay
    | null
    | undefined,
): string {
  if (!stay) {
    return "";
  }

  return (
    stay.reservation_id ??
    "Direct stay"
  );
}

export function normalizeStayStatus(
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
 * Returns true while the guest currently appears to be occupying the
 * property according to the frontend projection.
 *
 * The backend remains authoritative.
 */
export function isInHouseStay(
  stay:
    | Stay
    | null
    | undefined,
): boolean {
  const status =
    normalizeStayStatus(
      stay?.status,
    );

  return (
    status === "CHECKED_IN" ||
    status === "IN_HOUSE"
  );
}

export function isCheckedOutStay(
  stay:
    | Stay
    | null
    | undefined,
): boolean {
  return (
    normalizeStayStatus(
      stay?.status,
    ) === "CHECKED_OUT"
  );
}

/**
 * Creates a normalized check-in request.
 */
export function normalizeCheckInInput(
  input: CheckInInput,
): CheckInInput {
  const result:
    CheckInInput = {
    guest_id:
      requiredId(
        input.guest_id,
        "Guest ID",
      ),

    room_id:
      requiredId(
        input.room_id,
        "Room ID",
      ),
  };

  if (
    input.reservation_id !==
    undefined
  ) {
    result.reservation_id =
      requiredId(
        input.reservation_id,
        "Reservation ID",
      );
  }

  const checkedInAt =
    optionalString(
      input.checked_in_at,
    );

  if (checkedInAt) {
    result.checked_in_at =
      checkedInAt;
  }

  const notes =
    optionalString(
      input.notes,
    );

  if (notes) {
    result.notes =
      notes;
  }

  return result;
}

/**
 * Creates a normalized checkout request.
 */
export function normalizeCheckOutInput(
  input: CheckOutInput,
): CheckOutInput {
  const result:
    CheckOutInput = {};

  const checkedOutAt =
    optionalString(
      input.checked_out_at,
    );

  if (checkedOutAt) {
    result.checked_out_at =
      checkedOutAt;
  }

  const notes =
    optionalString(
      input.notes,
    );

  if (notes) {
    result.notes =
      notes;
  }

  return result;
}

function requiredId(
  value: ID,
  label: string,
): ID {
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
