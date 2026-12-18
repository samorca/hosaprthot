import { apiUrl } from "@/app/config";

import {
  ApiError,
  InvalidApiResponseError,
  NetworkError,
  RequestAbortedError,
  apiErrorFromResponseBody,
} from "@/api/errors";

import {
  isApiResponse,
  type ApiQuery,
  type ApiResponse,
  type ApiResponseWithMeta,
} from "@/types/api";

import {
  AUTH_SESSION_EXPIRED_EVENT,
} from "@/features/auth/sessionEvents";

export type HttpMethod =
  | "GET"
  | "POST"
  | "PUT"
  | "PATCH"
  | "DELETE";

export interface RequestOptions<
  TBody = unknown,
> {
  query?: ApiQuery;

  body?: TBody;

  headers?: HeadersInit;

  signal?: AbortSignal;

  /**
   * Browser credential policy.
   *
   * "include" is the default because Gold Crown International Hotel may use secure
   * cookie-based authentication/session behavior.
   */
  credentials?: RequestCredentials;
}

export interface ApiResult<T> {
  data: T;

  meta?: unknown;

  status: number;

  requestId?: string;

  headers: Headers;
}

export interface ApiResultWithMeta<
  T,
  M,
> extends ApiResult<T> {
  meta: M;
}

const REQUEST_ID_HEADER =
  "X-Request-ID";

const AUTH_REFRESH_PATH =
  "/api/v1/auth/refresh";

/**
 * Shared Gold Crown International Hotel HTTP client.
 *
 * Feature packages should use this client rather than calling fetch()
 * independently so authentication, error handling, query serialization,
 * cancellation, and response parsing remain consistent.
 */
export class ApiClient {
  private refreshPromise:
    Promise<boolean> | null = null;

  async get<T>(
    path: string,
    options: Omit<
      RequestOptions<never>,
      "body"
    > = {},
  ): Promise<T> {
    const result =
      await this.request<T>(
        "GET",
        path,
        options,
      );

    return result.data;
  }

  async getResult<T>(
    path: string,
    options: Omit<
      RequestOptions<never>,
      "body"
    > = {},
  ): Promise<ApiResult<T>> {
    return this.request<T>(
      "GET",
      path,
      options,
    );
  }

  async getBlob(
    path: string,
    options: Omit<RequestOptions<never>, "body"> = {},
  ): Promise<ApiResult<Blob>> {
    const headers = new Headers(options.headers);
    headers.set("Accept", "*/*");
    const blobOptions = { ...options, headers };
    let response = await this.fetchResponse(
      "GET",
      path,
      blobOptions,
    );

    if (response.status === 401 && shouldAttemptSessionRefresh(path)) {
      const refreshed = await this.refreshSessionTokens();
      if (refreshed) {
        response = await this.fetchResponse(
          "GET",
          path,
          blobOptions,
        );
      }
      if (!refreshed || response.status === 401) {
        this.notifySessionExpired();
      }
    }

    const requestId = response.headers.get(REQUEST_ID_HEADER) ?? undefined;
    if (!response.ok) {
      const payload = await parseJsonResponse(response);
      throw apiErrorFromResponseBody(payload, response.status);
    }

    return {
      data: await response.blob(),
      status: response.status,
      requestId,
      headers: response.headers,
    };
  }

  async getWithMeta<T, M>(
    path: string,
    options: Omit<
      RequestOptions<never>,
      "body"
    > = {},
  ): Promise<ApiResultWithMeta<T, M>> {
    return this.requestWithMeta<T, M>(
      "GET",
      path,
      options,
    );
  }

  async post<TResponse, TBody = unknown>(
    path: string,
    body?: TBody,
    options: Omit<
      RequestOptions<TBody>,
      "body"
    > = {},
  ): Promise<TResponse> {
    const result =
      await this.request<
        TResponse,
        TBody
      >(
        "POST",
        path,
        {
          ...options,
          body,
        },
      );

    return result.data;
  }

  async put<TResponse, TBody = unknown>(
    path: string,
    body?: TBody,
    options: Omit<
      RequestOptions<TBody>,
      "body"
    > = {},
  ): Promise<TResponse> {
    const result =
      await this.request<
        TResponse,
        TBody
      >(
        "PUT",
        path,
        {
          ...options,
          body,
        },
      );

    return result.data;
  }

  async patch<TResponse, TBody = unknown>(
    path: string,
    body?: TBody,
    options: Omit<
      RequestOptions<TBody>,
      "body"
    > = {},
  ): Promise<TResponse> {
    const result =
      await this.request<
        TResponse,
        TBody
      >(
        "PATCH",
        path,
        {
          ...options,
          body,
        },
      );

    return result.data;
  }

