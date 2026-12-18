import {
  Navigate,
  createBrowserRouter,
} from "react-router-dom";

import {
  AppLayout,
} from "@/components/layout/AppLayout";

import {
  PublicLayout,
} from "@/components/public/PublicLayout";

import {
  ProtectedRoute,
} from "@/routes/ProtectedRoute";

import {
  LoginPage,
} from "@/features/auth/LoginPage";

import {
  DashboardPage,
} from "@/features/dashboard/DashboardPage";
import { WorkspaceDemoPage, WorkspaceHubPage, WorkspacePage } from "@/features/dashboard/WorkspaceHubPage";

import {
  PropertiesPage,
} from "@/features/properties/PropertiesPage";

import {
  OrganizationsPage,
} from "@/features/organizations/OrganizationsPage";

import {
  RoomsPage,
} from "@/features/rooms/RoomsPage";

import {
  AvailabilityPage,
} from "@/features/availability/AvailabilityPage";

import {
  PricingPage,
} from "@/features/pricing/PricingPage";

import {
  ReservationsPage,
} from "@/features/reservations/ReservationsPage";

import {
  GuestsPage,
} from "@/features/guests/GuestsPage";

import {
  StaysPage,
} from "@/features/stays/StaysPage";

import {
  HousekeepingPage,
} from "@/features/housekeeping/HousekeepingPage";

import {
  MaintenancePage,
} from "@/features/maintenance/MaintenancePage";

import {
  BillingPage,
} from "@/features/billing/BillingPage";

import {
  PaymentsPage,
} from "@/features/payments/PaymentsPage";

import {
  NotificationsPage,
} from "@/features/notifications/NotificationsPage";

import {
  ReportingPage,
} from "@/features/reporting/ReportingPage";

import {
  UsersPage,
} from "@/features/users/UsersPage";

import {
  PublicIndexPage,
} from "@/features/public/PublicIndexPage";

import {
  PublicPropertyPage,
} from "@/features/public/PublicPropertyPage";

import {
  AboutPage,
} from "@/features/public/AboutPage";

import {
  ContactPage,
} from "@/features/public/ContactPage";

import {
  RoomsPublicPage,
} from "@/features/public/RoomsPublicPage";

import {
  AvailabilityPublicPage,
} from "@/features/public/AvailabilityPublicPage";

import {
  PublicBookingPage,
} from "@/features/public/PublicBookingPage";
import { PaymentReturnPage } from "@/features/public/PaymentReturnPage";
import { WebsiteImagesPage } from "@/features/websiteimages/WebsiteImagesPage";
import { PermissionGate } from "@/routes/PermissionGate";
import { AuditPage } from "@/features/audit/AuditPage";
import { StaffPINPage } from "@/features/auth/StaffPINPage";
import { DiningAdminPage } from "@/features/dining/DiningAdminPage";
import { PublicMenuPage } from "@/features/dining/PublicMenuPage";

/**
 * Gold Crown International Hotel application router.
 *
 * Public website routes share PublicLayout and remain outside ProtectedRoute.
 *
 * Hotel-management routes live underneath ProtectedRoute + AppLayout so they
 * share authentication enforcement and the main application shell.
 */
