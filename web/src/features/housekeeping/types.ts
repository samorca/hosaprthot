import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common housekeeping task lifecycle states.
 *
 * The Go housekeeping domain remains authoritative for the definitive state
 * machine and transition rules.
 */
export type HousekeepingStatus =
  | "PENDING"
  | "ASSIGNED"
  | "IN_PROGRESS"
  | "COMPLETED"
  | "INSPECTION_REQUIRED"
  | "CANCELLED";

/**
 * Operational housekeeping priority.
 */
export type HousekeepingPriority =
  | "LOW"
  | "NORMAL"
  | "HIGH"
  | "URGENT";

/**
 * Common housekeeping task categories.
 */
export type HousekeepingTaskType =
  | "CHECKOUT_CLEAN"
  | "STAYOVER_CLEAN"
  | "DEEP_CLEAN"
  | "TURNDOWN"
  | "INSPECTION"
  | "LINEN_CHANGE"
  | "OTHER";

/**
 * Lightweight room projection embedded in housekeeping responses.
 *
 * Full room state remains owned by the rooms domain.
 */
export interface HousekeepingRoom {
  id: ID;

  number?: string;

  name?: string;

  floor?: string;

  room_type?: string;
}

/**
 * Lightweight assignee projection.
 *
 * Full user/account state belongs to the users/auth domains.
 */
export interface HousekeepingAssignee {
  id: ID;

  first_name?: string;

  last_name?: string;

  email?: string;
}

/**
 * Gold Crown International Hotel housekeeping work item.
 */
export interface HousekeepingTask {
  id: ID;

  property_id: ID;

  room_id: ID;

  room?: HousekeepingRoom;

  /**
   * Optional stay association.
   *
   * For example, a checkout clean may be generated from a completed stay.
   */
  stay_id?: ID;

  type:
    | HousekeepingTaskType
    | string;

  status:
    | HousekeepingStatus
    | string;

  priority?:
    | HousekeepingPriority
    | string;

  assigned_to?: ID;

  assignee?:
    HousekeepingAssignee;

  scheduled_for?:
    RFC3339Timestamp;

  started_at?:
    RFC3339Timestamp;

  completed_at?:
    RFC3339Timestamp;

  inspected_at?:
    RFC3339Timestamp;

  notes?: string;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input for manually creating housekeeping work.
 */
export interface CreateHousekeepingTaskInput {
  room_id: ID;

  stay_id?: ID;

  type:
    | HousekeepingTaskType
    | string;

  priority?:
    | HousekeepingPriority
    | string;

  assigned_to?: ID;

  scheduled_for?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * Mutable housekeeping fields that do not represent lifecycle transitions.
 *
 * Start/completion actions should use explicit service operations where the
 * backend exposes them.
 */
export interface UpdateHousekeepingTaskInput {
  priority?:
    | HousekeepingPriority
    | string;

  assigned_to?: ID;

  scheduled_for?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * Assignment action.
 */
export interface AssignHousekeepingTaskInput {
  user_id: ID;
}

/**
 * Completion action.
 */
export interface CompleteHousekeepingTaskInput {
  completed_at?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * Inspection action.
 */
export interface InspectHousekeepingTaskInput {
  inspected_at?:
    RFC3339Timestamp;

  notes?: string;
}

/**
 * Human-readable room identity.
 */
export function housekeepingRoomName(
  task:
    | HousekeepingTask
    | null
    | undefined,
): string {
  if (!task) {
    return "";
  }

  const room =
    task.room;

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

  return "Room details unavailable";
}

/**
 * Human-readable assignee label.
 */
export function housekeepingAssigneeName(
  task:
    | HousekeepingTask
    | null
    | undefined,
): string {
  if (!task) {
    return "";
  }

  const assignee =
    task.assignee;

  if (assignee) {
    const name = [
      assignee.first_name,
      assignee.last_name,
    ]
      .map(
        (value) =>
          value?.trim(),
      )
      .filter(Boolean)
      .join(" ");

    if (name) {
      return name;
    }

    if (
      assignee.email?.trim()
    ) {
      return assignee.email.trim();
    }
  }

  return task.assigned_to
    ? "Assigned staff member"
    : "Unassigned";
}

export function normalizeHousekeepingStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function normalizeHousekeepingPriority(
  priority:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    priority,
  );
}

export function normalizeHousekeepingTaskType(
  type:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    type,
  );
}

/**
 * Returns true when the task still requires operational work.
 */
export function isOpenHousekeepingTask(
  task:
    | HousekeepingTask
    | null
    | undefined,
): boolean {
  const status =
    normalizeHousekeepingStatus(
      task?.status,
    );

  return (
    status === "PENDING" ||
    status === "ASSIGNED" ||
    status === "IN_PROGRESS" ||
    status ===
      "INSPECTION_REQUIRED"
  );
}

export function normalizeCreateHousekeepingTaskInput(
  input:
    CreateHousekeepingTaskInput,
): CreateHousekeepingTaskInput {
  const result:
    CreateHousekeepingTaskInput = {
    room_id:
      requiredId(
        input.room_id,
        "Room ID",
      ),

    type:
      requiredEnum(
        input.type,
        "Task type",
      ),
  };

  const stayId =
    optionalString(
      input.stay_id,
    );

  if (stayId) {
    result.stay_id =
      stayId;
  }

  const priority =
    normalizeHousekeepingPriority(
      input.priority,
    );

  if (priority) {
    result.priority =
      priority;
  }

  const assignedTo =
    optionalString(
      input.assigned_to,
    );

  if (assignedTo) {
    result.assigned_to =
      assignedTo;
  }

  const scheduledFor =
    optionalString(
      input.scheduled_for,
    );

  if (scheduledFor) {
    result.scheduled_for =
      scheduledFor;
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

export function normalizeUpdateHousekeepingTaskInput(
  input:
    UpdateHousekeepingTaskInput,
): UpdateHousekeepingTaskInput {
  const result:
    UpdateHousekeepingTaskInput = {};

  if (
    input.priority !==
    undefined
  ) {
    result.priority =
      normalizeHousekeepingPriority(
        input.priority,
      );
  }

  if (
    input.assigned_to !==
    undefined
  ) {
    result.assigned_to =
      optionalString(
        input.assigned_to,
      );
  }

  if (
    input.scheduled_for !==
    undefined
  ) {
    result.scheduled_for =
      optionalString(
        input.scheduled_for,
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

export function normalizeAssignHousekeepingTaskInput(
  input:
    AssignHousekeepingTaskInput,
): AssignHousekeepingTaskInput {
  return {
    user_id:
      requiredId(
        input.user_id,
        "User ID",
      ),
  };
}

export function normalizeCompleteHousekeepingTaskInput(
  input:
    CompleteHousekeepingTaskInput,
): CompleteHousekeepingTaskInput {
  return {
    completed_at:
      optionalString(
        input.completed_at,
      ),

    notes:
      optionalString(
        input.notes,
      ),
  };
}

export function normalizeInspectHousekeepingTaskInput(
  input:
    InspectHousekeepingTaskInput,
): InspectHousekeepingTaskInput {
  return {
    inspected_at:
      optionalString(
        input.inspected_at,
      ),

    notes:
      optionalString(
        input.notes,
      ),
  };
}

function normalizeEnum(
  value:
    | string
    | null
    | undefined,
): string {
  return (
    value
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    ""
  );
}

function requiredEnum(
  value: string,
  label: string,
): string {
  const normalized =
    normalizeEnum(value);

  if (!normalized) {
    throw new Error(
      `${label} is required.`,
    );
  }

  return normalized;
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
