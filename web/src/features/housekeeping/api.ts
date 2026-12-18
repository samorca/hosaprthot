import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeAssignHousekeepingTaskInput,
  normalizeCompleteHousekeepingTaskInput,
  normalizeCreateHousekeepingTaskInput,
  normalizeHousekeepingPriority,
  normalizeHousekeepingStatus,
  normalizeHousekeepingTaskType,
  normalizeInspectHousekeepingTaskInput,
  normalizeUpdateHousekeepingTaskInput,
  type AssignHousekeepingTaskInput,
  type CompleteHousekeepingTaskInput,
  type CreateHousekeepingTaskInput,
  type HousekeepingTask,
  type InspectHousekeepingTaskInput,
  type UpdateHousekeepingTaskInput,
} from "@/features/housekeeping/types";

export interface ListHousekeepingTasksQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  priority?: string;

  type?: string;

  roomId?: ID;

  stayId?: ID;

  assignedTo?: ID;

  scheduledFrom?: string;

  scheduledTo?: string;
}

export interface HousekeepingTaskListResult {
  tasks: HousekeepingTask[];

  meta: PageMeta;
}

/**
 * Lists housekeeping work for one property.
 */
export async function listHousekeepingTasks(
  propertyId: ID,
  query: ListHousekeepingTasksQuery = {},
  signal?: AbortSignal,
): Promise<HousekeepingTaskListResult> {
  const result =
    await apiClient.getWithMeta<
      HousekeepingTask[],
      PageMeta
    >(
      housekeepingPath(
        propertyId,
      ),
      {
        signal,

        query:
          housekeepingListQuery(
            query,
          ),
      },
    );

  return {
    tasks:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Lists only housekeeping work assigned to the authenticated user.
 */
export async function listMyHousekeepingTasks(
  propertyId: ID,
  query: ListHousekeepingTasksQuery = {},
  signal?: AbortSignal,
): Promise<HousekeepingTaskListResult> {
  const result = await apiClient.getWithMeta<
    HousekeepingTask[],
    PageMeta
  >(`${housekeepingPath(propertyId)}/mine`, {
    signal,
    query: housekeepingListQuery(query),
  });

  return {
    tasks: result.data,
    meta: result.meta,
  };
}

/**
 * Retrieves one housekeeping task.
 */
export async function getHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.get<
    HousekeepingTask
  >(
    housekeepingTaskPath(
      propertyId,
      taskId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates housekeeping work manually.
 *
 * Other backend workflows may also create housekeeping tasks automatically,
 * for example after checkout.
 */
export async function createHousekeepingTask(
  propertyId: ID,
  input: CreateHousekeepingTaskInput,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    CreateHousekeepingTaskInput
  >(
    housekeepingPath(
      propertyId,
    ),
    normalizeCreateHousekeepingTaskInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates ordinary housekeeping fields such as priority, schedule, notes, or
 * current assignment metadata.
 *
 * Lifecycle operations remain explicit below.
 */
export async function updateHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  input: UpdateHousekeepingTaskInput,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.put<
    HousekeepingTask,
    UpdateHousekeepingTaskInput
  >(
    housekeepingTaskPath(
      propertyId,
      taskId,
    ),
    normalizeUpdateHousekeepingTaskInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Assigns housekeeping work to a user.
 */
export async function assignHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  input: AssignHousekeepingTaskInput,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    AssignHousekeepingTaskInput
  >(
    housekeepingActionPath(
      propertyId,
      taskId,
      "assign",
    ),
    normalizeAssignHousekeepingTaskInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Starts housekeeping work.
 */
export async function startHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    Record<string, never>
  >(
    housekeepingActionPath(
      propertyId,
      taskId,
      "start",
    ),
    {},
    {
      signal,
    },
  );
}

/**
 * Marks housekeeping work completed.
 *
 * The backend remains responsible for determining whether completion should
 * change room operational state or require inspection.
 */
export async function completeHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  input: CompleteHousekeepingTaskInput = {},
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    CompleteHousekeepingTaskInput
  >(
    housekeepingActionPath(
      propertyId,
      taskId,
      "complete",
    ),
    normalizeCompleteHousekeepingTaskInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Records inspection of housekeeping work.
 */
export async function inspectHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  input: InspectHousekeepingTaskInput = {},
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    InspectHousekeepingTaskInput
  >(
    housekeepingActionPath(
      propertyId,
      taskId,
      "inspect",
    ),
    normalizeInspectHousekeepingTaskInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Cancels housekeeping work if permitted by the backend lifecycle.
 */
export async function cancelHousekeepingTask(
  propertyId: ID,
  taskId: ID,
  signal?: AbortSignal,
): Promise<HousekeepingTask> {
  return apiClient.post<
    HousekeepingTask,
    Record<string, never>
  >(
    housekeepingActionPath(
      propertyId,
      taskId,
      "cancel",
    ),
    {},
    {
      signal,
    },
  );
}

export const housekeepingApi = {
  list:
    listHousekeepingTasks,
  listMine:
    listMyHousekeepingTasks,

  get:
    getHousekeepingTask,

  create:
    createHousekeepingTask,

  update:
    updateHousekeepingTask,

  assign:
    assignHousekeepingTask,

  start:
    startHousekeepingTask,

  complete:
    completeHousekeepingTask,

  inspect:
    inspectHousekeepingTask,

  cancel:
    cancelHousekeepingTask,
} as const;

function housekeepingPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/housekeeping/tasks`;
}

function housekeepingTaskPath(
  propertyId: ID,
  taskId: ID,
): string {
  const normalizedTaskId =
    requiredId(
      taskId,
      "Housekeeping task ID",
    );

  return `${housekeepingPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedTaskId,
  )}`;
}

function housekeepingActionPath(
  propertyId: ID,
  taskId: ID,
  action:
    | "assign"
    | "start"
    | "complete"
    | "inspect"
    | "cancel",
): string {
  return `${housekeepingTaskPath(
    propertyId,
    taskId,
  )}/${action}`;
}

function housekeepingListQuery(
  query: ListHousekeepingTasksQuery,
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
    normalizeHousekeepingStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const priority =
    normalizeHousekeepingPriority(
      query.priority,
    );

  if (priority) {
    result.priority =
      priority;
  }

  const type =
    normalizeHousekeepingTaskType(
      query.type,
    );

  if (type) {
    result.type =
      type;
  }

  const roomId =
    query.roomId?.trim();

  if (roomId) {
    result.room_id =
      roomId;
  }

  const stayId =
    query.stayId?.trim();

  if (stayId) {
    result.stay_id =
      stayId;
  }

  const assignedTo =
    query.assignedTo
      ?.trim();

  if (assignedTo) {
    result.assigned_to =
      assignedTo;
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
