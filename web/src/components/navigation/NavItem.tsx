import type {
  ReactNode,
} from "react";

import {
  NavLink,
} from "react-router-dom";

export interface NavItemProps {
  to: string;

  label: string;

  icon?: ReactNode;

  /**
   * Optional supporting badge.
   *
   * Examples:
   *
   *   housekeeping tasks requiring attention
   *   failed notifications
   */
  badge?: ReactNode;

  /**
   * When true, only an exact route match activates this item.
   */
  end?: boolean;

  /**
   * Hides the visible text while keeping an accessible label.
   *
   * Used by the collapsed desktop sidebar.
   */
  collapsed?: boolean;

  disabled?: boolean;

  onNavigate?: () => void;

  className?: string;
}

export function NavItem({
  to,
  label,
  icon,
  badge,
  end = false,
  collapsed = false,
  disabled = false,
  onNavigate,
  className,
}: NavItemProps) {
  const baseClasses = [
    "nav-item",

    collapsed
      ? "nav-item--collapsed"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  if (disabled) {
    return (
      <div
        className={[
          baseClasses,
          "nav-item--disabled",
        ]
          .filter(Boolean)
          .join(" ")}
        aria-disabled="true"
        title={
          collapsed
            ? label
            : undefined
        }
      >
        <NavItemContent
          label={label}
          icon={icon}
          badge={badge}
          collapsed={collapsed}
        />
      </div>
    );
  }

  return (
    <NavLink
      to={to}
      end={end}
      title={
        collapsed
          ? label
          : undefined
      }
      aria-label={
        collapsed
          ? label
          : undefined
      }
      onClick={() => {
        onNavigate?.();
      }}
      className={({
        isActive,
        isPending,
      }) =>
        [
          baseClasses,

          isActive
            ? "nav-item--active"
            : "",

          isPending
            ? "nav-item--pending"
            : "",
        ]
          .filter(Boolean)
          .join(" ")
      }
    >
      <NavItemContent
        label={label}
        icon={icon}
        badge={badge}
        collapsed={collapsed}
      />
    </NavLink>
  );
}

interface NavItemContentProps {
  label: string;

  icon?: ReactNode;

  badge?: ReactNode;

  collapsed: boolean;
}

function NavItemContent({
  label,
  icon,
  badge,
  collapsed,
}: NavItemContentProps) {
  return (
    <>
      {icon ? (
        <span
          className="nav-item__icon"
          aria-hidden="true"
        >
          {icon}
        </span>
      ) : null}

      {!collapsed ? (
        <span className="nav-item__label">
          {label}
        </span>
      ) : (
        <span className="sr-only">
          {label}
        </span>
      )}

      {badge ? (
        <span className="nav-item__badge">
          {badge}
        </span>
      ) : null}
    </>
  );
}
