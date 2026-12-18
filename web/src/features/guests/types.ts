import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common guest lifecycle values understood by the frontend.
 *
 * The backend guests domain remains authoritative for the actual allowed
 * values and state transitions.
 */
export type GuestStatus =
  | "ACTIVE"
  | "INACTIVE"
  | "BLOCKED";

/**
 * Guest identity/document information.
 *
 * This data is sensitive and should not be copied into browser logs,
 * analytics events, or arbitrary application metadata.
 */
export interface GuestIdentityDocument {
  type?: string;

  number?: string;

  issuing_country?: string;

  expires_at?: RFC3339Timestamp;
}

/**
 * Guest postal/residential address.
 */
export interface GuestAddress {
  line1?: string;

  line2?: string;

  city?: string;

  region?: string;

  postal_code?: string;

  country?: string;
}

/**
 * Gold Crown International Hotel guest projection.
 */
export interface Guest {
  id: ID;

  property_id: ID;

  first_name: string;

  last_name: string;

  email?: string;

  phone?: string;

  date_of_birth?: string;

  nationality?: string;

  preferred_language?: string;

  status?: GuestStatus | string;

  address?: GuestAddress;

  identity_document?:
    GuestIdentityDocument;

  /**
   * Operational preferences that are safe for normal hotel workflows.
   *
   * Avoid using this as an unrestricted storage location for sensitive
   * personal information.
   */
  preferences?: GuestPreferences;

  notes?: string;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Explicit guest-preference fields.
 *
 * Keep preferences structured rather than placing arbitrary sensitive data
 * into generic metadata.
 */
export interface GuestPreferences {
  room_preference?: string;

  bed_preference?: string;

  accessibility_notes?: string;

  dietary_notes?: string;

  communication_channel?: string;
}

/**
 * Input used to create a guest.
 */
export interface CreateGuestInput {
  first_name: string;

  last_name: string;

  email?: string;

  phone?: string;

  date_of_birth?: string;

  nationality?: string;

  preferred_language?: string;

  address?: GuestAddress;

  identity_document?:
    GuestIdentityDocument;

  preferences?: GuestPreferences;

  notes?: string;
}

/**
 * Mutable guest fields.
 */
export interface UpdateGuestInput {
  first_name?: string;

  last_name?: string;

  email?: string;

  phone?: string;

  date_of_birth?: string;

  nationality?: string;

  preferred_language?: string;

  status?: GuestStatus | string;

  address?: GuestAddress;

  identity_document?:
    GuestIdentityDocument;

  preferences?: GuestPreferences;

  notes?: string;
}

/**
 * Lightweight guest representation for reservation selectors.
 */
export interface GuestOption {
  id: ID;

  first_name: string;

  last_name: string;

  email?: string;

