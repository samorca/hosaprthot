import type {
  ReactNode,
} from "react";

import { Link } from "react-router-dom";
import {
  appConfig,
} from "@/app/config";

import {
  PropertySelector,
} from "@/components/layout/PropertySelector";

import {
  authUserDisplayName,
  authUserInitials,
  propertyHasPermission,
  userHasPermission,
} from "@/features/auth/types";

import {
  useAuth,
} from "@/hooks/useAuth";
import { useProperty } from "@/hooks/useProperty";

export interface HeaderProps {
  sidebarCollapsed: boolean;

  onToggleSidebar: () => void;

  onOpenMobileNavigation: () => void;

  /**
   * Optional account-area override.
   */
  account?: ReactNode;

  /**
   * Optional notification control.
   */
  notifications?: ReactNode;
}

export function Header({
  sidebarCollapsed,
  onToggleSidebar,
  onOpenMobileNavigation,
  account,
  notifications,
}: HeaderProps) {
  const { user } = useAuth();
  const { selectedPropertyId } = useProperty();
  const canViewNotifications = propertyHasPermission(user, selectedPropertyId, "notifications.read") ||
    userHasPermission(user, "notifications.read");
  return (
    <header className="app-header">
      <div className="app-header__left">
        <button
          type="button"
          className="app-header__menu-button app-header__menu-button--mobile"
          onClick={
            onOpenMobileNavigation
          }
          aria-label="Open navigation"
          aria-haspopup="true"
        >
          <MenuIcon />
        </button>

        <button
          type="button"
          className="app-header__menu-button app-header__menu-button--desktop"
          onClick={
            onToggleSidebar
          }
          aria-label={
            sidebarCollapsed
              ? "Expand navigation"
              : "Collapse navigation"
          }
          aria-expanded={
            !sidebarCollapsed
          }
        >
          <SidebarIcon
            collapsed={
              sidebarCollapsed
            }
          />
        </button>

        <PropertySelector />
      </div>

      <div className="app-header__right">
        {notifications ? (
          <div className="app-header__notifications">
            {notifications}
          </div>
        ) : canViewNotifications ? (
          <Link
            to="/notifications"
            className="app-header__icon-button"
            aria-label="Notifications"
          >
            <NotificationIcon />
          </Link>
        ) : null}

        {account ? (
          <div className="app-header__account">
            {account}
          </div>
        ) : (
          <DefaultAccount />
        )}
      </div>
    </header>
  );
}

function DefaultAccount() {
  const {
    user,
  } = useAuth();

  const name =
    authUserDisplayName(
      user,
    ) ||
    appConfig.name;

  const initials =
    authUserInitials(
      user,
    ) ||
    "GC";

  return (
    <div className="app-header__account app-header__account--placeholder">
      <div
        className="app-header__avatar"
        aria-hidden="true"
      >
        {initials}
      </div>

      <div className="app-header__account-copy">
        <span className="app-header__account-name">
          {name}
        </span>

        <span className="app-header__account-meta">
          {user?.email ??
            appConfig.environment}
        </span>
      </div>
    </div>
  );
}

function MenuIcon() {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 20 20"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M3 5H17M3 10H17M3 15H17"
        stroke="currentColor"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
    </svg>
  );
}

interface SidebarIconProps {
  collapsed: boolean;
}

function SidebarIcon({
  collapsed,
}: SidebarIconProps) {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 20 20"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <rect
        x="2.75"
        y="3"
        width="14.5"
        height="14"
        rx="2"
        stroke="currentColor"
        strokeWidth="1.5"
      />

      <path
        d="M7 3V17"
        stroke="currentColor"
        strokeWidth="1.5"
      />

      <path
        d={
          collapsed
            ? "M10 10H14M12.5 7.5L15 10L12.5 12.5"
            : "M14 10H10M11.5 7.5L9 10L11.5 12.5"
        }
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

function NotificationIcon() {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 20 20"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M6.5 8.25C6.5 6.317 8.067 4.75 10 4.75C11.933 4.75 13.5 6.317 13.5 8.25V10.25C13.5 11.298 13.917 12.303 14.658 13.044L15.25 13.636H4.75L5.342 13.044C6.083 12.303 6.5 11.298 6.5 10.25V8.25Z"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinejoin="round"
      />

      <path
        d="M8.5 15.5C8.781 16.092 9.334 16.5 10 16.5C10.666 16.5 11.219 16.092 11.5 15.5"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
      />

      <path
        d="M10 3.5V4.75"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
      />
    </svg>
  );
}
