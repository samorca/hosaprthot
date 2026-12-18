import { appConfig } from "@/app/config";
import { propertyHasPermission, userHasPermission, type AuthProperty, type AuthUser } from "@/features/auth/types";

export type WorkspaceId = "front-desk" | "operations" | "finance" | "workforce" | "marketing" | "analytics" | "administration";

export interface WorkspaceItem {
  id: string;
  title: string;
  description: string;
  permission?: string;
  path?: string;
  demo?: readonly string[];
  superAdminOnly?: boolean;
}

export interface Workspace {
  id: WorkspaceId;
  title: string;
  description: string;
  audience: string;
  icon: string;
  items: readonly WorkspaceItem[];
}

export const workspaces: readonly Workspace[] = [
  {
    id: "front-desk", title: "Front Desk", icon: "FD",
    description: "Welcome guests and manage their stays.", audience: "Reception and guest services",
    items: [
      { id: "reservations", title: "Reservations", description: "Manage reservations and arrivals.", permission: "reservation.read", path: "/reservations" },
      { id: "guests", title: "Guests", description: "View guest profiles.", permission: "guest.read", path: "/guests" },
      { id: "stays", title: "Check-in, check-out & stays", description: "Manage guest arrivals, departures and active stays.", permission: "reservation.read", path: "/stays" },
      { id: "walk-ins", title: "Walk-in guests", description: "Explore a sample walk-in workflow.", demo: ["Guest arrives without a reservation", "Check availability and prepare a stay", "Welcome the guest at reception"] },
      { id: "guest-requests", title: "Guest requests", description: "Explore sample guest requests.", demo: ["Extra towels requested", "Airport transfer enquiry", "Late check-out request"] },
    ],
  },
  {
    id: "operations", title: "Operations", icon: "OP",
    description: "Coordinate rooms, inventory and property teams.", audience: "Housekeeping, maintenance and operations",
    items: [
      { id: "rooms", title: "Rooms", description: "View room inventory and status.", permission: "room.read", path: "/inventory/rooms" },
      { id: "availability", title: "Availability", description: "Review available inventory.", permission: "availability.read", path: "/inventory/availability" },
      { id: "pricing", title: "Pricing", description: "Manage rates and pricing.", permission: "rate.read", path: "/pricing" },
      { id: "housekeeping", title: "Housekeeping", description: "Coordinate cleaning tasks.", permission: "housekeeping.read", path: "/housekeeping" },
      { id: "maintenance", title: "Maintenance", description: "Track property maintenance.", permission: "maintenance.read", path: "/maintenance" },
      { id: "dining", title: "Kitchen & Dining", description: "Manage the guest dining menu.", permission: "dining.menu.manage", path: "/dining" },
      { id: "notifications", title: "Notifications", description: "Review operational notifications.", permission: "notifications.read", path: "/notifications" },
      { id: "activity", title: "Activity history", description: "Review recorded activity.", permission: "audit.read", path: "/audit" },
      { id: "inspections", title: "Room inspections", description: "Explore a sample room inspection.", demo: ["Inspect guest room", "Check amenities", "Review room readiness"] },
      { id: "lost-found", title: "Lost & found", description: "Explore a sample lost-property register.", demo: ["Item found in room", "Item logged for safekeeping", "Guest collection to be arranged"] },
    ],
  },
  {
    id: "finance", title: "Finance", icon: "FI",
    description: "Manage billing, payments and financial reporting.", audience: "Cashiers and finance teams",
    items: [
      { id: "billing", title: "Billing", description: "Review invoices and balances.", permission: "invoice.read", path: "/billing" },
      { id: "payments", title: "Payments", description: "Review recorded payments.", permission: "payment.read", path: "/payments" },
      { id: "financial-reports", title: "Financial reporting", description: "Review financial totals and operational reports.", permission: "report.read", path: "/reporting" },
      { id: "refunds", title: "Refunds", description: "Explore a sample refund workflow.", demo: ["Refund requested", "Review the original payment", "Approve or reject the request"] },
      { id: "transactions", title: "Transactions", description: "Explore sample financial activity.", demo: ["Reservation payment recorded", "Invoice issued", "Refund awaiting review"] },
      { id: "financial-analytics", title: "Financial analytics", description: "Explore sample financial insights.", demo: ["Compare revenue by period", "Review payment methods", "Monitor outstanding balances"] },
    ],
  },
  {
    id: "workforce", title: "Workforce & HR", icon: "HR",
    description: "Explore staff management and workforce workflows.", audience: "HR and management",
    items: [
      { id: "employees", title: "Employees & users", description: "Manage existing staff accounts.", permission: "staff.read", path: "/users" },
      { id: "vetting", title: "Staff vetting", description: "Explore a sample vetting workflow.", demo: ["Application received", "Background checks pending", "Review complete"] },
      { id: "agreements", title: "Employment agreements", description: "Explore sample agreement stages.", demo: ["Prepare agreement", "Review terms", "Record completion"] },
      { id: "training", title: "Training", description: "Explore sample training activities.", demo: ["Welcome and orientation", "Guest service training", "Safety refresher"] },
      { id: "leave", title: "Leave", description: "Explore a sample leave request.", demo: ["Request submitted", "Manager review", "Decision recorded"] },
      { id: "attendance", title: "Attendance", description: "Explore sample attendance tracking.", demo: ["Scheduled shift", "Clock-in recorded", "Shift completed"] },
      { id: "performance", title: "Performance reviews", description: "Explore a sample review cycle.", demo: ["Set review objectives", "Manager review", "Discuss feedback"] },
      { id: "disciplinary", title: "Disciplinary records", description: "Explore a fictional review process.", demo: ["Record an example case", "Review fairly", "Document the outcome"] },
      { id: "staff-ids", title: "Staff IDs", description: "Explore a sample staff ID process.", demo: ["Prepare staff ID", "Verify staff details", "Issue ID"] },
    ],
  },
  {
    id: "marketing", title: "Marketing", icon: "MK",
    description: "Present the hotel and explore promotional ideas.", audience: "Marketing and management",
    items: [
      { id: "photos", title: "Website photos", description: "Manage public website images.", permission: "website.images.manage", path: "/website-photos" },
      { id: "gallery", title: "Room gallery", description: "Explore a sample accommodation gallery.", demo: ["Classic room photo", "Apartment living area", "Suite gallery"] },
      { id: "promotions", title: "Promotions", description: "Explore sample promotions.", demo: ["Weekend getaway", "Long-stay offer", "Seasonal special"] },
      { id: "social", title: "Social media assets", description: "Explore sample campaign assets.", demo: ["Poolside image", "Dining story", "Guest welcome post"] },
      { id: "events", title: "Events", description: "Explore sample event promotions.", demo: ["Private celebration", "Business meeting", "Poolside event"] },
      { id: "packages", title: "Packages", description: "Explore sample stay packages.", demo: ["Bed and breakfast", "Family stay", "Romantic getaway"] },
      { id: "reviews", title: "Customer reviews", description: "Explore fictional review workflows.", demo: ["Review received", "Response drafted", "Feedback shared with the team"] },
    ],
  },
  {
    id: "analytics", title: "Analytics", icon: "AN",
    description: "Understand hotel performance and operational trends.", audience: "Managers, owners and directors",
    items: [
      { id: "reports", title: "Occupancy & operational reports", description: "View current property reports.", permission: "report.read", path: "/reporting" },
      { id: "revenue", title: "Revenue analytics", description: "View available financial reporting.", permission: "reporting.financial.read", path: "/reporting" },
      { id: "guest-statistics", title: "Guest statistics", description: "Explore sample guest insights.", demo: ["Guest origins", "Length of stay", "Returning guest trends"] },
      { id: "booking-performance", title: "Booking performance", description: "Explore sample booking insights.", demo: ["Direct booking activity", "Booking lead time", "Room type demand"] },
      { id: "staff-performance", title: "Staff performance", description: "Explore fictional team metrics.", demo: ["Tasks completed", "Training progress", "Team workload"] },
    ],
  },
  {
    id: "administration", title: "Administration", icon: "AD",
    description: "Configure the business and review access.", audience: "Administrators and management",
    items: [
      { id: "properties", title: "Properties", description: "Manage hotel properties.", permission: "property.read", path: "/properties" },
      { id: "organizations", title: "Organizations", description: "Manage hotel groups.", permission: "organization.read", path: "/organizations" },
      { id: "users", title: "Users", description: "Manage user accounts.", permission: "staff.read", path: "/users" },
      { id: "audit", title: "Audit logs", description: "Review recorded activity.", permission: "audit.read", path: "/audit" },
      { id: "roles", title: "Roles & permissions", description: "Explore sample access configuration.", demo: ["Select a role", "Review permitted workspaces", "Check assigned permissions"] },
      { id: "settings", title: "System settings", description: "Explore sample platform settings.", superAdminOnly: true, demo: ["Platform configuration", "Integration settings", "System preferences"] },
    ],
  },
];

