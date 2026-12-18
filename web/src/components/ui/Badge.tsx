import type {
  HTMLAttributes,
  ReactNode,
} from "react";

export type BadgeVariant =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger"
  | "purple";

export type BadgeSize =
  | "sm"
  | "md";

export interface BadgeProps
  extends HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant;

  size?: BadgeSize;

  /**
   * Optional visual displayed before the badge label.
   *
   * This can be used for a status dot or future icon.
   */
  leading?: ReactNode;

  /**
   * Displays a small status dot before the label.
   */
  dot?: boolean;
}

export function Badge({
  variant = "neutral",
  size = "md",
  leading,
  dot = false,
  className,
  children,
  ...rest
}: BadgeProps) {
  const classes = [
    "badge",
    `badge--${variant}`,
    `badge--${size}`,
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <span
      {...rest}
      className={classes}
    >
      {dot ? (
        <span
          className="badge__dot"
          aria-hidden="true"
        />
      ) : null}

      {leading ? (
        <span
          className="badge__leading"
          aria-hidden="true"
        >
          {leading}
        </span>
      ) : null}

      <span className="badge__label">
        {children}
      </span>
    </span>
  );
}

/**
 * Common status values across the Gold Crown International Hotel domains.
 *
 * Individual feature packages remain responsible for the authoritative
 * business-state union. This helper only decides presentation.
 */
export function badgeVariantForStatus(
  status:
    | string
    | null
    | undefined,
): BadgeVariant {
  const normalized =
    normalizeStatus(status);

  switch (normalized) {
    // ---------------------------------------------------------------------
    // Positive / completed states
    // ---------------------------------------------------------------------

    case "AVAILABLE":
    case "CONFIRMED":
    case "COMPLETED":
    case "RESOLVED":
    case "PAID":
    case "SUCCEEDED":
    case "SENT":
    case "ACTIVE":
    case "READY":
      return "success";

    // ---------------------------------------------------------------------
    // Active / informational states
    // ---------------------------------------------------------------------

    case "OCCUPIED":
    case "CHECKED_IN":
    case "IN_HOUSE":
    case "PROCESSING":
    case "IN_PROGRESS":
      return "info";

    // ---------------------------------------------------------------------
    // Waiting / attention states
    // ---------------------------------------------------------------------

    case "PENDING":
    case "SCHEDULED":
    case "PARTIALLY_PAID":
    case "RETRYING":
      return "warning";

    // ---------------------------------------------------------------------
    // Failure / destructive states
    // ---------------------------------------------------------------------

    case "FAILED":
    case "CANCELLED":
    case "VOID":
    case "OVERDUE":
    case "OUT_OF_SERVICE":
    case "OUT_OF_ORDER":
    case "DECLINED":
      return "danger";

    // ---------------------------------------------------------------------
    // Specialized states
    // ---------------------------------------------------------------------

    case "REFUNDED":
    case "PARTIALLY_REFUNDED":
      return "purple";

    default:
      return "neutral";
  }
}

/**
 * Produces a human-readable label from enum-like backend values.
 *
 * Examples:
 *
 *   IN_PROGRESS -> In progress
 *   OUT_OF_SERVICE -> Out of service
 */
export function statusLabel(
  status:
    | string
    | null
    | undefined,
): string {
  const normalized =
    normalizeStatus(status);

  if (!normalized) {
    return "Unknown";
  }

  return normalized
    .split("_")
    .filter(Boolean)
    .map(
      (word, index) => {
        const lower =
          word.toLowerCase();

        if (index === 0) {
          return (
            lower.charAt(0).toUpperCase() +
            lower.slice(1)
          );
        }

        return lower;
      },
    )
    .join(" ");
}

/**
 * Convenience component for enum-style backend statuses.
 */
export interface StatusBadgeProps
  extends Omit<
    BadgeProps,
    "variant" | "children"
  > {
  status:
    | string
    | null
    | undefined;

  label?: ReactNode;
}

export function StatusBadge({
  status,
  label,
  ...rest
}: StatusBadgeProps) {
  return (
    <Badge
      {...rest}
      variant={
        badgeVariantForStatus(
          status,
        )
      }
      dot
    >
      {label ??
        statusLabel(status)}
    </Badge>
  );
}

function normalizeStatus(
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
