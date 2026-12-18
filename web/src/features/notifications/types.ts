import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Delivery channels understood by the frontend.
 *
 * Email is the currently established delivery workflow, while the string
 * fallback allows the backend to add channels later.
 */
export type NotificationChannel =
  | "EMAIL"
  | "SMS"
  | "PUSH"
  | "IN_APP";

/**
 * Durable notification lifecycle.
 */
export type NotificationStatus =
  | "PENDING"
  | "PROCESSING"
  | "SENT"
  | "FAILED"
  | "CANCELLED";

/**
 * Template ownership boundary.
 *
 * PROPERTY templates belong to a property.
 * GLOBAL templates belong to the system.
 */
export type NotificationTemplateScope =
  | "PROPERTY"
  | "GLOBAL";

/**
 * Persisted rendered notification.
 *
 * Rendered content is stored so retries do not unexpectedly change when a
 * template is edited after notification creation.
 */
export interface Notification {
  id: ID;

  property_id?: ID;

  template_id?: ID;

  channel:
    | NotificationChannel
    | string;

  status:
    | NotificationStatus
    | string;

  /**
   * Destination address/identifier.
   *
   * Example for email:
   *
   *   guest@example.com
   */
  recipient: string;

  subject?: string;

  text_body?: string;

  html_body?: string;

  /**
   * Durable idempotency key when exposed by the backend.
   */
  idempotency_key?: string;

  attempt_count: number;

  max_attempts?: number;

  next_attempt_at?:
    RFC3339Timestamp;

  processing_started_at?:
    RFC3339Timestamp;

  sent_at?:
    RFC3339Timestamp;

  failed_at?:
    RFC3339Timestamp;

  cancelled_at?:
    RFC3339Timestamp;

  /**
   * Safe operational failure information.
   *
   * This must never contain provider credentials, authorization headers, or
   * unrestricted provider response bodies.
   */
  failure_code?: string;

  failure_message?: string;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Reusable notification template.
 */
export interface NotificationTemplate {
  id: ID;

  /**
   * Property is omitted for global/system templates.
   */
  property_id?: ID;

  scope:
    | NotificationTemplateScope
    | string;

  name: string;

  code?: string;

  channel:
    | NotificationChannel
    | string;

  subject_template?: string;

  text_template?: string;

  html_template?: string;

  active?: boolean;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Creates a notification from already-rendered content.
 */
export interface CreateNotificationInput {
  channel:
    | NotificationChannel
    | string;

  recipient: string;

  subject?: string;

  text_body?: string;

  html_body?: string;

  idempotency_key?: string;
}

/**
 * Creates a notification using a reusable template.
 *
 * Template variables remain structured data. Do not put provider secrets or
 * authorization credentials inside template variables.
 */
export interface CreateNotificationFromTemplateInput {
  template_id: ID;

  recipient: string;

  variables?: Record<
    string,
    string | number | boolean | null
  >;

  idempotency_key?: string;
}

/**
 * Property-template creation input.
 */
export interface CreateNotificationTemplateInput {
  name: string;

  code?: string;

  channel:
    | NotificationChannel
    | string;

  subject_template?: string;

  text_template?: string;

  html_template?: string;

  active?: boolean;
}

/**
 * Mutable template fields.
 */
export interface UpdateNotificationTemplateInput {
  name?: string;

  code?: string;

  channel?:
    | NotificationChannel
    | string;

  subject_template?: string;

  text_template?: string;

  html_template?: string;

  active?: boolean;
}

/**
 * General notification list filtering.
 */
export interface NotificationFilters {
  search?: string;

  status?: string;

  channel?: string;

  template_id?: ID;

  created_from?: RFC3339Timestamp;

  created_to?: RFC3339Timestamp;
}

export function normalizeNotificationStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    status,
  );
}

export function normalizeNotificationChannel(
  channel:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    channel,
  );
}

export function normalizeTemplateScope(
  scope:
    | string
    | null
    | undefined,
): string {
  return normalizeEnum(
    scope,
  );
}

/**
 * Returns true while a notification may still require worker attention.
 */
export function isPendingNotification(
  notification:
    | Notification
    | null
    | undefined,
): boolean {
  const status =
    normalizeNotificationStatus(
      notification?.status,
    );

  return (
    status === "PENDING" ||
    status === "PROCESSING"
  );
}

