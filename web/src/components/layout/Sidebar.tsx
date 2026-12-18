import type {
  ReactNode,
} from "react";

import { useLocation } from "react-router-dom";
import {
  NavItem,
} from "@/components/navigation/NavItem";

import {
  appConfig,
} from "@/app/config";
import { canOpenWorkspace, visibleWorkspaceItems, workspaceFromLocation, workspaceItemPath } from "@/features/dashboard/workspaces";
import { useAuth } from "@/hooks/useAuth";
import { useProperty } from "@/hooks/useProperty";

export interface SidebarProps {
  collapsed: boolean;

  mobileOpen: boolean;

  onToggleCollapse: () => void;

  onNavigate?: () => void;
}

interface NavigationItem {
  to: string;

  label: string;

  icon: ReactNode;

  end?: boolean;

  permission: string;
}

interface NavigationGroup {
  label: string;

  items: readonly NavigationItem[];
}

const navigationGroups:
  readonly NavigationGroup[] = [
    {
      label: "Overview",

      items: [
        {
          to: "/dashboard",
          label: "Dashboard",
          icon: <DashboardIcon />,
          permission: "dashboard.read",
        },
      ],
    },

    {
      label: "Front desk",

      items: [
        {
          to: "/reservations",
          label: "Reservations",
          icon: <ReservationsIcon />,
          permission: "reservation.read",
        },

        {
          to: "/guests",
          label: "Guests",
          icon: <GuestsIcon />,
          permission: "guest.read",
        },

        {
          to: "/stays",
          label: "Stays",
          icon: <StaysIcon />,
          permission: "reservation.read",
        },
      ],
    },

    {
      label: "Inventory",

      items: [
        {
          to: "/inventory/rooms",
          label: "Rooms",
          icon: <RoomsIcon />,
          permission: "room.read",
        },

        {
          to: "/inventory/availability",
          label: "Availability",
          icon: <AvailabilityIcon />,
          permission: "availability.read",
        },

        {
          to: "/pricing",
          label: "Pricing",
          icon: <PricingIcon />,
          permission: "rate.read",
        },
      ],
    },

    {
      label: "Operations",

      items: [
        {
          to: "/housekeeping",
          label: "Housekeeping",
          icon: <HousekeepingIcon />,
          permission: "housekeeping.read",
        },

        {
          to: "/maintenance",
          label: "Maintenance",
          icon: <MaintenanceIcon />,
          permission: "maintenance.read",
        },

        {
          to: "/notifications",
          label: "Notifications",
          icon: <NotificationsIcon />,
          permission: "notifications.read",
        },
        {
          to: "/audit",
          label: "Activity history",
          icon: <ReportingIcon />,
          permission: "audit.read",
        },
      ],
    },

    {
      label: "Finance",

      items: [
        {
          to: "/billing",
          label: "Billing",
          icon: <BillingIcon />,
          permission: "invoice.read",
        },

        {
          to: "/payments",
          label: "Payments",
          icon: <PaymentsIcon />,
          permission: "payment.read",
        },

        {
          to: "/reporting",
          label: "Reporting",
          icon: <ReportingIcon />,
          permission: "report.read",
        },
      ],
    },

    {
      label: "Administration",

      items: [
        {
          to: "/properties",
          label: "Properties",
          icon: <PropertiesIcon />,
          permission: "property.read",
        },

        {
          to: "/organizations",
          label: "Organizations",
          icon: <OrganizationsIcon />,
          permission: "organization.read",
        },
        {
          to: "/website-photos",
          label: "Website photos",
          icon: <PropertiesIcon />,
          permission: "website.images.manage",
        },

        {
          to: "/users",
          label: "Users",
          icon: <UsersIcon />,
          permission: "staff.read",
        },
      ],
    },
  ];

