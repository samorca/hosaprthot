import {
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";

import {
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

export type AsyncStatus =
  | "idle"
  | "loading"
  | "success"
  | "error";

export interface AsyncState<T> {
  status: AsyncStatus;

  data: T | null;

  error: ApiError | null;

  isIdle: boolean;

  isLoading: boolean;

  isSuccess: boolean;

  isError: boolean;
}

export interface UseAsyncOptions<T> {
  /**
   * Execute automatically when the hook mounts.
   */
  immediate?: boolean;

  /**
   * Optional initial value.
   */
  initialData?: T | null;

  /**
   * Retain the previous successful value while a new execution is loading.
   */
  keepPreviousData?: boolean;

  /**
   * Called after a successful execution.
   */
  onSuccess?: (
    data: T,
  ) => void;

  /**
   * Called after a failed execution.
   */
  onError?: (
    error: ApiError,
  ) => void;
}

export interface UseAsyncResult<
  T,
  TArgs extends readonly unknown[],
> extends AsyncState<T> {
  execute: (
    ...args: TArgs
  ) => Promise<T | null>;

  retry: () => Promise<T | null>;

  reset: () => void;

  cancel: () => void;
}

/**
 * Async operation signature used by useAsync.
 *
 * The AbortSignal should be passed to the shared API client so requests can
 * be cancelled when:
 *
 *   - the component unmounts
 *   - the user starts another request
 *   - cancel() is called explicitly
 */
export type AsyncOperation<
  T,
  TArgs extends readonly unknown[],
> = (
  signal: AbortSignal,
  ...args: TArgs
) => Promise<T>;

/**
 * Reusable async state for Gold Crown International Hotel screens.
 *
 * The hook deliberately does not depend on a global state/query library yet.
 * It covers simple component-level requests while keeping cancellation and
 * stale-result protection consistent.
 */
export function useAsync<
  T,
  TArgs extends readonly unknown[] = readonly [],
>(
  operation: AsyncOperation<
    T,
    TArgs
  >,
  options: UseAsyncOptions<T> = {},
): UseAsyncResult<T, TArgs> {
  const {
    immediate = false,
    initialData = null,
    keepPreviousData = false,
    onSuccess,
    onError,
  } = options;

  const [status, setStatus] =
    useState<AsyncStatus>(
      "idle",
    );

  const [data, setData] =
    useState<T | null>(
      initialData,
    );

  const [error, setError] =
    useState<ApiError | null>(
      null,
    );

  const mountedRef =
    useRef(true);

  const requestIdRef =
    useRef(0);

  const controllerRef =
    useRef<
      AbortController | null
    >(null);

  const lastArgumentsRef =
    useRef<TArgs | null>(
      null,
    );

  const operationRef =
    useRef(operation);

  const onSuccessRef =
    useRef(onSuccess);

  const onErrorRef =
    useRef(onError);

  useEffect(() => {
    operationRef.current =
      operation;
  }, [operation]);

  useEffect(() => {
    onSuccessRef.current =
      onSuccess;
  }, [onSuccess]);

  useEffect(() => {
    onErrorRef.current =
      onError;
  }, [onError]);

  const cancel =
    useCallback(() => {
      controllerRef.current
        ?.abort();

      controllerRef.current =
        null;
    }, []);

  const execute =
    useCallback(
      async (
        ...args: TArgs
      ): Promise<T | null> => {
        // Cancel the previous execution. This prevents older requests from
        // unnecessarily continuing when a newer request supersedes them.
        controllerRef.current
          ?.abort();

        const controller =
          new AbortController();

        controllerRef.current =
          controller;

        const requestId =
          requestIdRef.current + 1;

        requestIdRef.current =
          requestId;

        lastArgumentsRef.current =
          args;

        if (mountedRef.current) {
          setStatus("loading");
          setError(null);

          if (!keepPreviousData) {
            setData(null);
          }
        }

        try {
          const result =
            await operationRef.current(
              controller.signal,
              ...args,
            );

          // Ignore results from an older request that finished after a newer
          // execution began.
          if (
            !mountedRef.current ||
            requestId !==
              requestIdRef.current
          ) {
            return null;
          }

          controllerRef.current =
            null;

          setData(result);
          setError(null);
          setStatus("success");

          onSuccessRef.current?.(
            result,
          );

          return result;
        } catch (caught) {
          // A request superseded by a newer request should not turn the UI
          // into an error state.
          if (
            requestId !==
              requestIdRef.current
          ) {
            return null;
          }

          controllerRef.current =
            null;

          if (!mountedRef.current) {
            return null;
          }

          const normalized =
            normalizeApiError(
              caught,
            );

          if (
            normalized.name ===
            "RequestAbortedError"
          ) {
            setStatus("idle");
            setError(null);

            return null;
          }

          setStatus("error");
          setError(normalized);

          onErrorRef.current?.(
            normalized,
          );

          return null;
        }
      },
      [keepPreviousData],
    );

  const retry =
    useCallback(
      async (): Promise<T | null> => {
        const args =
          lastArgumentsRef.current;

        if (!args) {
          return null;
        }

        return execute(
          ...args,
        );
      },
      [execute],
    );

  const reset =
    useCallback(() => {
      cancel();

      requestIdRef.current += 1;

      lastArgumentsRef.current =
        null;

      if (!mountedRef.current) {
        return;
      }

      setStatus("idle");
      setData(initialData);
      setError(null);
    }, [
      cancel,
      initialData,
    ]);

  useEffect(() => {
    mountedRef.current = true;

    return () => {
      mountedRef.current = false;

      controllerRef.current
        ?.abort();

      controllerRef.current =
        null;
    };
  }, []);

  useEffect(() => {
    if (!immediate) {
      return;
    }

    // Automatic execution only makes sense without required caller arguments.
    // For parameterized operations, call execute(...) from the owning
    // component/effect.
    void execute(
      ...([] as unknown as TArgs),
    );
  }, [
    immediate,
    execute,
  ]);

  return {
    status,

    data,

    error,

    isIdle:
      status === "idle",

    isLoading:
      status === "loading",

    isSuccess:
      status === "success",

    isError:
      status === "error",

    execute,

    retry,

    reset,

    cancel,
  };
}
