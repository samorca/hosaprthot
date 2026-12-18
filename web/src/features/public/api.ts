import {
  apiClient,
} from "@/api/client";

import type {
  ID,
  PageMeta,
} from "@/types/api";

export interface PublicProperty {
  id: ID;
  name: string;
  slug: string;
  description?: string;
  contact?: {
    email?: string;
    phone?: string;
    website_url?: string;
  };
  address?: {
    line1?: string;
    line2?: string;
    city?: string;
    region?: string;
    postal_code?: string;
    country_code?: string;
  };
  timezone: string;
  currency: string;
  images?: Array<{
    object_key: string;
    alt_text?: string;
    is_cover: boolean;
  }>;
}

export function publicPropertyLocation(property: PublicProperty): string {
  const address = property.address;
  return [
    address?.line1,
    address?.line2,
    address?.city,
    address?.region,
    address?.postal_code,
    address?.country_code,
  ].filter((part) => part?.trim()).join(", ");
}

export interface PublicAvailabilitySearchInput {
  property_slug?: string;
  location?: string;
  check_in: string;
  check_out: string;
  adults: number;
  children: number;
  rooms: number;
}

export interface PublicOffer {
  room_type_id: ID;
  room_type_name: string;
  room_type_code: string;
  capacity: number;
  rate_plan_id: ID;
  rate_plan_name: string;
  currency: string;
  total_minor: number;
  breakfast_included: boolean;
  refundable: boolean;
  cancellation_policy?: string;
  remaining_inventory: number;
}

export interface PublicPropertyOffers {
  property: PublicProperty;
  offers: PublicOffer[];
}

export interface PublicAvailabilitySearchResult {
  properties: PublicPropertyOffers[];
  meta: PageMeta;
}

export interface PublicReservation {
  id: ID;

  property_id: ID;

  confirmation_code: string;

  status: string;

  checkout?: {
    status: "unpaid" | "redirect" | "simulated" | "failed" | "confirmation_failed";
    checkout_url?: string;
  };

  stay: {
    check_in: string;

    check_out: string;
  };
}

export interface CreatePublicReservationInput {
  payment_choice?: "reserve" | "online";
  room_type_id: ID;

  rate_plan_id: ID;

  check_in: string;

  check_out: string;

  adults: number;

  children: number;

  units: number;

  guest_first_name: string;

  guest_last_name: string;

  guest_email: string;

  guest_phone: string;

  guest_travel_from_country?: string;

  guest_travel_to_country?: string;

  special_requests?: string;
}

export async function createPublicReservation(
  propertyId: ID,
  input: CreatePublicReservationInput,
  signal?: AbortSignal,
): Promise<PublicReservation> {
  const normalizedPropertyId =
    requiredId(propertyId, "Property ID");

  return apiClient.post<
    PublicReservation,
    CreatePublicReservationInput
  >(
    `/api/v1/public/properties/${encodeURIComponent(
      normalizedPropertyId,
    )}/reservations`,
    input,
    {
      signal,
    },
  );
}

export const publicReservationsApi = {
  create: createPublicReservation,
} as const;

export async function listPublicProperties(
  organizationSlug: string,
  location = "",
  signal?: AbortSignal,
): Promise<PublicProperty[]> {
  const slug = requiredSlug(organizationSlug, "Organization slug");
  const firstPage = await apiClient.getWithMeta<
    PublicProperty[],
    PageMeta
  >(
    `/api/v1/public/organizations/${encodeURIComponent(slug)}/properties`,
    {
      signal,
      query: {
        page: 1,
        page_size: 100,
        location: location.trim() || undefined,
      },
    },
  );
  const properties = [...firstPage.data];

  for (let page = 2; page <= (firstPage.meta.total_pages ?? 1); page += 1) {
    const result = await apiClient.getWithMeta<
      PublicProperty[],
      PageMeta
    >(
      `/api/v1/public/organizations/${encodeURIComponent(slug)}/properties`,
      {
        signal,
        query: {
          page,
          page_size: 100,
          location: location.trim() || undefined,
        },
      },
    );
    properties.push(...result.data);
  }

  return properties;
}

export async function getPublicProperty(
  propertySlug: string,
  signal?: AbortSignal,
): Promise<PublicProperty> {
  const slug = requiredSlug(propertySlug, "Property slug");
  return apiClient.get<PublicProperty>(
    `/api/v1/public/properties/${encodeURIComponent(slug)}`,
    { signal },
  );
}

export async function searchPublicAvailability(
  organizationSlug: string,
  input: PublicAvailabilitySearchInput,
  page = 1,
  signal?: AbortSignal,
): Promise<PublicAvailabilitySearchResult> {
  const slug = requiredSlug(organizationSlug, "Organization slug");
  return apiClient.post<
    PublicAvailabilitySearchResult,
    PublicAvailabilitySearchInput
  >(
    `/api/v1/public/organizations/${encodeURIComponent(slug)}/availability/search`,
    input,
    {
      signal,
      query: { page, page_size: 25 },
    },
  );
}

function requiredId(
  value: ID,
  label: string,
): string {
  const normalized = value.trim();

  if (!normalized) {
    throw new Error(`${label} is required.`);
  }

  return normalized;
}

function requiredSlug(value: string, label: string): string {
  const normalized = value.trim();
  if (!normalized) {
    throw new Error(`${label} is required.`);
  }
  return normalized;
}
