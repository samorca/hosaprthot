/**
 * Standard successful response envelope returned by the Gold Crown International Hotel API.
 *
 * Backend equivalent:
 *
 *   internal/platform/httpserver.Response
 */
export interface ApiResponse<T> {
  data: T;

  meta?: unknown;
}

/**
 * Successful collection response with strongly typed metadata.
 */
export interface ApiResponseWithMeta<
  T,
  M,
> {
  data: T;

  meta: M;
}

/**
 * Pagination metadata returned by collection endpoints.
 *
 * Backend equivalent:
 *
 *   internal/platform/httpserver.PageMeta
 */
export interface PageMeta {
  page?: number;

  page_size?: number;

  total_items?: number;

  total_pages?: number;
}

/**
 * Generic paginated API response.
 */
export type PaginatedResponse<T> =
  ApiResponseWithMeta<T[], PageMeta>;

/**
 * Stable application error codes currently used by the backend.
 *
 * Keep this union synchronized with:
 *
 *   internal/platform/errors
 *
 * Unknown future server codes remain supported through ApiErrorCode.
 */
export type KnownApiErrorCode =
  | "INVALID_ARGUMENT"
  | "VALIDATION_FAILED"
  | "UNAUTHENTICATED"
  | "FORBIDDEN"
  | "NOT_FOUND"
  | "CONFLICT"
  | "ALREADY_EXISTS"
  | "PRECONDITION_FAILED"
  | "RATE_LIMITED"
  | "UNAVAILABLE"
  | "INTERNAL";

/**
 * Allows newer backend codes to reach the frontend without breaking runtime
 * error handling before this type definition is updated.
 */
export type ApiErrorCode =
  | KnownApiErrorCode
  | (string & {});

/**
 * Public error payload returned by Gold Crown International Hotel.
 *
 * Backend equivalent:
 *
 *   internal/platform/httpserver.APIError
 */
export interface ApiErrorPayload {
  code: ApiErrorCode;

  message: string;

  details?: Record<string, unknown>;

  request_id?: string;
}

/**
 * Standard failed response envelope.
 */
export interface ApiErrorResponse {
  error: ApiErrorPayload;
}

/**
 * Query values accepted by the shared API client.
 */
export type ApiQueryPrimitive =
  | string
  | number
  | boolean;

export type ApiQueryValue =
  | ApiQueryPrimitive
  | null
  | undefined;

export type ApiQuery =
  Record<string, ApiQueryValue>;

/**
 * Shared pagination query.
 */
export interface PaginationQuery {
  page?: number;

  page_size?: number;
}

/**
 * Common server-generated identifier representation.
 *
 * We intentionally keep API IDs as strings in the browser rather than trying
 * to duplicate the backend identifier implementation.
 */
export type ID = string;

/**
 * RFC3339 timestamp received from or sent to the backend.
 *
 * TypeScript cannot enforce RFC3339 formatting at compile time, so this alias
 * documents the transport contract while date helpers perform runtime
 * parsing/formatting.
 */
export type RFC3339Timestamp =
  string;

/**
 * Exact monetary value represented using integer minor units.
 *
 * Never convert authoritative monetary state into floating-point arithmetic.
 */
export interface Money {
  currency: string;

  minor: number;
}

/**
 * Type guard for the standard API error envelope.
 */
export function isApiErrorResponse(
  value: unknown,
): value is ApiErrorResponse {
  if (
    value === null ||
    typeof value !== "object"
  ) {
    return false;
  }

  const candidate =
    value as Partial<ApiErrorResponse>;

  if (
    candidate.error === null ||
    typeof candidate.error !== "object"
  ) {
    return false;
  }

  const error =
    candidate.error as Partial<ApiErrorPayload>;

  return (
    typeof error.code === "string" &&
    typeof error.message === "string"
  );
}

/**
 * Type guard for the standard successful response envelope.
 */
export function isApiResponse<T = unknown>(
  value: unknown,
): value is ApiResponse<T> {
  return (
    value !== null &&
    typeof value === "object" &&
    "data" in value
  );
}
