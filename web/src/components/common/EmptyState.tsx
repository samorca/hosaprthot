import type {
  ReactNode,
} from "react";

export interface EmptyStateProps {
  /**
   * Main empty-state heading.
   */
  title: string;

  /**
   * Explanation of why the area is empty or what the user can do next.
   */
  description?: ReactNode;

  /**
   * Optional visual shown above the heading.
   *
   * This can later receive an icon from the Gold Crown International Hotel design system.
   */
  icon?: ReactNode;

  /**
   * Primary action such as:
   *
   *   Add room
   *   Create reservation
   *   Add guest
   */
  action?: ReactNode;

  /**
   * Optional secondary action or supporting link.
   */
  secondaryAction?: ReactNode;

  /**
   * Smaller presentation for empty table sections or cards.
   */
  compact?: boolean;

  className?: string;
}

export function EmptyState({
  title,
  description,
  icon,
  action,
  secondaryAction,
  compact = false,
  className,
}: EmptyStateProps) {
  const classes = [
    "empty-state",

    compact
      ? "empty-state--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <section
      className={classes}
      aria-labelledby={undefined}
    >
      {icon ? (
        <div
          className="empty-state__icon"
          aria-hidden="true"
        >
          {icon}
        </div>
      ) : null}

      <div className="empty-state__content">
        <h2 className="empty-state__title">
          {title}
        </h2>

        {description ? (
          <div className="empty-state__description">
            {description}
          </div>
        ) : null}

        {action ||
        secondaryAction ? (
          <div className="empty-state__actions">
            {action}

            {secondaryAction}
          </div>
        ) : null}
      </div>
    </section>
  );
}
