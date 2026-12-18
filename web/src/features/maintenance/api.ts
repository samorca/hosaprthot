import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeAssignMaintenanceIssueInput,
  normalizeCreateMaintenanceIssueInput,
  normalizeMaintenanceCategory,
  normalizeMaintenancePriority,
  normalizeMaintenanceStatus,
  normalizeResolveMaintenanceIssueInput,
  normalizeUpdateMaintenanceIssueInput,
  type AssignMaintenanceIssueInput,
  type CreateMaintenanceIssueInput,
  type MaintenanceIssue,
  type ResolveMaintenanceIssueInput,
  type UpdateMaintenanceIssueInput,
} from "@/features/maintenance/types";

export interface ListMaintenanceIssuesQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  priority?: string;

  category?: string;

  roomId?: ID;

  assignedTo?: ID;

  reportedBy?: ID;

  scheduledFrom?: string;

  scheduledTo?: string;
}

export interface MaintenanceIssueListResult {
  issues: MaintenanceIssue[];

  meta: PageMeta;
}

/**
 * Lists maintenance issues for one property.
 */
export async function listMaintenanceIssues(
  propertyId: ID,
  query: ListMaintenanceIssuesQuery = {},
  signal?: AbortSignal,
): Promise<MaintenanceIssueListResult> {
  const result =
    await apiClient.getWithMeta<
      MaintenanceIssue[],
      PageMeta
    >(
      maintenancePath(
        propertyId,
      ),
      {
        signal,

        query:
          maintenanceListQuery(
            query,
          ),
      },
    );

  return {
    issues:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one maintenance issue while preserving the property boundary.
 */
export async function getMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.get<
    MaintenanceIssue
  >(
    maintenanceIssuePath(
      propertyId,
      issueId,
    ),
    {
      signal,
    },
  );
}

/**
 * Reports a maintenance issue.
 *
 * room_id is optional because some faults belong to shared property
 * infrastructure rather than to one hotel room.
 */
export async function createMaintenanceIssue(
  propertyId: ID,
  input: CreateMaintenanceIssueInput,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.post<
    MaintenanceIssue,
    CreateMaintenanceIssueInput
  >(
    maintenancePath(
      propertyId,
    ),
    normalizeCreateMaintenanceIssueInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates editable maintenance information.
 *
 * Lifecycle transitions are represented by explicit operations below.
 */
export async function updateMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  input: UpdateMaintenanceIssueInput,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.put<
    MaintenanceIssue,
    UpdateMaintenanceIssueInput
  >(
    maintenanceIssuePath(
      propertyId,
      issueId,
    ),
    normalizeUpdateMaintenanceIssueInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Assigns an issue to a maintenance user.
 */
export async function assignMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  input: AssignMaintenanceIssueInput,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.post<
    MaintenanceIssue,
    AssignMaintenanceIssueInput
  >(
    maintenanceActionPath(
      propertyId,
      issueId,
      "assign",
    ),
    normalizeAssignMaintenanceIssueInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Starts active maintenance work.
 */
export async function startMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return emptyMaintenanceAction(
    propertyId,
    issueId,
    "start",
    signal,
  );
}

/**
 * Places maintenance work on hold.
 *
 * The backend decides whether the current lifecycle permits this transition.
 */
export async function holdMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return emptyMaintenanceAction(
    propertyId,
    issueId,
    "hold",
    signal,
  );
}

/**
 * Resumes maintenance work from an allowed hold state.
 */
export async function resumeMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return emptyMaintenanceAction(
    propertyId,
    issueId,
    "resume",
    signal,
  );
}

/**
 * Resolves the reported issue.
 *
 * Resolution and final closure remain separate because some operational
 * processes may require verification before closure.
 */
export async function resolveMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  input: ResolveMaintenanceIssueInput = {},
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.post<
    MaintenanceIssue,
    ResolveMaintenanceIssueInput
  >(
    maintenanceActionPath(
      propertyId,
      issueId,
      "resolve",
    ),
    normalizeResolveMaintenanceIssueInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Closes a resolved issue.
 */
export async function closeMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return emptyMaintenanceAction(
    propertyId,
    issueId,
    "close",
    signal,
  );
}

/**
 * Cancels a maintenance issue when permitted.
 */
export async function cancelMaintenanceIssue(
  propertyId: ID,
  issueId: ID,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return emptyMaintenanceAction(
    propertyId,
    issueId,
    "cancel",
    signal,
  );
}

export const maintenanceApi = {
  list:
    listMaintenanceIssues,

  get:
    getMaintenanceIssue,

  create:
    createMaintenanceIssue,

  update:
    updateMaintenanceIssue,

  assign:
    assignMaintenanceIssue,

  start:
    startMaintenanceIssue,

  hold:
    holdMaintenanceIssue,

  resume:
    resumeMaintenanceIssue,

  resolve:
    resolveMaintenanceIssue,

  close:
    closeMaintenanceIssue,

  cancel:
    cancelMaintenanceIssue,
} as const;

type MaintenanceAction =
  | "assign"
  | "start"
  | "hold"
  | "resume"
  | "resolve"
  | "close"
  | "cancel";

function maintenancePath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/maintenance/work-orders`;
}

function maintenanceIssuePath(
  propertyId: ID,
  issueId: ID,
): string {
  const normalizedIssueId =
    requiredId(
      issueId,
      "Maintenance issue ID",
    );

  return `${maintenancePath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedIssueId,
  )}`;
}

function maintenanceActionPath(
  propertyId: ID,
  issueId: ID,
  action: MaintenanceAction,
): string {
  return `${maintenanceIssuePath(
    propertyId,
    issueId,
  )}/${action}`;
}

async function emptyMaintenanceAction(
  propertyId: ID,
  issueId: ID,
  action: Exclude<
    MaintenanceAction,
    "assign" | "resolve"
  >,
  signal?: AbortSignal,
): Promise<MaintenanceIssue> {
  return apiClient.post<
    MaintenanceIssue,
    Record<string, never>
  >(
    maintenanceActionPath(
      propertyId,
      issueId,
      action,
    ),
    {},
    {
      signal,
    },
  );
}

function maintenanceListQuery(
  query: ListMaintenanceIssuesQuery,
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
    normalizeMaintenanceStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const priority =
    normalizeMaintenancePriority(
      query.priority,
    );

  if (priority) {
    result.priority =
      priority;
  }

  const category =
    normalizeMaintenanceCategory(
      query.category,
    );

  if (category) {
    result.category =
      category;
  }

  const roomId =
    query.roomId?.trim();

  if (roomId) {
    result.room_id =
      roomId;
  }

  const assignedTo =
    query.assignedTo
      ?.trim();

  if (assignedTo) {
    result.assigned_to =
      assignedTo;
  }

  const reportedBy =
    query.reportedBy
      ?.trim();

  if (reportedBy) {
    result.reported_by =
      reportedBy;
  }

  const scheduledFrom =
    query.scheduledFrom
      ?.trim();

  if (scheduledFrom) {
    result.scheduled_from =
      scheduledFrom;
  }

  const scheduledTo =
    query.scheduledTo
      ?.trim();

  if (scheduledTo) {
    result.scheduled_to =
      scheduledTo;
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
