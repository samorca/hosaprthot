import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreateRoomInput,
  normalizeRoomStatus,
  normalizeUpdateRoomInput,
  type CreateRoomInput,
  type Room,
  type UpdateRoomInput,
} from "@/features/rooms/types";

export interface ListRoomsQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  roomType?: string;

  floor?: string;

  active?: boolean;
}

export interface RoomListResult {
  rooms: Room[];

  meta: PageMeta;
}

export interface RoomTypeOption {
  id: ID;

  name: string;

  code: string;

  status: string;

  occupancy?: {
    max_occupancy: number;
  };
}

type RoomApiRecord = Omit<Room, "status" | "active"> & {
  status: string;
  operational_status: string;
  notes?: string;
};

/**
 * Lists rooms belonging to one property.
 */
export async function listRooms(
  propertyId: ID,
  query: ListRoomsQuery = {},
  signal?: AbortSignal,
): Promise<RoomListResult> {
  const result =
    await apiClient.getWithMeta<
      RoomApiRecord[],
      PageMeta
    >(
      roomsPath(
        propertyId,
      ),
      {
        signal,

        query:
          roomListQuery(
            query,
          ),
      },
    );

  return {
    rooms: result.data.map(mapRoomRecord),

    meta:
      result.meta,
  };
}

export async function listRoomTypes(
  propertyId: ID,
  signal?: AbortSignal,
): Promise<RoomTypeOption[]> {
  const result =
    await apiClient.getWithMeta<
      RoomTypeOption[],
      PageMeta
    >(
      roomTypesPath(propertyId),
      {
        signal,

        query: {
          page: 1,
          page_size: 100,
          status: "ACTIVE",
        },
      },
    );

  return result.data;
}

/**
 * Retrieves a single room while preserving property scope.
 */
export async function getRoom(
  propertyId: ID,
  roomId: ID,
  signal?: AbortSignal,
): Promise<Room> {
  const result = await apiClient.get<RoomApiRecord>(
    roomPath(propertyId, roomId),
    { signal },
  );
  return mapRoomRecord(result);
}

/**
 * Creates a room inside a property.
 *
 * The property identifier is taken from the route rather than duplicated in
 * the request body.
 */
export async function createRoom(
  propertyId: ID,
  input: CreateRoomInput,
  signal?: AbortSignal,
): Promise<Room> {
  const result = await apiClient.post<
    RoomApiRecord,
    CreateRoomInput
  >(
    roomsPath(
      propertyId,
    ),
    normalizeCreateRoomInput(
      input,
    ),
    {
      signal,
    },
  );
  return mapRoomRecord(result);
}

/**
 * Updates mutable room fields.
 */
export async function updateRoom(
  propertyId: ID,
  roomId: ID,
  input: UpdateRoomInput,
  signal?: AbortSignal,
): Promise<Room> {
  const result = await apiClient.put<
    RoomApiRecord,
    UpdateRoomInput
  >(
    roomPath(
      propertyId,
      roomId,
    ),
    normalizeUpdateRoomInput(
      input,
    ),
    {
      signal,
    },
  );
  return mapRoomRecord(result);
}

/**
 * Deletes/deactivates a room according to the backend room-domain contract.
 *
 * The frontend does not assume whether persistence is hard-delete,
 * soft-delete, or lifecycle deactivation.
 */
export async function deleteRoom(
  propertyId: ID,
  roomId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    roomPath(
      propertyId,
      roomId,
    ),
    {
      signal,
    },
  );
}

export const roomsApi = {
  list:
    listRooms,

  listRoomTypes:
    listRoomTypes,

  get:
    getRoom,

  create:
    createRoom,

  update:
    updateRoom,

  delete:
    deleteRoom,
} as const;

function roomsPath(
  propertyId: ID,
): string {
  return `${propertyPath(propertyId)}/rooms`;
}

function roomTypesPath(
  propertyId: ID,
): string {
  return `${propertyPath(propertyId)}/room-types`;
}

function propertyPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(propertyId, "Property ID");

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}`;
}

function roomPath(
  propertyId: ID,
  roomId: ID,
): string {
  const normalizedRoomId =
    requiredId(
      roomId,
      "Room ID",
    );

  return `${roomsPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedRoomId,
  )}`;
}

function roomListQuery(
  query: ListRoomsQuery,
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
    normalizeRoomStatus(
      query.status,
    );

  if (status) {
    result.operational_status =
      status;
  }

  const roomType =
    query.roomType?.trim();

  if (roomType) {
    result.room_type_id =
      roomType;
  }

  const floor =
    query.floor?.trim();

  if (floor) {
    result.floor =
      floor;
  }

  if (
    query.active !==
    undefined
  ) {
    result.active =
      query.active;
  }

  return result;
}

function mapRoomRecord(
  room: RoomApiRecord,
): Room {
  const {
    status: lifecycleStatus,
    operational_status: operationalStatus,
    notes,
    ...fields
  } = room;

  return {
    ...fields,
    status: operationalStatus,
    active: lifecycleStatus === "ACTIVE",
    description: notes,
  };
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
