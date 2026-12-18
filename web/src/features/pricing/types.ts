import type {
  ID,
  Money,
  RFC3339Timestamp,
} from "@/types/api";

/**
 * Common pricing lifecycle values understood by the frontend.
 *
 * The backend remains authoritative for the complete allowed state set.
 */
export type PricingStatus =
  | "ACTIVE"
  | "INACTIVE"
  | "SCHEDULED"
  | "EXPIRED";

/**
 * A property pricing/rate rule.
 *
 * Prices use exact integer minor units through Money rather than floating
 * point business values.
 */
export interface PricingRate {
  id: ID;

  property_id: ID;

  /**
   * Human-readable rate name.
   *
   * Examples:
   *
   *   Standard Rate
   *   Weekend Rate
   *   Corporate Rate
   */
  name: string;

  code?: string;

  description?: string;

  /**
   * Optional room-type scope.
   *
   * An omitted value can represent a property-wide/general rate depending on
   * the backend contract.
   */
  room_type?: string;

  status: PricingStatus | string;

  /**
   * Base nightly price.
   */
  nightly_price: Money;

  /**
   * Inclusive effective period when supplied by the backend.
   */
  effective_from?: RFC3339Timestamp;

  effective_to?: RFC3339Timestamp;

  /**
   * Optional minimum/maximum stay restrictions.
   */
  minimum_nights?: number;

  maximum_nights?: number;

  /**
   * Optional occupancy restrictions.
   */
  maximum_occupancy?: number;

  created_at?: RFC3339Timestamp;

  updated_at?: RFC3339Timestamp;
}

/**
 * Input used to create a pricing rate.
 */
export interface CreatePricingRateInput {
  name: string;

  code?: string;

  description?: string;

  room_type?: string;

  nightly_price: Money;

  effective_from?: RFC3339Timestamp;

  effective_to?: RFC3339Timestamp;

  minimum_nights?: number;

  maximum_nights?: number;

  maximum_occupancy?: number;
}

/**
 * Mutable pricing fields.
 */
export interface UpdatePricingRateInput {
  name?: string;

  code?: string;

  description?: string;

  room_type?: string;

  status?: PricingStatus | string;

  nightly_price?: Money;

  effective_from?: RFC3339Timestamp;

  effective_to?: RFC3339Timestamp;

  minimum_nights?: number;

  maximum_nights?: number;

  maximum_occupancy?: number;
}

/**
 * Optional quote input used when a property needs pricing calculated for a
 * proposed stay.
 */
export interface PricingQuoteInput {
  room_id?: ID;

  room_type?: string;

  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  adults?: number;

  children?: number;
}

/**
 * Pricing quote returned for a proposed stay.
 */
export interface PricingQuote {
  property_id: ID;

  room_id?: ID;

  room_type?: string;

  from: RFC3339Timestamp;

  to: RFC3339Timestamp;

  nights?: number;

  nightly_price?: Money;

  subtotal?: Money;

  taxes?: Money;

  fees?: Money;

  total: Money;

  /**
   * Optional rate/rule that produced the quote.
   */
  rate_id?: ID;

  rate_name?: string;
}

export function pricingRateDisplayName(
  rate:
    | PricingRate
    | null
    | undefined,
): string {
  if (!rate) {
    return "";
  }

  const name =
    rate.name.trim();

  if (
    rate.code?.trim()
  ) {
    return `${name || "Rate"} · ${rate.code.trim()}`;
  }

  return name || rate.id;
}