export const router =
  createBrowserRouter([
    // ---------------------------------------------------------------------
    // Public routes
    // ---------------------------------------------------------------------

    {
      element: <PublicLayout />,

      children: [
        {
          index: true,
          element: <PublicIndexPage />,
        },

        {
          path: "about",
          element: <AboutPage />,
        },

        {
          path: "contact",
          element: <ContactPage />,
        },

        {
          path: "rooms",
          element: <RoomsPublicPage />,
        },
        {
          path: "menu",
          element: <PublicMenuPage />,
        },

        {
          path: "availability",
          element: <AvailabilityPublicPage />,
        },

        {
          path: "book",
          element: <PublicBookingPage />,
        },
        {
          path: "payment/complete",
          element: <PaymentReturnPage />,
        },

        {
          path: ":propertySlug",
          children: [
            {
              index: true,
              element: <PublicPropertyPage />,
            },
            {
              path: "about",
              element: <AboutPage />,
            },
            {
              path: "contact",
              element: <ContactPage />,
            },
            {
              path: "rooms",
              element: <RoomsPublicPage />,
            },
            {
              path: "menu",
              element: <PublicMenuPage />,
            },
            {
              path: "availability",
              element: <AvailabilityPublicPage />,
            },
            {
              path: "book",
              element: <PublicBookingPage />,
            },
          ],
        },
      ],
    },

    {
      path: "/login",
      element: <LoginPage />,
    },

    // ---------------------------------------------------------------------
    // Authenticated application
    // ---------------------------------------------------------------------

    {
      element: <ProtectedRoute />,

      children: [
        {
          element: <AppLayout />,

          children: [
            { path: "account/staff-pin", element: <StaffPINPage /> },
            {
              path: "dashboard",
              element: <WorkspaceHubPage />,
            },
            {
              path: "overview",
              element: <DashboardPage />,
            },
            { path: "workspaces/:workspaceId", element: <WorkspacePage /> },
            { path: "workspaces/:workspaceId/demo/:itemId", element: <WorkspaceDemoPage /> },

            // -------------------------------------------------------------
            // Front desk
            // -------------------------------------------------------------

            {
              path: "reservations",
              element:
                <PermissionGate permission="reservation.read">
                  <ReservationsPage />
                </PermissionGate>,
            },

            {
              path: "guests",
              element:
                <PermissionGate permission="guest.read">
                  <GuestsPage />
                </PermissionGate>,
            },

            {
              path: "stays",
              element:
                <PermissionGate permission="reservation.read">
                  <StaysPage />
                </PermissionGate>,
            },

            // -------------------------------------------------------------
            // Inventory
            // -------------------------------------------------------------

            {
              path: "inventory/rooms",
              element:
                <PermissionGate permission="room.read">
                  <RoomsPage />
                </PermissionGate>,
            },

            {
              path: "inventory/availability",
              element:
                <PermissionGate permission="availability.read">
                  <AvailabilityPage />
                </PermissionGate>,
            },

            {
              path: "pricing",
              element:
                <PermissionGate permission="rate.read">
                  <PricingPage />
                </PermissionGate>,
            },

            // -------------------------------------------------------------
            // Operations
            // -------------------------------------------------------------

            {
              path: "housekeeping",
              element:
                <PermissionGate permission="housekeeping.read">
                  <HousekeepingPage />
                </PermissionGate>,
            },

            {
              path: "maintenance",
              element:
                <PermissionGate permission="maintenance.read">
                  <MaintenancePage />
                </PermissionGate>,
            },

            {
              path: "notifications",
              element:
                <PermissionGate permission="notifications.read">
                  <NotificationsPage />
                </PermissionGate>,
            },

            {
                path: "audit",
                element: (
                  <PermissionGate permission="audit.read">
                    <AuditPage />
                  </PermissionGate>
                ),
            },

            {
              path: "dining",
              element: <PermissionGate permission="dining.menu.manage"><DiningAdminPage /></PermissionGate>,
            },

            // -------------------------------------------------------------
            // Finance
            // -------------------------------------------------------------

            {
              path: "billing",
              element:
                <PermissionGate permission="invoice.read">
                  <BillingPage />
                </PermissionGate>,
            },

            {
              path: "payments",
              element:
                <PermissionGate permission="payment.read">
                  <PaymentsPage />
                </PermissionGate>,
            },

            {
              path: "reporting",
              element:
                <PermissionGate permission="report.read">
                  <ReportingPage />
                </PermissionGate>,
            },

            // -------------------------------------------------------------
            // Administration
            // -------------------------------------------------------------

            {
              path: "properties",
              element:
                <PermissionGate permission="property.read">
                  <PropertiesPage />
                </PermissionGate>,
            },

            {
              path: "organizations",
              element:
                <PermissionGate permission="organization.read">
                  <OrganizationsPage />
                </PermissionGate>,
            },
            {
              path: "website-photos",
              element: (
                <PermissionGate permission="website.images.manage">
                  <WebsiteImagesPage />
                </PermissionGate>
              ),
            },

            {
              path: "users",
              element:
                <PermissionGate permission="staff.read">
                  <UsersPage />
                </PermissionGate>,
            },
          ],
        },
      ],
    },

    // ---------------------------------------------------------------------
    // Unknown routes
    // ---------------------------------------------------------------------

    {
      path: "*",
      element: (
        <Navigate
          to="/"
          replace
        />
      ),
    },
  ]);
