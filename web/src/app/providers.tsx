import type {
  ReactNode,
} from "react";

import {
  AuthProvider,
} from "@/features/auth/AuthProvider";

import {
  PropertyProvider,
} from "@/features/properties/PropertyProvider";

export interface AppProvidersProps {
  children: ReactNode;
}

/**
 * Root provider composition for Gold Crown International Hotel.
 *
 * Provider ordering is intentional:
 *
 *   AuthProvider
 *       │
 *       ▼
 *   PropertyProvider
 *       │
 *       ▼
 *   application
 *
 * PropertyProvider depends on the authenticated user's property memberships,
 * so it must remain beneath AuthProvider.
 */
export function AppProviders({
  children,
}: AppProvidersProps) {
  return (
    <AuthProvider>
      <PropertyProvider>
        {children}
      </PropertyProvider>
    </AuthProvider>
  );
}
