import {
  isApiErrorResponse,
  type ApiErrorCode,
  type ApiErrorPayload,
} from "@/types/api";

/**
 * Frontend representation of a failed Gold Crown International Hotel API request.
 *
 * Components should normally handle this type instead of depending directly
 * on fetch(), Response, or arbitrary thrown values.
 */
export class ApiError extends Error {
  readonly code: ApiErrorCode;

  readonly status: number | null;

  readonly details?: Record<string, unknown>;

  readonly requestId?: string;

  readonly cause?: unknown;

  constructor(options: {
    message: string;
    code?: ApiErrorCode;
    status?: number | null;
    details?: Record<string, unknown>;
    requestId?: string;
    cause?: unknown;
  }) {
    super(options.message);

    this.name = "ApiError";

    this.code =
      options.code ?? "INTERNAL";

    this.status =
      options.status ?? null;

    this.details =
      options.details;

    this.requestId =
      options.requestId;

    this.cause =
      options.cause;

    Object.setPrototypeOf(
      this,
      new.target.prototype,
    );
  }

  /**
   * Reports whether this failure represents authentication being required.
   */
  get isUnauthenticated(): boolean {
    return (
      this.status === 401 ||
      this.code === "UNAUTHENTICATED"
    );
  }

  /**
   * Reports whether the authenticated caller lacks permission.
   */
  get isForbidden(): boolean {
    return (
      this.status === 403 ||
      this.code === "FORBIDDEN"
    );
  }

  get isNotFound(): boolean {
    return (
      this.status === 404 ||
      this.code === "NOT_FOUND"
    );
  }

  get isConflict(): boolean {
    return (
      this.status === 409 ||
      this.code === "CONFLICT" ||
      this.code === "ALREADY_EXISTS"
    );
  }

  get isValidation(): boolean {
    return (
      this.status === 400 ||
      this.code === "INVALID_ARGUMENT" ||
      this.code === "VALIDATION_FAILED"
    );
  }

  get isRateLimited(): boolean {
    return (
      this.status === 429 ||
      this.code === "RATE_LIMITED"
    );
  }

  get isUnavailable(): boolean {
    return (
      this.status === 503 ||
      this.code === "UNAVAILABLE"
    );
  }

  get isServerError(): boolean {
    return (
      this.status !== null &&
      this.status >= 500
    );
  }
}

/**
 * Represents a browser/network failure where no usable HTTP response reached
 * the application.
 */
export class NetworkError extends ApiError {
  constructor(
    message = "Unable to reach Gold Crown Intl.",
    cause?: unknown,
  ) {
    super({
      message,
      code: "UNAVAILABLE",
      status: null,
      cause,
    });

    this.name = "NetworkError";
  }
}

/**
 * Represents an HTTP response that did not match the Gold Crown International Hotel API
 * contract.
 */
export class InvalidApiResponseError extends ApiError {
  constructor(
    status: number,
    cause?: unknown,
  ) {
    super({
      message:
        "Gold Crown Intl returned an invalid response.",
      code: "INTERNAL",
      status,
      cause,
    });

    this.name =
      "InvalidApiResponseError";
  }
}

/**
 * Represents an intentionally aborted request.
 */
export class RequestAbortedError extends ApiError {
  constructor(
    cause?: unknown,
  ) {
    super({
      message: "Request was cancelled.",
      code: "REQUEST_ABORTED",
      status: null,
      cause,
    });

    this.name =
      "RequestAbortedError";
  }
}

/**
 * Creates a strongly typed ApiError from the backend's public error payload.
 */
export function apiErrorFromPayload(
  payload: ApiErrorPayload,
  status: number,
): ApiError {
  return new ApiError({
    message:
      payload.message ||
      defaultMessageForStatus(status),

    code:
      payload.code ||
      defaultCodeForStatus(status),

    status,

    details:
      payload.details,

    requestId:
      payload.request_id,
  });
}

/**
 * Converts an unknown parsed HTTP error body into the standard frontend error.
 */
export function apiErrorFromResponseBody(
  body: unknown,
  status: number,
): ApiError {
  if (isApiErrorResponse(body)) {
    return apiErrorFromPayload(
      body.error,
      status,
    );
  }

  return new ApiError({
    message:
      defaultMessageForStatus(status),

    code:
      defaultCodeForStatus(status),

    status,
  });
}

/**
 * Normalizes arbitrary thrown values so UI code can consistently work with
 * ApiError.
 */
export function normalizeApiError(
  error: unknown,
): ApiError {
  if (error instanceof ApiError) {
    return error;
  }

  if (isAbortError(error)) {
    return new RequestAbortedError(
      error,
    );
  }

  if (error instanceof TypeError) {
    // fetch() commonly reports transport/CORS failures as TypeError.
    return new NetworkError(
      "Unable to connect to Gold Crown Intl.",
      error,
    );
  }

  if (error instanceof Error) {
    return new ApiError({
      message: error.message ||
        "An unexpected error occurred.",

      code: "INTERNAL",

      status: null,

      cause: error,
    });
  }

  return new ApiError({
    message:
      "An unexpected error occurred.",

    code: "INTERNAL",

    status: null,

    cause: error,
  });
}

/**
 * Returns a safe message suitable for normal UI display.
 *
 * We intentionally use the API's public error message rather than exposing
 * arbitrary internal causes.
 */
export function apiErrorMessage(
  error: unknown,
): string {
  return normalizeApiError(
    error,
  ).message;
}

/**
 * Returns the request identifier associated with an API failure.
 *
 * This can be displayed in a support/error component so a failed frontend
 * request can be correlated with backend logs.
 */
export function apiErrorRequestId(
  error: unknown,
): string | undefined {
  return normalizeApiError(
    error,
  ).requestId;
}

function isAbortError(
  error: unknown,
): boolean {
  if (
    typeof DOMException !== "undefined" &&
    error instanceof DOMException
  ) {
    return error.name === "AbortError";
  }

  return (
    error instanceof Error &&
    error.name === "AbortError"
  );
}

function defaultCodeForStatus(
  status: number,
): ApiErrorCode {
  switch (status) {
    case 400:
      return "INVALID_ARGUMENT";

    case 401:
      return "UNAUTHENTICATED";

    case 403:
      return "FORBIDDEN";

    case 404:
      return "NOT_FOUND";

    case 409:
      return "CONFLICT";

    case 412:
      return "PRECONDITION_FAILED";

    case 429:
      return "RATE_LIMITED";

    case 503:
      return "UNAVAILABLE";

    default:
      return "INTERNAL";
  }
}

function defaultMessageForStatus(
  status: number,
): string {
  switch (status) {
    case 400:
      return "The request is invalid.";

    case 401:
      return "Please sign in to continue.";

    case 403:
      return "You do not have permission to perform this action.";

    case 404:
      return "The requested resource was not found.";

    case 409:
      return "The request conflicts with the current resource state.";

    case 412:
      return "The request cannot be completed in the current state.";

    case 429:
      return "Too many requests. Please try again shortly.";

    case 503:
      return "Gold Crown Intl is temporarily unavailable.";

    default:
      if (status >= 500) {
        return "Gold Crown Intl encountered an unexpected error.";
      }

      return "The request could not be completed.";
  }
}
