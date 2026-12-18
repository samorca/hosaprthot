import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  ID,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreatePricingRateInput,
  normalizePricingQuoteInput,
  normalizePricingStatus,
  normalizeUpdatePricingRateInput,
  type CreatePricingRateInput,
  type PricingQuote,
  type PricingQuoteInput,
  type PricingRate,
  type UpdatePricingRateInput,
} from "@/features/pricing/types";

import {
  majorToMinor,
} from "@/lib/money";

export interface ListPricingRatesQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;

  roomType?: string;

}

export interface PricingRateListResult {
  rates: PricingRate[];

  meta: PageMeta;

  roomTypes: PricingRoomTypeOption[];
}

export interface PricingRoomTypeOption {
  id: ID;

  name: string;

  code: string;
}

interface RatePlanRecord {
  id: ID;

  name: string;

  code: string;

  description?: string;

  status: string;

  stay_restrictions: {
    minimum_nights: number;
    maximum_nights?: number | null;
  };
}

interface RoomTypeRateRecord {
  id: ID;

  property_id: ID;

  room_type_id: ID;

  rate_plan_id: ID;

  period: {
    start_date: string;
    end_date: string;
  };

  nightly_rate: string;

  currency: string;

  status: string;
}

/**
 * Lists pricing rates for a property.
 */
export async function listPricingRates(
  propertyId: ID,
  query: ListPricingRatesQuery = {},
  signal?: AbortSignal,
): Promise<PricingRateListResult> {
  const base =
    pricingPropertyPath(propertyId);

  const [
    ratesResult,
    plansResult,
    roomTypesResult,
  ] = await Promise.all([
    apiClient.getWithMeta<
      RoomTypeRateRecord[],
      PageMeta
    >(
      `${base}/room-type-rates`,
      {
        signal,
        query: pricingRateListQuery(query),
      },
    ),
    apiClient.getWithMeta<
      RatePlanRecord[],
      PageMeta
    >(
      `${base}/rate-plans`,
      {
        signal,
        query: {
          page: 1,
          page_size: 100,
        },
      },
    ),
    apiClient.getWithMeta<
      PricingRoomTypeOption[],
      PageMeta
    >(
      `${base}/room-types`,
      {
        signal,
        query: {
          page: 1,
          page_size: 100,
        },
      },
    ),
  ]);

  const plansById =
    new Map(
      plansResult.data.map(
        (plan) => [plan.id, plan],
      ),
    );

  const roomTypesById =
    new Map(
      roomTypesResult.data.map(
        (roomType) => [roomType.id, roomType],
      ),
    );

  const search =
    query.search?.trim().toLowerCase();

  const rates =
    ratesResult.data
      .map((rate): PricingRate => {
        const plan =
          plansById.get(rate.rate_plan_id);

        const roomType =
          roomTypesById.get(rate.room_type_id);

        const status =
          effectivePricingStatus(
            rate,
            plan,
          );

        return {
          id: rate.id,
          property_id: rate.property_id,
          name: plan?.name ?? `Rate plan ${rate.rate_plan_id}`,
          code: plan?.code,
          description: plan?.description,
          room_type: roomType?.name ?? rate.room_type_id,
          status,
          nightly_price: {
            currency: rate.currency,
            minor: majorToMinor(
              rate.nightly_rate,
              rate.currency,
            ),
          },
          effective_from: rate.period.start_date,
          effective_to: rate.period.end_date,
          minimum_nights:
            plan?.stay_restrictions.minimum_nights,
          maximum_nights:
            plan?.stay_restrictions.maximum_nights ?? undefined,
        };
      })
      .filter((rate) => {
        const requestedStatus =
          normalizePricingStatus(query.status);

        if (
          requestedStatus &&
          normalizePricingStatus(rate.status) !== requestedStatus
        ) {
          return false;
        }

        if (!search) {
          return true;
        }

        return [
          rate.name,
          rate.code,
          rate.room_type,
        ].some((value) =>
          value?.toLowerCase().includes(search),
        );
      });

  return {
    rates,
    meta: ratesResult.meta,
    roomTypes: roomTypesResult.data,
  };
}

/**
 * Retrieves one pricing rate.
 */
