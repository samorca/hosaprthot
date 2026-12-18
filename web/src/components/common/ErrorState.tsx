import type {
  ReactNode,
} from "react";

import {
  apiErrorRequestId,
  normalizeApiError,
} from "@/api/errors";

export interface ErrorStateProps {
  /**
   * Error returned by the API client, useAsync, or another application
   * boundary.
   */
  error?: unknown;

  /**
   * Optional heading override.
   */
  title?: string;

  /**
   * Optional safe message override.
   *
   * When omitted, the public ApiError message is displayed.
   */
  message?: ReactNode;

  /**
   * Optional retry callback.
   */
  onRetry?: () =>
    void | Promise<unknown>;

  retryLabel?: string;

  /**
   * Optional secondary action.
   */
  secondaryAction?: ReactNode;

  /**
   * Hide the request/reference ID when the surrounding UI already displays
   * it elsewhere.
   */
  showRequestId?: boolean;

  className?: string;
}

export function ErrorState({
  error,
  title,
  message,
  onRetry,
  retryLabel = "Try again",
  secondaryAction,
  showRequestId = true,
  className,
}: ErrorStateProps) {
  const normalized =
    normalizeApiError(error);

  const resolvedTitle =
    title ??
    titleForError(normalized);

  const resolvedMessage =
    message ??
    normalized.message;

  const requestId =
    showRequestId
      ? apiErrorRequestId(
          normalized,
        )
      : undefined;

  const classes = [
    "error-state",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <section
      className={classes}
      role="alert"
      aria-live="assertive"
    >
      <div
        className="error-state__icon"
        aria-hidden="true"
      >
        !
      </div>

      <div className="error-state__content">
        <h2 className="error-state__title">
          {resolvedTitle}
        </h2>

        <div className="error-state__message">
          {resolvedMessage}
        </div>

        {requestId ? (
          <p className="error-state__reference">
            <span>
              Reference:
            </span>{" "}

            <code>
              {requestId}
            </code>
          </p>
        ) : null}

        {onRetry ||
        secondaryAction ? (
          <div className="error-state__actions">
            {onRetry ? (
              <button
                type="button"
                className="error-state__retry"
                onClick={() => {
                  void onRetry();
                }}
              >
                {retryLabel}
              </button>
            ) : null}

            {secondaryAction}
          </div>
        ) : null}
      </div>
    </section>
  );
}

function titleForError(
  error: ReturnType<
    typeof normalizeApiError
  >,
): string {
  if (error.isUnauthenticated) {
    return "Sign in required";
  }

  if (error.isForbidden) {
    return "Access denied";
  }

  if (error.isNotFound) {
    return "Not found";
  }

  if (error.isValidation) {
    return "Check the information";
  }

  if (error.isConflict) {
    return "Unable to complete the change";
  }

  if (error.isRateLimited) {
    return "Too many requests";
  }

  if (error.isUnavailable) {
    return "Service temporarily unavailable";
  }

  return "Something went wrong";
}