export function isFailedNotification(
  notification:
    | Notification
    | null
    | undefined,
): boolean {
  return (
    normalizeNotificationStatus(
      notification?.status,
    ) === "FAILED"
  );
}

export function isSentNotification(
  notification:
    | Notification
    | null
    | undefined,
): boolean {
  return (
    normalizeNotificationStatus(
      notification?.status,
    ) === "SENT"
  );
}

/**
 * Staff-facing notification recipient.
 */
export function notificationRecipient(
  notification:
    | Notification
    | null
    | undefined,
): string {
  if (!notification) {
    return "";
  }

  return (
    notification.recipient
      .trim() ||
    "Unknown recipient"
  );
}

export function templateDisplayName(
  template:
    | NotificationTemplate
    | null
    | undefined,
): string {
  if (!template) {
    return "";
  }

  const name =
    template.name.trim();

  const code =
    template.code?.trim();

  if (
    name &&
    code
  ) {
    return `${name} · ${code}`;
  }

  return (
    name ||
    code ||
    template.id
  );
}

export function normalizeCreateNotificationInput(
  input:
    CreateNotificationInput,
): CreateNotificationInput {
  const channel =
    requiredEnum(
      input.channel,
      "Notification channel",
    );

  const recipient =
    requiredString(
      input.recipient,
      "Recipient",
    );

  const result:
    CreateNotificationInput = {
    channel,
    recipient,
  };

  const subject =
    optionalString(
      input.subject,
    );

  if (subject) {
    result.subject =
      subject;
  }

  const textBody =
    optionalString(
      input.text_body,
    );

  if (textBody) {
    result.text_body =
      textBody;
  }

  const htmlBody =
    optionalString(
      input.html_body,
    );

  if (htmlBody) {
    result.html_body =
      htmlBody;
  }

  const idempotencyKey =
    optionalString(
      input.idempotency_key,
    );

  if (idempotencyKey) {
    result.idempotency_key =
      idempotencyKey;
  }

  if (
    !result.text_body &&
    !result.html_body
  ) {
    throw new Error(
      "Notification requires text or HTML content.",
    );
  }

  return result;
}

export function normalizeCreateNotificationFromTemplateInput(
  input:
    CreateNotificationFromTemplateInput,
): CreateNotificationFromTemplateInput {
  const result:
    CreateNotificationFromTemplateInput = {
    template_id:
      requiredId(
        input.template_id,
        "Template ID",
      ),

    recipient:
      requiredString(
        input.recipient,
        "Recipient",
      ),
  };

  if (input.variables) {
    result.variables =
      input.variables;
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

export function normalizeCreateNotificationTemplateInput(
  input:
    CreateNotificationTemplateInput,
): CreateNotificationTemplateInput {
  const result:
    CreateNotificationTemplateInput = {
    name:
      requiredString(
        input.name,
        "Template name",
      ),

    channel:
      requiredEnum(
        input.channel,
        "Notification channel",
      ),
  };

  assignTemplateFields(
    result,
    input,
  );

  return result;
}

export function normalizeUpdateNotificationTemplateInput(
  input:
    UpdateNotificationTemplateInput,
): UpdateNotificationTemplateInput {
  const result:
    UpdateNotificationTemplateInput = {};

  if (
    input.name !== undefined
  ) {
    result.name =
      requiredString(
        input.name,
        "Template name",
      );
  }

  if (
    input.channel !== undefined
  ) {
    result.channel =
      requiredEnum(
        input.channel,
        "Notification channel",
      );
  }

  assignTemplateFields(
    result,
    input,
  );

  return result;
}

function assignTemplateFields(
  target:
    | CreateNotificationTemplateInput
    | UpdateNotificationTemplateInput,
  source:
    | CreateNotificationTemplateInput
    | UpdateNotificationTemplateInput,
): void {
  if (
    source.code !== undefined
  ) {
    target.code =
      optionalString(
        source.code,
      );
  }

  if (
    source.subject_template !==
    undefined
  ) {
    target.subject_template =
      optionalString(
        source.subject_template,
      );
  }

  if (
    source.text_template !==
    undefined
  ) {
    target.text_template =
      optionalString(
        source.text_template,
      );
  }

  if (
    source.html_template !==
    undefined
  ) {
    target.html_template =
      optionalString(
        source.html_template,
      );
  }

  if (
    source.active !== undefined
  ) {
    target.active =
      source.active;
  }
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