  async delete<T = void>(
    path: string,
    options: RequestOptions = {},
  ): Promise<T> {
    const result =
      await this.request<T>(
        "DELETE",
        path,
        options,
      );

    return result.data;
  }

  /**
   * Executes a request and returns response metadata in addition to data.
   *
   * Use this when callers need status, headers, request ID, or untyped
   * response metadata.
   */
  async request<
    TResponse,
    TBody = unknown,
  >(
    method: HttpMethod,
    path: string,
    options: RequestOptions<TBody> = {},
  ): Promise<ApiResult<TResponse>> {
    let response =
      await this.fetchResponse(
        method,
        path,
        options,
      );

    if (
      response.status === 401 &&
      shouldAttemptSessionRefresh(
        path,
      )
    ) {
      const refreshed =
        await this.refreshSessionTokens();

      if (refreshed) {
        response =
          await this.fetchResponse(
            method,
            path,
            options,
          );
      }

      if (!refreshed || response.status === 401) {
        this.notifySessionExpired();
      }
    }

    const requestId =
      response.headers.get(
        REQUEST_ID_HEADER,
      ) ?? undefined;

    if (
      response.status === 204 ||
      response.status === 205
    ) {
      return {
        data: undefined as TResponse,

        status:
          response.status,

        requestId,

        headers:
          response.headers,
      };
    }

    const payload =
      await parseJsonResponse(
        response,
      );

    if (!response.ok) {
      throw apiErrorFromResponseBody(
        payload,
        response.status,
      );
    }

    if (!isApiResponse<TResponse>(
      payload,
    )) {
      throw new InvalidApiResponseError(
        response.status,
        payload,
      );
    }

    return {
      data: payload.data,

      meta: payload.meta,

      status:
        response.status,

      requestId,

      headers:
        response.headers,
    };
  }

  /**
   * Executes a request where response metadata is mandatory.
   */
  async requestWithMeta<
    TResponse,
    TMeta,
    TBody = unknown,
  >(
    method: HttpMethod,
    path: string,
    options: RequestOptions<TBody> = {},
  ): Promise<
    ApiResultWithMeta<
      TResponse,
      TMeta
    >
  > {
    const result =
      await this.request<
        TResponse,
        TBody
      >(
        method,
        path,
        options,
      );

    if (result.meta === undefined) {
      throw new InvalidApiResponseError(
        result.status,
        "response metadata is missing",
      );
    }

    return {
      ...result,

      meta:
        result.meta as TMeta,
    };
  }

  private async fetchResponse<TBody>(
    method: HttpMethod,
    path: string,
    options: RequestOptions<TBody>,
  ): Promise<Response> {
    const url = buildRequestUrl(
      path,
      options.query,
    );

    const headers =
      new Headers(
        options.headers,
      );

    if (!headers.has("Accept")) {
      headers.set("Accept", "application/json");
    }

    const requestInit: RequestInit = {
      method,

      headers,

      credentials:
        options.credentials ??
        "include",

      signal:
        options.signal,
    };

    if (options.body !== undefined) {
      if (
        isNativeBody(
          options.body,
        )
      ) {
        requestInit.body =
          options.body;

        // Native body types may define their own content type. For example,
        // the browser must generate multipart boundaries for FormData.
      } else {
        if (
          !headers.has(
            "Content-Type",
          )
        ) {
          headers.set(
            "Content-Type",
            "application/json",
          );
        }

        requestInit.body =
          JSON.stringify(
            options.body,
          );
      }
    }

    try {
      return await fetch(
        url,
        requestInit,
      );
    } catch (error) {
      if (isAbortError(error)) {
        throw new RequestAbortedError(
          error,
        );
      }

      throw new NetworkError(
        "Unable to connect to Gold Crown Intl.",
        error,
      );
    }
  }

  private refreshSessionTokens():
    Promise<boolean> {
    if (this.refreshPromise) {
      return this.refreshPromise;
    }

    const refreshPromise =
      this.performSessionRefresh().finally(
        () => {
          if (
            this.refreshPromise ===
            refreshPromise
          ) {
            this.refreshPromise = null;
          }
        },
      );

    this.refreshPromise =
      refreshPromise;

    return refreshPromise;
  }

  private async performSessionRefresh():
    Promise<boolean> {
    const response =
      await this.fetchResponse(
        "POST",
        AUTH_REFRESH_PATH,
        {
          body: {},
        },
      );

    if (
      response.status === 401
    ) {
      await response.body?.cancel();
      return false;
    }

    if (!response.ok) {
      const payload =
        await parseJsonResponse(
          response,
        );

      throw apiErrorFromResponseBody(
        payload,
        response.status,
      );
    }

    return true;
  }