export function Sidebar({
  collapsed,
  mobileOpen,
  onToggleCollapse,
  onNavigate,
}: SidebarProps) {
  const { user } = useAuth();
  const { selectedProperty } = useProperty();
  const location = useLocation();
  const workspace = workspaceFromLocation(location.pathname, location.search);
  const currentWorkspace = workspace && canOpenWorkspace(user, selectedProperty, workspace) ? workspace : undefined;
  const visibleGroups: NavigationGroup[] = [
    { label: "Navigation", items: [{
      to: "/dashboard", label: "Central Hub", icon: <DashboardIcon />, permission: "",
    }] },
    ...(currentWorkspace ? [{
      label: currentWorkspace.title,
      items: [
        { to: `/workspaces/${currentWorkspace.id}`, label: "Workspace overview", icon: <DashboardIcon />, permission: "", end: true },
        ...visibleWorkspaceItems(user, selectedProperty, currentWorkspace).map((item) => ({
          to: workspaceItemPath(currentWorkspace, item),
          label: item.demo ? `${item.title} (demo)` : item.title,
          icon: navigationGroups.flatMap((group) => group.items).find((navItem) => navItem.to === item.path)?.icon ?? <DashboardIcon />,
          permission: "",
          end: true,
        })),
      ],
    }] : []),
  ];

  const classes = [
    "sidebar",

    collapsed
      ? "sidebar--collapsed"
      : "",

    mobileOpen
      ? "sidebar--mobile-open"
      : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <aside
      className={classes}
      aria-label="Primary navigation"
    >
      <div className="sidebar__header">
        <div className="sidebar__brand">
          <div
            className="sidebar__brand-mark"
            aria-hidden="true"
          >
            GC
          </div>

          {!collapsed ? (
            <div className="sidebar__brand-copy">
              <span className="sidebar__brand-name">
                Gold Crown Intl
              </span>

              <span className="sidebar__brand-subtitle">
                Management
              </span>
            </div>
          ) : (
            <span className="sr-only">
              Gold Crown Intl Hotel & Hospitality
            </span>
          )}
        </div>

        <button
          type="button"
          className="sidebar__collapse-button"
          onClick={onToggleCollapse}
          aria-label={
            collapsed
              ? "Expand navigation"
              : "Collapse navigation"
          }
          aria-expanded={!collapsed}
        >
          <CollapseIcon
            collapsed={collapsed}
          />
        </button>
      </div>

      <nav
        className="sidebar__navigation"
        aria-label="Hotel management"
      >
        {visibleGroups.map(
          (group) => (
            <NavigationSection
              key={group.label}
              group={group}
              collapsed={collapsed}
              onNavigate={onNavigate}
            />
          ),
        )}
      </nav>

      <div className="sidebar__footer">
        {!collapsed ? (
          <>
            <div className="sidebar__footer-name">
              {appConfig.name}
            </div>

            <div className="sidebar__footer-meta">
              {appConfig.version}
              {" · "}
              {appConfig.environment}
            </div>
          </>
        ) : (
          <span
            className="sidebar__version"
            title={`${appConfig.name} ${appConfig.version}`}
          >
            {shortVersion(
              appConfig.version,
            )}
          </span>
        )}
      </div>
    </aside>
  );
}

interface NavigationSectionProps {
  group: NavigationGroup;

  collapsed: boolean;

  onNavigate?: () => void;
}

function NavigationSection({
  group,
  collapsed,
  onNavigate,
}: NavigationSectionProps) {
  return (
    <section className="sidebar__section">
      {!collapsed ? (
        <h2 className="sidebar__section-title">
          {group.label}
        </h2>
      ) : (
        <div
          className="sidebar__section-divider"
          role="separator"
          aria-label={group.label}
        />
      )}

      <div className="sidebar__items">
        {group.items.map(
          (item) => (
            <NavItem
              key={item.to}
              to={item.to}
              label={item.label}
              icon={item.icon}
              end={item.end}
              collapsed={collapsed}
              onNavigate={
                onNavigate
              }
            />
          ),
        )}
      </div>
    </section>
  );
}

function shortVersion(
  version: string,
): string {
  const normalized =
    version.trim();

  if (!normalized) {
    return "dev";
  }

  if (normalized.length <= 5) {
    return normalized;
  }

  return normalized.slice(
    0,
    5,
  );
}

interface IconProps {
  collapsed?: boolean;
}

function NavigationIcon({
  children,
}: {
  children: ReactNode;
}) {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 20 20"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      {children}
    </svg>
  );
}