export function normalizePricingStatus(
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

export function normalizeCreatePricingRateInput(
  input: CreatePricingRateInput,
): CreatePricingRateInput {
  validateMoney(
    input.nightly_price,
  );

  const result:
    CreatePricingRateInput = {
    name:
      input.name.trim(),

    nightly_price: {
      currency:
        input.nightly_price.currency
          .trim()
          .toUpperCase(),

      minor:
        input.nightly_price.minor,
    },
  };

  assignCommonPricingFields(
    result,
    input,
  );

  return result;
}

export function normalizeUpdatePricingRateInput(
  input: UpdatePricingRateInput,
): UpdatePricingRateInput {
  const result:
    UpdatePricingRateInput = {};

  if (
    input.name !== undefined
  ) {
    result.name =
      input.name.trim();
  }

  if (
    input.status !== undefined
  ) {
    result.status =
      normalizePricingStatus(
        input.status,
      );
  }

  if (
    input.nightly_price !==
    undefined
  ) {
    validateMoney(
      input.nightly_price,
    );

    result.nightly_price = {
      currency:
        input.nightly_price.currency
          .trim()
          .toUpperCase(),

      minor:
        input.nightly_price.minor,
    };
  }

  assignCommonPricingFields(
    result,
    input,
  );

  return result;
}

export function normalizePricingQuoteInput(
  input: PricingQuoteInput,
): PricingQuoteInput {
  const result:
    PricingQuoteInput = {
    from:
      input.from.trim(),

    to:
      input.to.trim(),
  };

  if (
    !result.from ||
    !result.to
  ) {
    throw new Error(
      "Pricing quote period is required.",
    );
  }

  if (
    input.room_id?.trim()
  ) {
    result.room_id =
      input.room_id.trim();
  }

  if (
    input.room_type?.trim()
  ) {
    result.room_type =
      input.room_type.trim();
  }

  if (
    input.adults !== undefined
  ) {
    result.adults =
      positiveInteger(
        input.adults,
        "Adults",
      );
  }

  if (
    input.children !== undefined
  ) {
    result.children =
      nonNegativeInteger(
        input.children,
        "Children",
      );
  }

  return result;
}

function assignCommonPricingFields(
  target:
    | CreatePricingRateInput
    | UpdatePricingRateInput,
  source:
    | CreatePricingRateInput
    | UpdatePricingRateInput,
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
    source.description !==
    undefined
  ) {
    target.description =
      optionalString(
        source.description,
      );
  }

  if (
    source.room_type !==
    undefined
  ) {
    target.room_type =
      optionalString(
        source.room_type,
      );
  }

  if (
    source.effective_from !==
    undefined
  ) {
    target.effective_from =
      optionalString(
        source.effective_from,
      );
  }

  if (
    source.effective_to !==
    undefined
  ) {
    target.effective_to =
      optionalString(
        source.effective_to,
      );
  }

  if (
    source.minimum_nights !==
    undefined
  ) {
    target.minimum_nights =
      positiveInteger(
        source.minimum_nights,
        "Minimum nights",
      );
  }

  if (
    source.maximum_nights !==
    undefined
  ) {
    target.maximum_nights =
      positiveInteger(
        source.maximum_nights,
        "Maximum nights",
      );
  }

  if (
    source.maximum_occupancy !==
    undefined
  ) {
    target.maximum_occupancy =
      positiveInteger(
        source.maximum_occupancy,
        "Maximum occupancy",
      );
  }
}

function validateMoney(
  value: Money,
): void {
  if (
    !value.currency
      .trim()
  ) {
    throw new Error(
      "Currency is required.",
    );
  }

  if (
    !Number.isSafeInteger(
      value.minor,
    )
  ) {
    throw new Error(
      "Price minor units must be a safe integer.",
    );
  }

  if (value.minor < 0) {
    throw new Error(
      "Price cannot be negative.",
    );
  }
}

function positiveInteger(
  value: number,
  label: string,
): number {
  if (
    !Number.isInteger(
      value,
    ) ||
    value < 1
  ) {
    throw new Error(
      `${label} must be a positive integer.`,
    );
  }

  return value;
}

function nonNegativeInteger(
  value: number,
  label: string,
): number {
  if (
    !Number.isInteger(
      value,
    ) ||
    value < 0
  ) {
    throw new Error(
      `${label} must be a non-negative integer.`,
    );
  }

  return value;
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
