import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common maintenance lifecycle states understood by the frontend.
 *
 * The backend maintenance domain remains authoritative for the complete
 * allowed state set and lifecycle transitions.
 */
export type MaintenanceStatus =
  | "OPEN"
  | "ASSIGNED"
  | "IN_PROGRESS"
  | "ON_HOLD"
  | "RESOLVED"
  | "CLOSED"
  | "CANCELLED";

/**
 * Operational maintenance priority.
 */
export type MaintenancePriority =
  | "LOW"
  | "NORMAL"
  | "HIGH"
  | "URGENT";

/**
 * Common maintenance categories.
 *
 * The backend may expose additional categories without breaking the
 * frontend because model fields also accept string values.
 */
export type MaintenanceCategory =
  | "ELECTRICAL"
  | "PLUMBING"
  | "HVAC"
  | "FURNITURE"
  | "APPLIANCE"
  | "SAFETY"
  | "STRUCTURAL"
  | "IT"
  | "GENERAL"
  | "OTHER";

/**
 * Lightweight room projection embedded in maintenance responses.
 *
 * Full room state remains owned by the rooms domain.
 */
export interface MaintenanceRoom {
  id: ID;

  number?: string;

  name?: string;

  floor?: string;

  room_type?: string;
}

/**
 * Lightweight user projection for assignment/reporting.
 *
 * Full identity and authorization remain owned by users/auth.
 */
export interface MaintenanceUser {
  id: ID;

  first_name?: string;

  last_name?: string;

  email?: string;
}

/**
 * Gold Crown International Hotel maintenance work item.
 *
 * A maintenance issue may be room-specific or property-wide. room_id is
 * therefore optional.
 */
export interface MaintenanceIssue {
  id: ID;

  property_id: ID;

  room_id?: ID;

  room?: MaintenanceRoom;

  title: string;

  description?: string;

  category:
    | MaintenanceCategory
    | string;

  status:
    | MaintenanceStatus
    | string;

  priority:
    | MaintenancePriority
    | string;

  /**
   * User who originally reported the issue, when exposed by the API.
   */
  reported_by?: ID;

  reporter?: MaintenanceUser;

  /**
   * Current maintenance assignee.
   */
  assigned_to?: ID;

  assignee?: MaintenanceUser;

  reported_at?:
    RFC3339Timestamp;

  scheduled_for?:
    RFC3339Timestamp;

  started_at?:
    RFC3339Timestamp;

  resolved_at?:
    RFC3339Timestamp;

  closed_at?:
    RFC3339Timestamp;

  /**
   * Resolution information should describe the operational resolution, not
   * contain secrets or unrestricted sensitive data.
   */
  resolution_notes?: string;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input used when reporting a maintenance issue.
 */
export interface CreateMaintenanceIssueInput {
  room_id?: ID;

  title: string;

  description?: string;

  category:
    | MaintenanceCategory
    | string;

  priority?:
    | MaintenancePriority
    | string;

  scheduled_for?:
    RFC3339Timestamp;
}

/**
 * Editable maintenance fields that are not themselves lifecycle transitions.
 */
export interface UpdateMaintenanceIssueInput {
  room_id?: ID;

  title?: string;

  description?: string;

  category?:
    | MaintenanceCategory
    | string;

  priority?:
    | MaintenancePriority
    | string;

  scheduled_for?:
    RFC3339Timestamp;
}

/**
 * Assignment action.
 */
export interface AssignMaintenanceIssueInput {
  user_id: ID;
}

/**
 * Resolution action.
 */
export interface ResolveMaintenanceIssueInput {
  resolved_at?:
    RFC3339Timestamp;