function DashboardIcon() {
  return (
    <NavigationIcon>
      <path
        d="M3 3.5H8.25V8.75H3V3.5ZM11.75 3.5H17V8.75H11.75V3.5ZM3 12.25H8.25V17.5H3V12.25ZM11.75 12.25H17V17.5H11.75V12.25Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function ReservationsIcon() {
  return (
    <NavigationIcon>
      <rect
        x="3"
        y="4.5"
        width="14"
        height="12"
        rx="2"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M6 2.75V6M14 2.75V6M3 8H17M6 11H9M11 11H14M6 14H9"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function GuestsIcon() {
  return (
    <NavigationIcon>
      <circle
        cx="10"
        cy="6.25"
        r="3"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M4.25 17C4.75 13.8 6.65 11.75 10 11.75C13.35 11.75 15.25 13.8 15.75 17"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function StaysIcon() {
  return (
    <NavigationIcon>
      <path
        d="M3 14.5V8.5H17V14.5M4.5 8.5V5.5H9V8.5M10.5 8.5V5.5H15.5V8.5M3 16.5V14.5H17V16.5"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function RoomsIcon() {
  return (
    <NavigationIcon>
      <path
        d="M4 17V3.5H14.5V17M14.5 7H17V17M2.5 17H17.5"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />

      <circle
        cx="11.5"
        cy="10"
        r=".75"
        fill="currentColor"
      />
    </NavigationIcon>
  );
}

function AvailabilityIcon() {
  return (
    <NavigationIcon>
      <circle
        cx="10"
        cy="10"
        r="7"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M6.75 10L9 12.25L13.5 7.75"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function PricingIcon() {
  return (
    <NavigationIcon>
      <path
        d="M4 5.5V14.5C4 15.33 4.67 16 5.5 16H14.5C15.33 16 16 15.33 16 14.5V7L12.5 3.5H5.5C4.67 3.5 4 4.17 4 5Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />

      <path
        d="M8 12.25C8.5 12.75 9.2 13 10 13C11.1 13 12 12.4 12 11.5C12 9.5 8 10.5 8 8.5C8 7.6 8.9 7 10 7C10.8 7 11.5 7.25 12 7.75M10 5.75V14.25"
        stroke="currentColor"
        strokeWidth="1.2"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function HousekeepingIcon() {
  return (
    <NavigationIcon>
      <path
        d="M5 17L8 5M8 5L9 2.75M8 5L13.5 6.5L11 17M4 12H12"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function MaintenanceIcon() {
  return (
    <NavigationIcon>
      <path
        d="M11.75 4.25C13.4 3.6 15.2 4 16.4 5.2L13 8.6L11.4 7L14.8 3.6M8.25 11.75L4 16M6 14L4 12L8.25 7.75"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function NotificationsIcon() {
  return (
    <NavigationIcon>
      <path
        d="M6.5 8.25C6.5 6.32 8.07 4.75 10 4.75C11.93 4.75 13.5 6.32 13.5 8.25V10.25C13.5 11.3 13.92 12.3 14.66 13.04L15.25 13.64H4.75L5.34 13.04C6.08 12.3 6.5 11.3 6.5 10.25V8.25Z"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M8.5 15.5C8.8 16.1 9.35 16.5 10 16.5C10.65 16.5 11.2 16.1 11.5 15.5"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function BillingIcon() {
  return (
    <NavigationIcon>
      <path
        d="M5 3.5H15V17L12.5 15.5L10 17L7.5 15.5L5 17V3.5Z"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />

      <path
        d="M7.5 7H12.5M7.5 10H12.5M7.5 13H10.5"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function PaymentsIcon() {
  return (
    <NavigationIcon>
      <rect
        x="2.75"
        y="5"
        width="14.5"
        height="10"
        rx="2"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M3 8H17M6 12H9"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function ReportingIcon() {
  return (
    <NavigationIcon>
      <path
        d="M4 16.5V11M8 16.5V7.5M12 16.5V10M16 16.5V4"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function PropertiesIcon() {
  return (
    <NavigationIcon>
      <path
        d="M3 17V8L10 3L17 8V17M7 17V11H13V17"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
    </NavigationIcon>
  );
}

function OrganizationsIcon() {
  return (
    <NavigationIcon>
      <path
        d="M3 16.75V6.5L10 3L17 6.5V16.75M6 16.75V10.5H14V16.75M2 16.75H18"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinejoin="round"
      />
      <path
        d="M8 7H8.01M12 7H12.01"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function UsersIcon() {
  return (
    <NavigationIcon>
      <circle
        cx="7.25"
        cy="7"
        r="2.75"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <circle
        cx="14"
        cy="8"
        r="2"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M2.75 16C3.2 13.3 4.7 11.75 7.25 11.75C9.8 11.75 11.3 13.3 11.75 16M12 12.25C14.8 11.8 16.7 13 17.25 15"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </NavigationIcon>
  );
}

function CollapseIcon({
  collapsed,
}: IconProps) {
  return (
    <svg
      width="18"
      height="18"
      viewBox="0 0 18 18"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d={
          collapsed
            ? "M6.5 4.5L11 9L6.5 13.5"
            : "M11.5 4.5L7 9L11.5 13.5"
        }
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
