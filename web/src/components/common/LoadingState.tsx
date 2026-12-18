import type {
  CSSProperties,
  ReactNode,
} from "react";

export interface LoadingStateProps {
  /**
   * Human-readable loading message.
   */
  message?: string;

  /**
   * Optional supporting content displayed under the message.
   */
  description?: ReactNode;

  /**
   * Use the full available content area.
   */
  fullHeight?: boolean;

  className?: string;
}

export function LoadingState({
  message = "Loading…",
  description,
  fullHeight = false,
  className,
}: LoadingStateProps) {
  const classes = [
    "loading-state",
    fullHeight
      ? "loading-state--full-height"
      : "",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      className={classes}
      role="status"
      aria-live="polite"
      aria-busy="true"
      style={
        fullHeight
          ? fullHeightStyle
          : undefined
      }
    >
      <span
        className="loading-state__spinner"
        aria-hidden="true"
        style={spinnerStyle}
      />

      <div className="loading-state__content">
        <p className="loading-state__message">
          {message}
        </p>

        {description ? (
          <div className="loading-state__description">
            {description}
          </div>
        ) : null}
      </div>

      <span className="sr-only">
        Please wait while Gold Crown Intl loads this information.
      </span>
    </div>
  );
}

const fullHeightStyle:
  CSSProperties = {
    minHeight: "14rem",
  };

/**
 * Minimal structural fallback so the loading indicator remains visible before
 * the main design-system stylesheet is fully developed.
 *
 * Styling such as brand colors, animation, spacing, and reduced-motion
 * behavior will primarily live in global.css.
 */
const spinnerStyle:
  CSSProperties = {
    width: "1.25rem",
    height: "1.25rem",
    border: "2px solid currentColor",
    borderRightColor: "transparent",
    borderRadius: "9999px",
  };
