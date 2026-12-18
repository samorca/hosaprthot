import type {
  ReactNode,
} from "react";

export interface PageBreadcrumb {
  label: string;

  href?: string;

  onClick?: () => void;
}

export interface PageHeaderProps {
  /**
   * Primary page heading.
   *
   * Examples:
   *
   *   Reservations
   *   Rooms
   *   Financial reporting
   */
  title: ReactNode;

  /**
   * Optional supporting description.
   */
  description?: ReactNode;

  /**
   * Optional breadcrumb path.
   */
  breadcrumbs?: readonly PageBreadcrumb[];

  /**
   * Optional context displayed near the title.
   *
   * Useful for property name, status badge, report period, etc.
   */
  context?: ReactNode;

  /**
   * Main page-level actions.
   *
   * Examples:
   *
   *   New reservation
   *   Add room
   *   Export report
   */
  actions?: ReactNode;

  /**
   * Optional content underneath the normal heading area.
   *
   * Useful for filters, tabs, or date-period controls.
   */
  children?: ReactNode;

  compact?: boolean;

  className?: string;
}

export function PageHeader({
  title,
  description,
  breadcrumbs,
  context,
  actions,
  children,
  compact = false,
  className,
}: PageHeaderProps) {
  const classes = [
    "page-header",

    compact
      ? "page-header--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <header className={classes}>
      {breadcrumbs &&
      breadcrumbs.length > 0 ? (
        <Breadcrumbs
          items={breadcrumbs}
        />
      ) : null}

      <div className="page-header__main">
        <div className="page-header__content">
          <div className="page-header__title-row">
            <h1 className="page-header__title">
              {title}
            </h1>

            {context ? (
              <div className="page-header__context">
                {context}
              </div>
            ) : null}
          </div>

          {description ? (
            <div className="page-header__description">
              {description}
            </div>
          ) : null}
        </div>

        {actions ? (
          <div className="page-header__actions">
            {actions}
          </div>
        ) : null}
      </div>

      {children ? (
        <div className="page-header__toolbar">
          {children}
        </div>
      ) : null}
    </header>
  );
}

interface BreadcrumbsProps {
  items: readonly PageBreadcrumb[];
}

function Breadcrumbs({
  items,
}: BreadcrumbsProps) {
  return (
    <nav
      className="breadcrumbs"
      aria-label="Breadcrumb"
    >
      <ol className="breadcrumbs__list">
        {items.map(
          (
            item,
            index,
          ) => {
            const isCurrent =
              index ===
              items.length - 1;

            return (
              <li
                key={`${item.label}-${index}`}
                className="breadcrumbs__item"
              >
                {index > 0 ? (
                  <span
                    className="breadcrumbs__separator"
                    aria-hidden="true"
                  >
                    /
                  </span>
                ) : null}

                {isCurrent ? (
                  <span
                    className="breadcrumbs__current"
                    aria-current="page"
                  >
                    {item.label}
                  </span>
                ) : (
                  <BreadcrumbLink
                    item={item}
                  />
                )}
              </li>
            );
          },
        )}
      </ol>
    </nav>
  );
}

interface BreadcrumbLinkProps {
  item: PageBreadcrumb;
}

function BreadcrumbLink({
  item,
}: BreadcrumbLinkProps) {
  if (item.onClick) {
    return (
      <button
        type="button"
        className="breadcrumbs__link breadcrumbs__link--button"
        onClick={
          item.onClick
        }
      >
        {item.label}
      </button>
    );
  }

  if (item.href) {
    return (
      <a
        className="breadcrumbs__link"
        href={item.href}
      >
        {item.label}
      </a>
    );
  }

  return (
    <span className="breadcrumbs__label">
      {item.label}
    </span>
  );
}