  private notifySessionExpired(): void {
    if (
      typeof window !== "undefined"
    ) {
      window.dispatchEvent(
        new Event(
          AUTH_SESSION_EXPIRED_EVENT,
        ),
      );
    }
  }
}

/**
 * Singleton client for normal application requests.
 */
export const apiClient =
  new ApiClient();

function shouldAttemptSessionRefresh(
  path: string,
): boolean {
  const pathname =
    path.split("?")[0]?.toLowerCase() ??
    "";

  if (
    !pathname.startsWith("/api/v1/") ||
    pathname.startsWith("/api/v1/public/")
  ) {
    return false;
  }

  return ![
    "/api/v1/auth/login",
    "/api/v1/auth/staff-pin/login",
    "/api/v1/auth/logout",
    AUTH_REFRESH_PATH,
  ].includes(pathname);
}

/**
 * Serializes a path and optional query parameters.
 */
export function buildRequestUrl(
  path: string,
  query?: ApiQuery,
): string {
  const base = apiUrl(path);

  if (!query) {
    return base;
  }

  const parameters =
    new URLSearchParams();

  for (
    const [key, value]
    of Object.entries(query)
  ) {
    if (
      value === undefined ||
      value === null
    ) {
      continue;
    }

    parameters.set(
      key,
      String(value),
    );
  }

  const encoded =
    parameters.toString();

  if (!encoded) {
    return base;
  }

  return `${base}?${encoded}`;
}

/**
 * Extracts a standard API envelope while preserving generic return types.
 *
 * Primarily useful for tests or specialized callers.
 */
export function unwrapApiResponse<T>(
  response: ApiResponse<T>,
): T {
  return response.data;
}

/**
 * Extracts both data and metadata.
 */
export function unwrapApiResponseWithMeta<
  T,
  M,
>(
  response: ApiResponseWithMeta<T, M>,
): {
  data: T;
  meta: M;
} {
  return {
    data: response.data,
    meta: response.meta,
  };
}

async function parseJsonResponse(
  response: Response,
): Promise<unknown> {
  const contentType =
    response.headers.get(
      "Content-Type",
    ) ?? "";

  const text =
    await response.text();

  if (!text.trim()) {
    if (response.ok) {
      throw new InvalidApiResponseError(
        response.status,
        "response body is empty",
      );
    }

    // An empty error response can still be mapped through HTTP status.
    return null;
  }

  const looksLikeJson =
    contentType
      .toLowerCase()
      .includes(
        "application/json",
      );

  if (!looksLikeJson) {
    if (response.ok) {
      throw new InvalidApiResponseError(
        response.status,
        "expected JSON response",
      );
    }

    // Do not expose an arbitrary HTML/text reverse-proxy error body to the
    // normal application error UI.
    return null;
  }

  try {
    return JSON.parse(text);
  } catch (error) {
    throw new InvalidApiResponseError(
      response.status,
      error,
    );
  }
}

function isNativeBody(
  value: unknown,
): value is BodyInit {
  if (
    typeof FormData !== "undefined" &&
    value instanceof FormData
  ) {
    return true;
  }

  if (
    typeof URLSearchParams !==
      "undefined" &&
    value instanceof URLSearchParams
  ) {
    return true;
  }

  if (
    typeof Blob !== "undefined" &&
    value instanceof Blob
  ) {
    return true;
  }

  if (
    typeof ArrayBuffer !==
      "undefined" &&
    value instanceof ArrayBuffer
  ) {
    return true;
  }

  if (
    typeof ReadableStream !==
      "undefined" &&
    value instanceof ReadableStream
  ) {
    return true;
  }

  return typeof value === "string";
}

function isAbortError(
  error: unknown,
): boolean {
  if (
    typeof DOMException !==
      "undefined" &&
    error instanceof DOMException
  ) {
    return error.name ===
      "AbortError";
  }

  return (
    error instanceof Error &&
    error.name === "AbortError"
  );
}

/**
 * Asserts that an unknown error is an ApiError.
 *
 * Useful for boundaries that deliberately need the full API failure object.
 */
export function asApiError(
  error: unknown,
): ApiError {
  if (error instanceof ApiError) {
    return error;
  }

  return new ApiError({
    message:
      error instanceof Error
        ? error.message
        : "An unexpected error occurred.",

    code: "INTERNAL",

    status: null,

    cause: error,
  });
}
