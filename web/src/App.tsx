import {
  RouterProvider,
} from "react-router-dom";

import {
  AppProviders,
} from "@/app/providers";

import { appConfig } from "@/app/config";

import {
  router,
} from "@/routes";

/**
 * Root Gold Crown International Hotel React application.
 *
 * Responsibilities here should remain minimal:
 *
 *   - install application-wide providers
 *   - mount the application router
 *
 * Business logic, feature state, authentication behavior, and page layout
 * belong in their respective modules rather than accumulating in App.tsx.
 */
export default function App() {
  return (
    <AppProviders>
      {appConfig.isDemo && (
        <div className="demo-notice" role="note">
          DEMO ONLY · Sample photos, prices and guest data · No real payments or emails
        </div>
      )}
      <RouterProvider
        router={router}
      />
    </AppProviders>
  );
}
