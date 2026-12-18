import {
  forwardRef,
  type HTMLAttributes,
  type ReactNode,
} from "react";

export type CardVariant =
  | "default"
  | "subtle"
  | "outlined";

export type CardPadding =
  | "none"
  | "sm"
  | "md"
  | "lg";

export interface CardProps
  extends HTMLAttributes<HTMLDivElement> {
  variant?: CardVariant;

  padding?: CardPadding;

  /**
   * Removes clipping so menus/popovers may extend beyond the card.
   */
  allowOverflow?: boolean;
}

export const Card =
  forwardRef<
    HTMLDivElement,
    CardProps
  >(function Card(
    {
      variant = "default",
      padding = "md",
      allowOverflow = false,
      className,
      children,
      ...rest
    },
    ref,
  ) {
    const classes = [
      "card",
      `card--${variant}`,
      `card--padding-${padding}`,

      allowOverflow
        ? "card--allow-overflow"
        : "",

      className ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    return (
      <div
        {...rest}
        ref={ref}
        className={classes}
      >
        {children}
      </div>
    );
  });

export interface CardHeaderProps
  extends Omit<
    HTMLAttributes<HTMLDivElement>,
    "title"
  > {
  /**
   * Main card heading.
   */
  title?: ReactNode;

  /**
   * Supporting information underneath the heading.
   */
  description?: ReactNode;

  /**
   * Controls rendered on the right side.
   *
   * Examples:
   *
   *   View all
   *   Edit
   *   date selector
   */
  action?: ReactNode;
}

export function CardHeader({
  title,
  description,
  action,
  className,
  children,
  ...rest
}: CardHeaderProps) {
  const classes = [
    "card__header",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      {...rest}
      className={classes}
    >
      <div className="card__header-content">
        {title ? (
          <h2 className="card__title">
            {title}
          </h2>
        ) : null}

        {description ? (
          <div className="card__description">
            {description}
          </div>
        ) : null}

        {children}
      </div>

      {action ? (
        <div className="card__header-action">
          {action}
        </div>
      ) : null}
    </div>
  );
}

export interface CardBodyProps
  extends HTMLAttributes<HTMLDivElement> {}

export function CardBody({
  className,
  children,
  ...rest
}: CardBodyProps) {
  const classes = [
    "card__body",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      {...rest}
      className={classes}
    >
      {children}
    </div>
  );
}

export interface CardFooterProps
  extends HTMLAttributes<HTMLDivElement> {}

export function CardFooter({
  className,
  children,
  ...rest
}: CardFooterProps) {
  const classes = [
    "card__footer",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      {...rest}
      className={classes}
    >
      {children}
    </div>
  );
}
