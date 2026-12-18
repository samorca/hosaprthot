import type {
  ID,
  RFC3339Timestamp,
} from "@/types/api";
import type {
  PropertyConfiguration,
} from "@/types/hotel-configuration";

export type {
  PropertyConfiguration,
} from "@/types/hotel-configuration";

/**
 * Property lifecycle state exposed to the frontend.
 *
 * The backend remains authoritative for the complete allowed state set and
 * transition rules.
 */
export type PropertyStatus =
  | "ACTIVE"
  | "INACTIVE"
  | "SUSPENDED";

/**
 * Gold Crown International Hotel property projection used by the web application.
 *
 * A property represents a hotel/property management boundary. Property IDs
 * are also used throughout property-scoped APIs for rooms, reservations,
 * guests, stays, reports, and operational workflows.
 */
export interface Property {
  id: ID;

  name: string;

  slug: string;

  code?: string;

  status: PropertyStatus | string;

  timezone: string;

  currency: string;

  phone?: string;

  email?: string;

  contact?: PropertyContact;

  address?: PropertyAddress;

  check_in_time?: string;

  check_out_time?: string;

  public_visible?: boolean;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Structured property address.
 *
 * Optional fields allow the frontend to tolerate partially configured
 * properties while the backend remains authoritative for required values.
 */
export interface PropertyAddress {
  line1?: string;

  line2?: string;

  city?: string;

  region?: string;

  postal_code?: string;

  country_code?: string;
}

export interface PropertyContact {
  email?: string;

  phone?: string;

  website_url?: string;
}

/**
 * Input used when creating a property.
 */
export interface CreatePropertyInput {
  name: string;

  slug: string;

  status?: PropertyStatus;

  timezone: string;

  currency: string;

  check_in_time: string;

  check_out_time: string;

  contact?: PropertyContact;

  address?: PropertyAddress;
}

/**
 * Mutable property fields.
 *
 * Property IDs are never part of the update payload.
 */
export interface UpdatePropertyInput {
  name?: string;

  code?: string;

  status?: PropertyStatus | string;

  timezone?: string;

  currency?: string;

  phone?: string;

  email?: string;

  address?: PropertyAddress;
}

/**
 * Lightweight property option used by selectors.
 */
export interface PropertyOption {
  id: ID;

  name: string;

  status?: PropertyStatus | string;
}

/**
 * Converts a full property projection into a selector-friendly form.
 */
export function propertyToOption(
  property: Property,
): PropertyOption {
  return {
    id: property.id,

    name: property.name,

    status: property.status,
  };
}

/**
 * Human-readable property identity.
 */
export function propertyDisplayName(
  property:
    | Property
    | PropertyOption
    | null
    | undefined,
): string {
  if (!property) {
    return "";
  }

  const name =
    property.name.trim();

  return name || property.id;
}

/**
 * Returns true when the property appears operationally active according to
 * the frontend projection.
 *
 * This is a presentation helper only. The backend owns the authoritative
 * state machine.
 */
export function isActiveProperty(
  property:
    | Property
    | PropertyOption
    | null
    | undefined,
): boolean {
  return (
    property?.status
      ?.trim()
      .toUpperCase() ===
    "ACTIVE"
  );
}

/**
 * Normalizes user-entered create data before it is sent to the API.
 */
export function normalizeCreatePropertyInput(
  input: CreatePropertyInput,
): CreatePropertyInput {
  return {
    name:
      input.name.trim(),

    slug:
      input.slug.trim().toLowerCase(),

    status:
      input.status ?? "INACTIVE",

    timezone:
      input.timezone.trim(),

    currency:
      input.currency
        .trim()
        .toUpperCase(),

    check_in_time:
      input.check_in_time.trim(),

    check_out_time:
      input.check_out_time.trim(),

    contact:
      normalizeContact(
        input.contact,
      ),

    address:
      normalizeAddress(
        input.address,
      ),
  };
}

/**
 * Normalizes partial update data while preserving omitted fields.
 */
export function normalizeUpdatePropertyInput(
  input: UpdatePropertyInput,
): UpdatePropertyInput {
  const result:
    UpdatePropertyInput = {};

  if (
    input.name !== undefined
  ) {
    result.name =
      input.name.trim();
  }

  if (
    input.code !== undefined
  ) {
    result.code =
      optionalString(
        input.code,
      );
  }

  if (
    input.status !== undefined
  ) {
    result.status =
      input.status
        .trim()
        .toUpperCase();
  }

  if (
    input.timezone !== undefined
  ) {
    result.timezone =
      input.timezone.trim();
  }

  if (
    input.currency !== undefined
  ) {
    result.currency =
      input.currency
        .trim()
        .toUpperCase();
  }

  if (
    input.phone !== undefined
  ) {
    result.phone =
      optionalString(
        input.phone,
      );
  }

  if (
    input.email !== undefined
  ) {
    result.email =
      optionalString(
        input.email,
      )?.toLowerCase();
  }

  if (
    input.address !== undefined
  ) {
    result.address =
      normalizeAddress(
        input.address,
      );
  }

  return result;
}

function normalizeAddress(
  address:
    | PropertyAddress
    | undefined,
):
  | PropertyAddress
  | undefined {
  if (!address) {
    return undefined;
  }

  const normalized:
    PropertyAddress = {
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

    country_code:
      optionalString(
        address.country_code,
      ),
  };

  const hasValue =
    Object.values(
      normalized,
    ).some(
      (value) =>
        value !== undefined,
    );

  return hasValue
    ? normalized
    : undefined;
}

function normalizeContact(
  contact: PropertyContact | undefined,
): PropertyContact | undefined {
  if (!contact) {
    return undefined;
  }
  const normalized: PropertyContact = {
    email: optionalString(contact.email)?.toLowerCase(),
    phone: optionalString(contact.phone),
    website_url: optionalString(contact.website_url),
  };
  return Object.values(normalized).some((value) => value !== undefined)
    ? normalized
    : undefined;
}

function optionalString(
  value:
    | string
    | undefined,
): string | undefined {
  if (value === undefined) {
    return undefined;
  }

  const normalized =
    value.trim();

  return normalized || undefined;
}
