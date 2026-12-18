import type {
  ReactNode,
} from "react";

import {
  Card,
  type CardVariant,
} from "@/components/ui/Card";

export type StatCardTone =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger";

export type StatTrend =
  | "up"
  | "down"
  | "flat";

export interface StatCardProps {
  /**
   * Metric label.
   *
   * Examples:
   *
   *   Occupancy
   *   Arrivals today
   *   Outstanding balance
   */
  label: ReactNode;

  /**
   * Primary metric value.
   *
   * Keep formatting outside the component when business-specific formatting
   * is required:
   *
   *   formatMoney(...)
   *   82%
   *   14
   */
  value: ReactNode;

  /**
   * Optional supporting description.
   */
  description?: ReactNode;

  /**
   * Optional icon or compact visual.
   */
  icon?: ReactNode;

  /**
   * Optional trend direction.
   */
  trend?: StatTrend;

  /**
   * Human-readable trend value.
   *
   * Examples:
   *
   *   4.2%
   *   +8 bookings
   *   R 12,500
   */
  trendValue?: ReactNode;

  /**
   * Context for the trend.
   *
   * Examples:
   *
   *   vs previous 7 days
   *   from yesterday
   */
  trendLabel?: ReactNode;

  tone?: StatCardTone;

  cardVariant?: CardVariant;

  /**
   * Optional action/link rendered in the card.
   */
  action?: ReactNode;

  className?: string;
}

export function StatCard({
  label,
  value,
  description,
  icon,
  trend,
  trendValue,
  trendLabel,
  tone = "neutral",
  cardVariant = "default",
  action,
  className,
}: StatCardProps) {
  const classes = [
    "stat-card",
    `stat-card--${tone}`,
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <Card
      variant={cardVariant}
      className={classes}
    >
      <div className="stat-card__header">
        <div className="stat-card__label">
          {label}
        </div>

        {icon ? (
          <div
            className="stat-card__icon"
            aria-hidden="true"
          >
            {icon}
          </div>
        ) : null}
      </div>

      <div className="stat-card__value">
        {value}
      </div>

      {description ? (
        <div className="stat-card__description">
          {description}
        </div>
      ) : null}

      {trend ||
      trendValue ||
      trendLabel ? (
        <div className="stat-card__trend">
          {trend ? (
            <>
              <span
                className={[
                  "stat-card__trend-indicator",
                  `stat-card__trend-indicator--${trend}`,
                ].join(" ")}
                aria-hidden="true"
              >
                {trendSymbol(trend)}
              </span>

              <span className="sr-only">
                {trendAccessibleLabel(
                  trend,
                )}
              </span>
            </>
          ) : null}

          {trendValue ? (
            <span className="stat-card__trend-value">
              {trendValue}
            </span>
          ) : null}

          {trendLabel ? (
            <span className="stat-card__trend-label">
              {trendLabel}
            </span>
          ) : null}
        </div>
      ) : null}

      {action ? (
        <div className="stat-card__action">
          {action}
        </div>
      ) : null}
    </Card>
  );
}

function trendSymbol(
  trend: StatTrend,
): string {
  switch (trend) {
    case "up":
      return "↑";

    case "down":
      return "↓";

    case "flat":
      return "→";
  }
}

function trendAccessibleLabel(
  trend: StatTrend,
): string {
  switch (trend) {
    case "up":
      return "Increased";

    case "down":
      return "Decreased";

    case "flat":
      return "No significant change";
  }
}