export async function getPricingRate(
  propertyId: ID,
  rateId: ID,
  signal?: AbortSignal,
): Promise<PricingRate> {
  return apiClient.get<
    PricingRate
  >(
    pricingRatePath(
      propertyId,
      rateId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a property pricing rate.
 */
export async function createPricingRate(
  propertyId: ID,
  input: CreatePricingRateInput,
  signal?: AbortSignal,
): Promise<PricingRate> {
  return apiClient.post<
    PricingRate,
    CreatePricingRateInput
  >(
    pricingRatesPath(
      propertyId,
    ),
    normalizeCreatePricingRateInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates a pricing rate.
 */
export async function updatePricingRate(
  propertyId: ID,
  rateId: ID,
  input: UpdatePricingRateInput,
  signal?: AbortSignal,
): Promise<PricingRate> {
  return apiClient.put<
    PricingRate,
    UpdatePricingRateInput
  >(
    pricingRatePath(
      propertyId,
      rateId,
    ),
    normalizeUpdatePricingRateInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Removes/deactivates a pricing rate according to the backend domain contract.
 *
 * The frontend does not assume whether DELETE means:
 *
 *   - hard deletion
 *   - soft deletion
 *   - lifecycle deactivation
 */
export async function deletePricingRate(
  propertyId: ID,
  rateId: ID,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<void>(
    pricingRatePath(
      propertyId,
      rateId,
    ),
    {
      signal,
    },
  );
}

/**
 * Calculates pricing for a proposed stay.
 *
 * A quote is not a reservation and does not itself guarantee inventory.
 * Reservation creation must still pass the backend's availability and pricing
 * validation at booking time.
 */
export async function quotePricing(
  propertyId: ID,
  input: PricingQuoteInput,
  signal?: AbortSignal,
): Promise<PricingQuote> {
  const normalized =
    normalizePricingQuoteInput(
      input,
    );

  return apiClient.post<
    PricingQuote,
    PricingQuoteInput
  >(
    pricingQuotePath(
      propertyId,
    ),
    normalized,
    {
      signal,
    },
  );
}

export const pricingApi = {
  list:
    listPricingRates,

  get:
    getPricingRate,

  create:
    createPricingRate,

  update:
    updatePricingRate,

  delete:
    deletePricingRate,

  quote:
    quotePricing,
} as const;

function pricingBasePath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(
      propertyId,
      "Property ID",
    );

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}/pricing`;
}

function pricingPropertyPath(
  propertyId: ID,
): string {
  const normalizedPropertyId =
    requiredId(propertyId, "Property ID");

  return `/api/v1/properties/${encodeURIComponent(
    normalizedPropertyId,
  )}`;
}

function pricingRatesPath(
  propertyId: ID,
): string {
  return `${pricingBasePath(
    propertyId,
  )}/rates`;
}

function pricingRatePath(
  propertyId: ID,
  rateId: ID,
): string {
  const normalizedRateId =
    requiredId(
      rateId,
      "Pricing rate ID",
    );

  return `${pricingRatesPath(
    propertyId,
  )}/${encodeURIComponent(
    normalizedRateId,
  )}`;
}

function pricingQuotePath(
  propertyId: ID,
): string {
  return `${pricingBasePath(
    propertyId,
  )}/quote`;
}

function pricingRateListQuery(
  query: ListPricingRatesQuery,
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

  const status =
    normalizePricingStatus(query.status);

  if (
    status === "ACTIVE" ||
    status === "INACTIVE"
  ) {
    result.status =
      status;
  }

  const roomType =
    query.roomType?.trim();

  if (roomType) {
    result.room_type_id =
      roomType;
  }

  return result;
}

function effectivePricingStatus(
  rate: RoomTypeRateRecord,
  plan: RatePlanRecord | undefined,
): string {
  if (
    normalizePricingStatus(rate.status) !== "ACTIVE" ||
    normalizePricingStatus(plan?.status) !== "ACTIVE"
  ) {
    return "INACTIVE";
  }

  const today =
    new Date().toISOString().slice(0, 10);

  const startDate =
    rate.period.start_date.slice(0, 10);

  const endDate =
    rate.period.end_date.slice(0, 10);

  if (startDate > today) {
    return "SCHEDULED";
  }

  if (endDate <= today) {
    return "EXPIRED";
  }

  return "ACTIVE";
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
