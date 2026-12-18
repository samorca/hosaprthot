import {
  Outlet,
  ScrollRestoration,
} from "react-router-dom";

import {
  PublicFooter,
} from "@/components/public/PublicFooter";

import {
  PublicHeader,
} from "@/components/public/PublicHeader";

/**
 * Shared shell for the public-facing Gold Crown International Hotel website.
 *
 * This layout is intentionally separate from AppLayout:
 *
 * PublicLayout
 *   - marketing
 *   - rooms
 *   - availability
 *   - booking
 *   - contact
 *
 * AppLayout
 *   - reservations
 *   - guests
 *   - stays
 *   - housekeeping
 *   - maintenance
 *   - billing
 *   - administration
 */
export function PublicLayout() {
  return (
    <div className="public-site">
      <PublicHeader />

      <main
        id="main-content"
        className="public-site__main"
      >
        <Outlet />
      </main>

      <PublicFooter />

      <ScrollRestoration />
    </div>
  );
}
