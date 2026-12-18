import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Operational room status.
 *
 * The backend remains authoritative for the complete allowed state set and
 * transition rules.
 */
export type RoomStatus =
  | "AVAILABLE"
  | "OCCUPIED"
  | "DIRTY"
  | "CLEANING"
  | "INSPECTING"
  | "OUT_OF_SERVICE"
  | "OUT_OF_ORDER";

/**
 * A physical room within a Gold Crown International Hotel property.
 */
export interface Room {
  id: ID;

  property_id: ID;

  room_type_id?: ID;

  /**
   * Human-readable room number/code.
   *
   * Examples:
   *
   *   101
   *   204A
   *   PENTHOUSE
   */
  number: string;

  name?: string;

  floor?: string;

  room_type?: string;

  status: RoomStatus | string;

  /**
   * Maximum normal occupancy when exposed by the backend.
   */
  capacity?: number;

  /**
   * Optional description shown to operational staff.
   */
  description?: string;

  /**
   * Whether the room is currently enabled for normal hotel operations.
   */
  active?: boolean;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input used when creating a room.
 */
export interface CreateRoomInput {
  number: string;

  name?: string;

  floor?: string;

  room_type?: string;

  capacity?: number;

  description?: string;
}

/**
 * Mutable room fields.
 *
 * property_id and room id are deliberately excluded because they belong to
 * route/resource identity rather than mutable form state.
 */
export interface UpdateRoomInput {
  number?: string;

  name?: string;

  floor?: string;

  room_type?: string;

  status?: RoomStatus | string;

  capacity?: number;

  description?: string;

  active?: boolean;
}

/**
 * Lightweight selector representation.
 */
export interface RoomOption {
  id: ID;

  number: string;

  name?: string;

  room_type?: string;

  status?: RoomStatus | string;
}

/**
 * Converts a room into a selector-friendly option.
 */
export function roomToOption(
  room: Room,
): RoomOption {
  return {
    id:
      room.id,

    number:
      room.number,

    name:
      room.name,

    room_type:
      room.room_type,

    status:
      room.status,
  };
}

/**
 * Staff-facing room identity.
 *
 * Examples:
 *
 *   Room 101
 *   101 · Deluxe King
 */
export function roomDisplayName(
  room:
    | Room
    | RoomOption
    | null
    | undefined,
): string {
  if (!room) {
    return "";
  }

  const number =
    room.number.trim();

  const name =
    room.name?.trim();

  if (
    number &&
    name
  ) {
    return `${number} · ${name}`;
  }

  return (
    number ||
    name ||
    room.id
  );
}

/**
 * Returns true when the room appears available according to the current
 * frontend projection.
 *
 * This does not determine reservation availability. The availability domain
 * remains authoritative for whether a room can be booked for a date range.
 */
export function isRoomOperationallyAvailable(
  room:
    | Room
    | RoomOption
    | null
    | undefined,
): boolean {
  return (
    normalizeRoomStatus(
      room?.status,
    ) === "AVAILABLE"
  );
}

/**
 * Returns true when the room should generally not be offered as normal
 * inventory according to its operational state.
 *
 * Booking availability still belongs to the availability API.
 */
export function isRoomOutOfService(
  room:
    | Room
    | RoomOption
    | null
    | undefined,
): boolean {
  return (
    ["OUT_OF_SERVICE", "OUT_OF_ORDER"].includes(
      normalizeRoomStatus(room?.status),
    )
  );
}

export function normalizeCreateRoomInput(
  input: CreateRoomInput,
): CreateRoomInput {
  return {
    number:
      input.number.trim(),

    name:
      optionalString(
        input.name,
      ),

    floor:
      optionalString(
        input.floor,
      ),

    room_type:
      optionalString(
        input.room_type,
      ),

    capacity:
      normalizeCapacity(
        input.capacity,
      ),

    description:
      optionalString(
        input.description,
      ),
  };
}

export function normalizeUpdateRoomInput(
  input: UpdateRoomInput,
): UpdateRoomInput {
  const result:
    UpdateRoomInput = {};

  if (
    input.number !== undefined
  ) {
    result.number =
      input.number.trim();
  }

  if (
    input.name !== undefined
  ) {
    result.name =
      optionalString(
        input.name,
      );
  }

  if (
    input.floor !== undefined
  ) {
    result.floor =
      optionalString(
        input.floor,
      );
  }

  if (
    input.room_type !== undefined
  ) {
    result.room_type =
      optionalString(
        input.room_type,
      );
  }

  if (
    input.status !== undefined
  ) {
    result.status =
      normalizeRoomStatus(
        input.status,
      );
  }

  if (
    input.capacity !== undefined
  ) {
    result.capacity =
      normalizeCapacity(
        input.capacity,
      );
  }

  if (
    input.description !== undefined
  ) {
    result.description =
      optionalString(
        input.description,
      );
  }

  if (
    input.active !== undefined
  ) {
    result.active =
      input.active;
  }

  return result;
}

export function normalizeRoomStatus(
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

function normalizeCapacity(
  capacity:
    | number
    | undefined,
): number | undefined {
  if (
    capacity === undefined
  ) {
    return undefined;
  }

  if (
    !Number.isInteger(
      capacity,
    ) ||
    capacity < 1
  ) {
    throw new Error(
      "Room capacity must be a positive integer.",
    );
  }

  return capacity;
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
