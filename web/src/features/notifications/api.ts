import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreateNotificationFromTemplateInput,
  normalizeCreateNotificationInput,
  normalizeCreateNotificationTemplateInput,
  normalizeNotificationChannel,
  normalizeNotificationStatus,
  normalizeTemplateScope,
  normalizeUpdateNotificationTemplateInput,
  type CreateNotificationFromTemplateInput,
  type CreateNotificationInput,
  type CreateNotificationTemplateInput,
  type Notification,
  type NotificationTemplate,
  type UpdateNotificationTemplateInput,
} from "@/features/notifications/types";

export interface ListNotificationsQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  channel?: string;

  templateId?: ID;

  createdFrom?: string;

  createdTo?: string;
}

export interface NotificationListResult {
  notifications: Notification[];

  meta: PageMeta;
}

export interface ListNotificationTemplatesQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  channel?: string;

  scope?: string;

  active?: boolean;
}

export interface NotificationTemplateListResult {
  templates: NotificationTemplate[];

  meta: PageMeta;
}

/**
 * Lists durable notifications for one property.
 */
export async function listNotifications(
  propertyId: ID,
  query: ListNotificationsQuery = {},
  signal?: AbortSignal,
): Promise<NotificationListResult> {
  const result =
    await apiClient.getWithMeta<
      Notification[],
      PageMeta
    >(
      notificationsPath(
        propertyId,
      ),
      {
        signal,

        query:
          notificationListQuery(
            query,
          ),
      },
    );

  return {
    notifications:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one property notification.
 */
export async function getNotification(
  propertyId: ID,
  notificationId: ID,
  signal?: AbortSignal,
): Promise<Notification> {
  return apiClient.get<
    Notification
  >(
    notificationPath(
      propertyId,
      notificationId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a durable notification from already-rendered content.
 *
 * The backend stores the rendered content so delivery retries do not change if
 * a template is edited after notification creation.
 */
export async function createNotification(
  propertyId: ID,
  input: CreateNotificationInput,
  signal?: AbortSignal,
): Promise<Notification> {
  return apiClient.post<
    Notification,
    CreateNotificationInput
  >(
    notificationsPath(
      propertyId,
    ),
    normalizeCreateNotificationInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Renders a reusable template and creates a durable notification.
 */
export async function createNotificationFromTemplate(
  propertyId: ID,
  input: CreateNotificationFromTemplateInput,
  signal?: AbortSignal,
): Promise<Notification> {
  return apiClient.post<
    Notification,
    CreateNotificationFromTemplateInput
  >(
    `${notificationsPath(
      propertyId,
    )}/from-template`,
    normalizeCreateNotificationFromTemplateInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Cancels a notification through its lifecycle operation.
 */
export async function cancelNotification(
  propertyId: ID,
  notificationId: ID,
  signal?: AbortSignal,
): Promise<Notification> {
  return apiClient.post<
    Notification,
    Record<string, never>
  >(
    `${notificationPath(
      propertyId,
      notificationId,
    )}/cancel`,
    {},
    {
      signal,
    },
  );
}

/**
 * Deletes a notification only when the backend lifecycle permits deletion.
 */
export async function deleteNotification(
  propertyId: ID,
  notificationId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    notificationPath(
      propertyId,
      notificationId,
    ),
    {
      signal,
    },
  );
}

/* ==========================================================================
   Property notification templates
   ========================================================================== */

/**
 * Lists templates available through the property template collection.
 *
 * The backend may include property-owned templates and readable global
 * fallback templates according to its contract.
 */
export async function listPropertyTemplates(
  propertyId: ID,
  query: ListNotificationTemplatesQuery = {},
  signal?: AbortSignal,
): Promise<NotificationTemplateListResult> {
  const result =
    await apiClient.getWithMeta<
      NotificationTemplate[],
      PageMeta
    >(
      propertyTemplatesPath(
        propertyId,
      ),
      {
        signal,

        query:
          templateListQuery(
            query,
          ),
      },
    );

  return {
    templates:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one property-visible template.
 */
export async function getPropertyTemplate(
  propertyId: ID,
  templateId: ID,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.get<
    NotificationTemplate
  >(
    propertyTemplatePath(
      propertyId,
      templateId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a property-owned notification template.
 */
export async function createPropertyTemplate(
  propertyId: ID,
  input: CreateNotificationTemplateInput,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.post<
    NotificationTemplate,
    CreateNotificationTemplateInput
  >(
    propertyTemplatesPath(
      propertyId,
    ),
    normalizeCreateNotificationTemplateInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates a property-owned template.
 *
 * The backend authorization boundary must prevent property administrators from
 * mutating global/system templates through this route.
 */
export async function updatePropertyTemplate(
  propertyId: ID,
  templateId: ID,
  input: UpdateNotificationTemplateInput,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.put<
    NotificationTemplate,
    UpdateNotificationTemplateInput
  >(
    propertyTemplatePath(
      propertyId,
      templateId,
    ),
    normalizeUpdateNotificationTemplateInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Deletes a property-owned template according to backend policy.
 */
export async function deletePropertyTemplate(
  propertyId: ID,
  templateId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    propertyTemplatePath(
      propertyId,
      templateId,
    ),
    {
      signal,
    },
  );
}

/* ==========================================================================
   System/global notification templates
   ========================================================================== */

/**
 * Lists global/system templates.
 *
 * These routes require a stronger authorization boundary than ordinary
 * property template management.
 */
export async function listGlobalTemplates(
  query: ListNotificationTemplatesQuery = {},
  signal?: AbortSignal,
): Promise<NotificationTemplateListResult> {
  const result =
    await apiClient.getWithMeta<
      NotificationTemplate[],
      PageMeta
    >(
      globalTemplatesPath(),
      {
        signal,

        query:
          templateListQuery(
            query,
          ),
      },
    );

  return {
    templates:
      result.data,

    meta:
      result.meta,
  };
}

export async function getGlobalTemplate(
  templateId: ID,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.get<
    NotificationTemplate
  >(
    globalTemplatePath(
      templateId,
    ),
    {
      signal,
    },
  );
}

export async function createGlobalTemplate(
  input: CreateNotificationTemplateInput,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.post<
    NotificationTemplate,
    CreateNotificationTemplateInput
  >(
    globalTemplatesPath(),
    normalizeCreateNotificationTemplateInput(
      input,
    ),
    {
      signal,
    },
  );
}

export async function updateGlobalTemplate(
  templateId: ID,
  input: UpdateNotificationTemplateInput,
  signal?: AbortSignal,
): Promise<NotificationTemplate> {
  return apiClient.put<
    NotificationTemplate,
    UpdateNotificationTemplateInput
  >(
    globalTemplatePath(
      templateId,
    ),
    normalizeUpdateNotificationTemplateInput(
      input,
    ),
    {
      signal,
    },
  );
}

export async function deleteGlobalTemplate(
  templateId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    globalTemplatePath(
      templateId,
    ),
    {
      signal,
    },
  );
}

export const notificationsApi = {
  list:
    listNotifications,

  get:
    getNotification,

  create:
    createNotification,

  createFromTemplate:
    createNotificationFromTemplate,

  cancel:
    cancelNotification,

  delete:
    deleteNotification,

  templates: {
    property: {
      list:
        listPropertyTemplates,

      get:
        getPropertyTemplate,

      create:
        createPropertyTemplate,

      update:
        updatePropertyTemplate,

      delete:
        deletePropertyTemplate,
    },

    global: {
      list:
        listGlobalTemplates,

      get:
        getGlobalTemplate,

      create:
        createGlobalTemplate,

      update:
        updateGlobalTemplate,

      delete:
        deleteGlobalTemplate,
    },
  },
} as const;

function notificationsPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/notifications`;
}

function notificationPath(
  propertyId: ID,
  notificationId: ID,
): string {
  const normalizedNotificationId =
    requiredId(
      notificationId,
      "Notification ID",
    );

  return `${notificationsPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedNotificationId,
  )}`;
}

function propertyTemplatesPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/notification-templates`;
}

function propertyTemplatePath(
  propertyId: ID,
  templateId: ID,
): string {
  const normalizedTemplateId =
    requiredId(
      templateId,
      "Template ID",
    );

  return `${propertyTemplatesPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedTemplateId,
  )}`;
}

function globalTemplatesPath(): string {
  return "/api/v1/notifications/templates";
}

function globalTemplatePath(
  templateId: ID,
): string {
  const normalizedTemplateId =
    requiredId(
      templateId,
      "Template ID",
    );

  return `${globalTemplatesPath()}/${encodeURIComponent(
    normalizedTemplateId,
  )}`;
}

function notificationListQuery(
  query: ListNotificationsQuery,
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
    normalizeNotificationStatus(
      query.status,
    );

  if (status) {
    result.status =
      status;
  }

  const channel =
    normalizeNotificationChannel(
      query.channel,
    );

  if (channel) {
    result.channel =
      channel;
  }

  const templateId =
    query.templateId
      ?.trim();

  if (templateId) {
    result.template_id =
      templateId;
  }

  const createdFrom =
    query.createdFrom
      ?.trim();

  if (createdFrom) {
    result.created_from =
      createdFrom;
  }

  const createdTo =
    query.createdTo
      ?.trim();

  if (createdTo) {
    result.created_to =
      createdTo;
  }

  return result;
}

function templateListQuery(
  query: ListNotificationTemplatesQuery,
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

  const channel =
    normalizeNotificationChannel(
      query.channel,
    );

  if (channel) {
    result.channel =
      channel;
  }

  const scope =
    normalizeTemplateScope(
      query.scope,
    );

  if (scope) {
    result.scope =
      scope;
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