  phone?: string;
}

/**
 * Staff-facing guest name.
 */
export function guestDisplayName(
  guest:
    | Guest
    | GuestOption
    | null
    | undefined,
): string {
  if (!guest) {
    return "";
  }

  const fullName = [
    guest.first_name,
    guest.last_name,
  ]
    .map(
      (value) =>
        value.trim(),
    )
    .filter(Boolean)
    .join(" ");

  if (fullName) {
    return fullName;
  }

  return (
    guest.email?.trim() ||
    guest.phone?.trim() ||
    guest.id
  );
}

/**
 * Secondary contact label suitable for normal directory UI.
 *
 * Do not use identity-document numbers as ordinary guest-directory labels.
 */
export function guestContactLabel(
  guest:
    | Guest
    | GuestOption
    | null
    | undefined,
): string {
  if (!guest) {
    return "";
  }

  return (
    guest.email?.trim() ||
    guest.phone?.trim() ||
    ""
  );
}

export function guestToOption(
  guest: Guest,
): GuestOption {
  return {
    id:
      guest.id,

    first_name:
      guest.first_name,

    last_name:
      guest.last_name,

    email:
      guest.email,

    phone:
      guest.phone,
  };
}

export function normalizeGuestStatus(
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

export function normalizeCreateGuestInput(
  input: CreateGuestInput,
): CreateGuestInput {
  const result:
    CreateGuestInput = {
    first_name:
      requiredString(
        input.first_name,
        "First name",
      ),

    last_name:
      requiredString(
        input.last_name,
        "Last name",
      ),
  };

  assignGuestFields(
    result,
    input,
  );

  return result;
}

export function normalizeUpdateGuestInput(
  input: UpdateGuestInput,
): UpdateGuestInput {
  const result:
    UpdateGuestInput = {};

  if (
    input.first_name !==
    undefined
  ) {
    result.first_name =
      requiredString(
        input.first_name,
        "First name",
      );
  }

  if (
    input.last_name !==
    undefined
  ) {
    result.last_name =
      requiredString(
        input.last_name,
        "Last name",
      );
  }

  if (
    input.status !== undefined
  ) {
    result.status =
      normalizeGuestStatus(
        input.status,
      );
  }

  assignGuestFields(
    result,
    input,
  );

  return result;
}

function assignGuestFields(
  target:
    | CreateGuestInput
    | UpdateGuestInput,
  source:
    | CreateGuestInput
    | UpdateGuestInput,
): void {
  if (
    source.email !== undefined
  ) {
    target.email =
      optionalString(
        source.email,
      )?.toLowerCase();
  }

  if (
    source.phone !== undefined
  ) {
    target.phone =
      optionalString(
        source.phone,
      );
  }

  if (
    source.date_of_birth !==
    undefined
  ) {
    target.date_of_birth =
      optionalString(
        source.date_of_birth,
      );
  }

  if (
    source.nationality !==
    undefined
  ) {
    target.nationality =
      optionalString(
        source.nationality,
      );
  }

  if (
    source.preferred_language !==
    undefined
  ) {
    target.preferred_language =
      optionalString(
        source.preferred_language,
      );
  }

  if (
    source.address !== undefined
  ) {
    target.address =
      normalizeAddress(
        source.address,
      );
  }

  if (
    source.identity_document !==
    undefined
  ) {
    target.identity_document =
      normalizeIdentityDocument(
        source.identity_document,
      );
  }

  if (
    source.preferences !==
    undefined
  ) {
    target.preferences =
      normalizePreferences(
        source.preferences,
      );
  }

  if (
    source.notes !== undefined
  ) {
    target.notes =
      optionalString(
        source.notes,
      );
  }
}

function normalizeAddress(
  address: GuestAddress,
): GuestAddress | undefined {
  const result:
    GuestAddress = {
    line1:
      optionalString(
        address.line1,
      ),

    line2:
      optionalString(
        address.line2,
      ),

    city:
      optionalString(
        address.city,
      ),

    region:
      optionalString(
        address.region,
      ),

    postal_code:
      optionalString(
        address.postal_code,
      ),

    country:
      optionalString(
        address.country,
      ),
  };

  return hasValues(result)
    ? result
    : undefined;
}

function normalizeIdentityDocument(
  document:
    GuestIdentityDocument,
):
  | GuestIdentityDocument
  | undefined {
  const result:
    GuestIdentityDocument = {
    type:
      optionalString(
        document.type,
      ),

    number:
      optionalString(
        document.number,
      ),

    issuing_country:
      optionalString(
        document.issuing_country,
      ),

    expires_at:
      optionalString(
        document.expires_at,
      ),
  };

  return hasValues(result)
    ? result
    : undefined;
}

function normalizePreferences(
  preferences:
    GuestPreferences,
): GuestPreferences | undefined {
  const result:
    GuestPreferences = {
    room_preference:
      optionalString(
        preferences.room_preference,
      ),

    bed_preference:
      optionalString(
        preferences.bed_preference,
      ),

    accessibility_notes:
      optionalString(
        preferences.accessibility_notes,
      ),

    dietary_notes:
      optionalString(
        preferences.dietary_notes,
      ),

    communication_channel:
      optionalString(
        preferences.communication_channel,
      ),
  };

  return hasValues(result)
    ? result
    : undefined;
}

function hasValues(
  value: object,
): boolean {
  return Object.values(
    value,
  ).some(
    (entry) =>
      entry !== undefined &&
      entry !== "",
  );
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