export function hasPermission(user: AuthUser | null, property: AuthProperty | null, permission: string): boolean {
  return propertyHasPermission(user, property?.id, permission) || userHasPermission(user, permission);
}

export function isSuperAdmin(user: AuthUser | null, property: AuthProperty | null): boolean {
  return hasPermission(user, property, "organization.create");
}

export function demoWorkspacesEnabled(property: AuthProperty | null): boolean {
  return appConfig.isDevelopment && property?.name === "Gold Crown Demo Showcase";
}

export function canOpenWorkspace(user: AuthUser | null, property: AuthProperty | null, workspace: Workspace): boolean {
  if (!user || !property) return false;
  const role = property.role?.toUpperCase().replaceAll(" ", "_") ?? "";
  const privileged = isSuperAdmin(user, property) || hasPermission(user, property, "organization.owner.manage");
  if (privileged || role === "CEO") return true;

  const restrictedRoles: Record<string, readonly WorkspaceId[]> = {
    RECEPTIONIST: ["front-desk"],
    RECEPTION_SUPERVISOR: ["front-desk"],
    HOUSEKEEPER: ["operations"],
    HOUSEKEEPING_SUPERVISOR: ["operations"],
    MAINTENANCE_STAFF: ["operations"],
    MAINTENANCE_SUPERVISOR: ["operations"],
    FINANCE_MANAGER: ["finance", "analytics"],
    ACCOUNTANT: ["finance", "analytics"],
    CASHIER: ["finance"],
  };
  const roleWorkspaces = restrictedRoles[role];
  if (roleWorkspaces && !roleWorkspaces.includes(workspace.id)) return false;
  const entryPermissions: Record<WorkspaceId, readonly string[]> = {
    "front-desk": ["reservation.read", "guest.read"],
    operations: ["housekeeping.read", "maintenance.read", "availability.read", "room.read", "dining.menu.manage"],
    finance: ["invoice.read", "payment.read"],
    workforce: ["staff.read", "organization.members.manage"],
    marketing: ["website.images.manage"],
    analytics: ["report.read"],
    administration: ["property.manage", "organization.manage", "staff.read", "audit.read"],
  };
  return entryPermissions[workspace.id].some((permission) => hasPermission(user, property, permission));
}

export function visibleWorkspaceItems(user: AuthUser | null, property: AuthProperty | null, workspace: Workspace): WorkspaceItem[] {
  if (!canOpenWorkspace(user, property, workspace)) return [];
  return workspace.items.filter((item) => {
    if (item.superAdminOnly && !isSuperAdmin(user, property)) return false;
    if (item.demo) return demoWorkspacesEnabled(property);
    return !!item.permission && hasPermission(user, property, item.permission);
  });
}

export function workspaceFromLocation(pathname: string, search: string): Workspace | undefined {
  const match = pathname.match(/^\/workspaces\/([^/]+)/);
  if (match) return workspaces.find((workspace) => workspace.id === match[1]);
  const requested = new URLSearchParams(search).get("workspace");
  const requestedWorkspace = workspaces.find((workspace) => workspace.id === requested);
  if (requestedWorkspace?.items.some((item) => item.path === pathname)) return requestedWorkspace;
  return workspaces.find((workspace) => workspace.items.some((item) => item.path === pathname));
}

export function workspaceItemPath(workspace: Workspace, item: WorkspaceItem): string {
  if (item.path) return `${item.path}?workspace=${workspace.id}`;
  return `/workspaces/${workspace.id}/demo/${item.id}`;
}
