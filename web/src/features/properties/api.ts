import {
  apiClient,
} from "@/api/client";

import type {
  ApiQuery,
  PageMeta,
} from "@/types/api";

import {
  normalizeCreatePropertyInput,
  normalizeUpdatePropertyInput,
  type CreatePropertyInput,
  type Property,
  type UpdatePropertyInput,
  type PropertyConfiguration,
} from "@/features/properties/types";
import type {
  HotelConfiguration,
} from "@/types/hotel-configuration";

export interface ListPropertiesQuery {
  page?: number;

  pageSize?: number;

  search?: string;

  status?: string;
}

export interface PropertyListResult {
  properties: Property[];

  meta: PageMeta;
}

const propertiesBasePath =
  "/api/v1/properties";

/**
 * Lists properties visible to the authenticated user.
 */
export async function listProperties(
  query: ListPropertiesQuery = {},
  signal?: AbortSignal,
): Promise<PropertyListResult> {
  const result =
    await apiClient.getWithMeta<
      Property[],
      PageMeta
    >(
      propertiesBasePath,
      {
        signal,

        query:
          propertyListQuery(
            query,
          ),
      },
    );

  return {
    properties:
      result.data,

    meta:
      result.meta,
  };
}

/**
 * Retrieves one property.
 */
export async function getProperty(
  propertyId: string,
  signal?: AbortSignal,
): Promise<Property> {
  return apiClient.get<Property>(
    propertyPath(
      propertyId,
    ),
    {
      signal,
    },
  );
}

/**
 * Creates a property.
 *
 * The backend remains authoritative for permission checks, uniqueness,
 * timezone validity, currency policy, and other domain invariants.
 */
export async function createProperty(
  input: CreatePropertyInput,
  signal?: AbortSignal,
): Promise<Property> {
  return apiClient.post<
    Property,
    CreatePropertyInput
  >(
    propertiesBasePath,
    normalizeCreatePropertyInput(
      input,
    ),
    {
      signal,
    },
  );
}

/**
 * Updates mutable property fields.
 */
export async function updateProperty(
  propertyId: string,
  input: UpdatePropertyInput,
  signal?: AbortSignal,
): Promise<Property> {
  return apiClient.put<
    Property,
    UpdatePropertyInput
  >(
    propertyPath(
      propertyId,
    ),
    normalizeUpdatePropertyInput(
      input,
    ),
    {
      signal,
    },
  );
}

export async function getPropertyConfiguration(
  propertyId: string,
  signal?: AbortSignal,
): Promise<PropertyConfiguration> {
  return apiClient.get<PropertyConfiguration>(
    `${propertyPath(propertyId)}/configuration`,
    { signal },
  );
}

export async function updatePropertyConfiguration(
  propertyId: string,
  overrides: HotelConfiguration,
): Promise<PropertyConfiguration> {
  return apiClient.put<PropertyConfiguration>(
    `${propertyPath(propertyId)}/configuration`,
    { overrides },
  );
}

/**
 * Deletes/deactivates a property according to the backend's domain contract.
 *
 * The backend's existing lifecycle route deactivates the property instead of
 * destructively deleting its record.
 */
export async function deleteProperty(
  propertyId: string,
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.post<void>(
    `${propertyPath(
      propertyId,
    )}/set-inactive`,
    {},
    {
      signal,
    },
  );
}

export const propertiesApi = {
  list:
    listProperties,

  get:
    getProperty,

  create:
    createProperty,

  update:
    updateProperty,

  getConfiguration:
    getPropertyConfiguration,

  updateConfiguration:
    updatePropertyConfiguration,

  delete:
    deleteProperty,
} as const;

function propertyPath(
  propertyId: string,
): string {
  const normalized =
    propertyId.trim();

  if (!normalized) {
    throw new Error(
      "Property ID is required.",
    );
  }

  return `${propertiesBasePath}/${encodeURIComponent(
    normalized,
  )}`;
}

function propertyListQuery(
  query: ListPropertiesQuery,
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
    query.status
      ?.trim()
      .toUpperCase();

  if (status) {
    result.status =
      status;
  }

  return result;
}