  resolution_notes?: string;
}

/**
 * Human-readable room/location label.
 */
export function maintenanceRoomName(
  issue:
    | MaintenanceIssue
    | null
    | undefined,
): string {
  if (!issue) {
    return "";
  }

  const room =
    issue.room;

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

  return issue.room_id
    ? "Room details unavailable"
    : "Property";
}

/**
 * Human-readable assignee.
 */
export function maintenanceAssigneeName(
  issue:
    | MaintenanceIssue
    | null
    | undefined,
): string {
  if (!issue) {
    return "";
  }

  const assignee =
    issue.assignee;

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

  return issue.assigned_to
    ? "Assigned staff member"
    : "Unassigned";
}

/**
 * Human-readable reporter.
 */
export function maintenanceReporterName(
  issue:
    | MaintenanceIssue
    | null
    | undefined,
): string {
  if (!issue) {
    return "";
  }

  const reporter =
    issue.reporter;

  if (reporter) {
    const name = [
      reporter.first_name,
      reporter.last_name,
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
      reporter.email?.trim()
    ) {
      return reporter.email.trim();
    }
  }

  return issue.reported_by
    ? "Staff member"
    : "Unknown";
}

export function normalizeMaintenanceStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function normalizeMaintenancePriority(
  priority:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    priority,
  );
}

export function normalizeMaintenanceCategory(
  category:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    category,
  );
}

/**
 * Returns true while the issue still represents unresolved operational work.
 */
export function isOpenMaintenanceIssue(
  issue:
    | MaintenanceIssue
    | null
    | undefined,
): boolean {
  const status =
    normalizeMaintenanceStatus(
      issue?.status,
    );

  return (
    status === "OPEN" ||
    status === "ASSIGNED" ||
    status === "IN_PROGRESS" ||
    status === "ON_HOLD"
  );
}

/**
 * Returns true when the issue has reached a resolved/closed state.
 */
export function isResolvedMaintenanceIssue(
  issue:
    | MaintenanceIssue
    | null
    | undefined,
): boolean {
  const status =
    normalizeMaintenanceStatus(
      issue?.status,
    );

  return (
    status === "RESOLVED" ||
    status === "CLOSED"
  );
}

export function normalizeCreateMaintenanceIssueInput(
  input:
    CreateMaintenanceIssueInput,
): CreateMaintenanceIssueInput {
  const result:
    CreateMaintenanceIssueInput = {
    title:
      requiredString(
        input.title,
        "Title",
      ),

    category:
      requiredEnum(
        input.category,
        "Category",
      ),
  };

  const roomId =
    optionalString(
      input.room_id,
    );

  if (roomId) {
    result.room_id =
      roomId;
  }

  const description =
    optionalString(
      input.description,
    );

  if (description) {
    result.description =
      description;
  }

  const priority =
    normalizeMaintenancePriority(
      input.priority,
    );

  if (priority) {
    result.priority =
      priority;
  }

  const scheduledFor =
    optionalString(
      input.scheduled_for,
    );

  if (scheduledFor) {
    result.scheduled_for =
      scheduledFor;
  }

  return result;
}

export function normalizeUpdateMaintenanceIssueInput(
  input:
    UpdateMaintenanceIssueInput,
): UpdateMaintenanceIssueInput {
  const result:
    UpdateMaintenanceIssueInput = {};

  if (
    input.room_id !== undefined
  ) {
    result.room_id =
      optionalString(
        input.room_id,
      );
  }

  if (
    input.title !== undefined
  ) {
    result.title =
      requiredString(
        input.title,
        "Title",
      );
  }

  if (
    input.description !==
    undefined
  ) {
    result.description =
      optionalString(
        input.description,
      );
  }

  if (
    input.category !==
    undefined
  ) {
    result.category =
      requiredEnum(
        input.category,
        "Category",
      );
  }

  if (
    input.priority !==
    undefined
  ) {
    result.priority =
      normalizeMaintenancePriority(
        input.priority,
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

  return result;
}

export function normalizeAssignMaintenanceIssueInput(
  input:
    AssignMaintenanceIssueInput,
): AssignMaintenanceIssueInput {
  return {
    user_id:
      requiredId(
        input.user_id,
        "User ID",
      ),
  };
}

export function normalizeResolveMaintenanceIssueInput(
  input:
    ResolveMaintenanceIssueInput,
): ResolveMaintenanceIssueInput {
  return {
    resolved_at:
      optionalString(
        input.resolved_at,
      ),

    resolution_notes:
      optionalString(
        input.resolution_notes,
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
