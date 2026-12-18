import type {
  ID,
  Money,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common reservation lifecycle states understood by the frontend.
 *
 * The Go reservation domain remains authoritative for the actual allowed
 * states and transitions.
 */
export type ReservationStatus =
  | "PENDING"
  | "CONFIRMED"
  | "CANCELLED"
  | "CHECKED_IN"
  | "CHECKED_OUT"
  | "NO_SHOW";

/**
 * Reservation source/channel when exposed by the backend.
 */
export type ReservationSource =
  | "DIRECT"
  | "PHONE"
  | "EMAIL"
  | "WALK_IN"
  | "ONLINE"
  | "AGENT"
  | "OTHER";

/**
 * Lightweight guest projection embedded in reservation responses.
 *
 * Full guest data belongs to the guest domain.
 */
export interface ReservationGuest {
  id?: ID;

  first_name?: string;

  last_name?: string;

  email?: string;

  phone?: string;

  travel_from_country?: string;

  travel_to_country?: string;
}

/**
 * Lightweight room projection embedded in reservation responses.
 *
 * Full room state belongs to the room domain.
 */
export interface ReservationRoom {
  id: ID;

  number?: string;

  name?: string;

  room_type?: string;
}

/**
 * Gold Crown International Hotel reservation projection.
 */
export interface Reservation {
  id: ID;

  property_id: ID;

  /**
   * Human-readable booking/reference code when provided by the backend.
   */
  reference?: string;

  status:
    | ReservationStatus
    | string;

  source?:
    | ReservationSource
    | string;

  guest_id?: ID;

  guest?: ReservationGuest;

  room_id?: ID;

  room?: ReservationRoom;

  arrival_at: RFC3339Timestamp;

  departure_at: RFC3339Timestamp;

  adults?: number;

  children?: number;

  /**
   * Pricing captured by the reservation.
   *
   * The pricing domain owns quoting/rate rules. A reservation may retain the
   * authoritative booked amount separately from later pricing changes.
   */
  total_price?: Money;

  currency?: string;

  special_requests?: string;

  notes?: string;

  confirmed_at?: RFC3339Timestamp;

  cancelled_at?: RFC3339Timestamp;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input for creating a reservation.
 *
 * Reservation creation must still revalidate:
 *
 *   - availability
 *   - pricing
 *   - guest/property access
 *   - room/property ownership
 *   - lifecycle rules
 *
 * on the backend.
 */
export interface CreateReservationInput {
  guest_id: ID;

  room_id: ID;

  arrival_at: RFC3339Timestamp;

  departure_at: RFC3339Timestamp;

  adults: number;

  children?: number;

  source?: ReservationSource | string;

  special_requests?: string;

  /**
   * Optional idempotency key if the backend route accepts it as part of the
   * request contract.
   */
  idempotency_key?: string;
}

/**
 * Mutable reservation fields.
 *
 * Lifecycle actions such as cancellation/check-in should ideally use explicit
 * action endpoints rather than arbitrary status mutation when the backend
 * models those transitions as domain operations.
 */
export interface UpdateReservationInput {
  room_id?: ID;

  arrival_at?: RFC3339Timestamp;

  departure_at?: RFC3339Timestamp;

  adults?: number;

  children?: number;

  source?: ReservationSource | string;

  special_requests?: string;

  notes?: string;
}

/**
 * Input for explicit reservation cancellation.
 */
export interface CancelReservationInput {
  reason?: string;
}

/**
 * Reservation list filters.
 */
export interface ReservationFilters {
  search?: string;

  status?: string;

  arrival_from?: RFC3339Timestamp;

  arrival_to?: RFC3339Timestamp;

  departure_from?: RFC3339Timestamp;

  departure_to?: RFC3339Timestamp;

  guest_id?: ID;

  room_id?: ID;
}

/**
 * Frontend convenience projection of the reservation's guest name.
 */
export function reservationGuestName(
  reservation:
    | Reservation
    | null
    | undefined,
): string {
  if (!reservation) {
    return "";
  }

  const guest =
    reservation.guest;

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

  return reservation.guest_id ||
    "Unknown guest";
}

/**
 * Staff-facing room name for a reservation.
 */
export function reservationRoomName(
  reservation:
    | Reservation
    | null
    | undefined,
): string {
  if (!reservation) {
    return "";
  }

  const room =
    reservation.room;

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

  return reservation.room_id ||
    "Unassigned";
}

/**
 * Human-readable reservation identity.
 */
export function reservationDisplayReference(
  reservation:
    | Reservation
    | null
    | undefined,
): string {
  if (!reservation) {
    return "";
  }

  return (
    reservation.reference
      ?.trim() ||
    reservation.id
  );
}

export function normalizeReservationStatus(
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

export function normalizeReservationSource(
  source:
    | string
    | null
    | undefined,
): string {
  return (
    source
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
 * Transport-level validity check for a reservation period.
 *
 * The backend remains authoritative for business rules such as:
 *
 *   - same-day stays
 *   - maximum stay length
 *   - arrival/departure cutoffs
 *   - property timezone rules
 */
export function isValidReservationPeriod(
  arrivalAt: RFC3339Timestamp,
  departureAt: RFC3339Timestamp,
): boolean {
  const arrival =
    new Date(arrivalAt);

  const departure =
    new Date(departureAt);

  if (
    Number.isNaN(
      arrival.getTime(),
    ) ||
    Number.isNaN(
      departure.getTime(),
    )
  ) {
    return false;
  }

  return (
    departure.getTime() >
    arrival.getTime()
  );
}

/**
 * Normalizes reservation creation data before transport.
 */
export function normalizeCreateReservationInput(
  input: CreateReservationInput,
): CreateReservationInput {
  const guestId =
    requiredString(
      input.guest_id,
      "Guest ID",
    );

  const roomId =
    requiredString(
      input.room_id,
      "Room ID",
    );

  const arrivalAt =
    requiredString(
      input.arrival_at,
      "Arrival",
    );

  const departureAt =
    requiredString(
      input.departure_at,
      "Departure",
    );

  if (
    !isValidReservationPeriod(
      arrivalAt,
      departureAt,
    )
  ) {
    throw new Error(
      "Departure must be after arrival.",
    );
  }

  const result:
    CreateReservationInput = {
    guest_id:
      guestId,

    room_id:
      roomId,

    arrival_at:
      arrivalAt,

    departure_at:
      departureAt,

    adults:
      positiveInteger(
        input.adults,
        "Adults",
      ),
  };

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

  const source =
    normalizeReservationSource(
      input.source,
    );

  if (source) {
    result.source =
      source;
  }

  const specialRequests =
    optionalString(
      input.special_requests,
    );

  if (specialRequests) {
    result.special_requests =
      specialRequests;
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

/**
 * Normalizes editable reservation fields.
 */
export function normalizeUpdateReservationInput(
  input: UpdateReservationInput,
): UpdateReservationInput {
  const result:
    UpdateReservationInput = {};

  if (
    input.room_id !==
    undefined
  ) {
    result.room_id =
      requiredString(
        input.room_id,
        "Room ID",
      );
  }

  if (
    input.arrival_at !==
    undefined
  ) {
    result.arrival_at =
      requiredString(
        input.arrival_at,
        "Arrival",
      );
  }

  if (
    input.departure_at !==
    undefined
  ) {
    result.departure_at =
      requiredString(
        input.departure_at,
        "Departure",
      );
  }

  if (
    result.arrival_at &&
    result.departure_at &&
    !isValidReservationPeriod(
      result.arrival_at,
      result.departure_at,
    )
  ) {
    throw new Error(
      "Departure must be after arrival.",
    );
  }

  if (
    input.adults !==
    undefined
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
    input.source !==
    undefined
  ) {
    result.source =
      normalizeReservationSource(
        input.source,
      );
  }

  if (
    input.special_requests !==
    undefined
  ) {
    result.special_requests =
      optionalString(
        input.special_requests,
      );
  }

  if (
    input.notes !== undefined
  ) {
    result.notes =
      optionalString(
        input.notes,
      );
  }

  return result;
}

export function normalizeCancelReservationInput(
  input: CancelReservationInput,
): CancelReservationInput {
  return {
    reason:
      optionalString(
        input.reason,
      ),
  };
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
