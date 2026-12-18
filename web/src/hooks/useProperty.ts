import {
  useContext,
} from "react";

import {
  PropertyContext,
  type PropertyContextValue,
} from "@/features/properties/PropertyProvider";

import type {
  ID,
} from "@/types/api";

/**
 * Returns the current Gold Crown International Hotel property context.
 *
 * Components using this hook must be rendered underneath PropertyProvider.
 */
export function useProperty():
  PropertyContextValue {
  const context =
    useContext(
      PropertyContext,
    );

  if (!context) {
    throw new Error(
      "useProperty must be used within PropertyProvider.",
    );
  }

  return context;
}

/**
 * Convenience hook for the currently selected property ID.
 *
 * Useful for the many property-scoped API features:
 *
 *   rooms
 *   availability
 *   pricing
 *   reservations
 *   guests
 *   stays
 *   housekeeping
 *   maintenance
 *   billing
 *   payments
 *   notifications
 *   reporting
 */
export function useSelectedPropertyId():
  ID | null {
  const {
    selectedPropertyId,
  } = useProperty();

  return selectedPropertyId;
}

/**
 * Returns the complete selected-property projection from the authenticated
 * user's session.
 */
export function useSelectedProperty() {
  const {
    selectedProperty,
  } = useProperty();

  return selectedProperty;
}

/**
 * Reports whether the authenticated user currently has any properties
 * available in the frontend session projection.
 */
export function useHasProperties():
  boolean {
  const {
    hasProperties,
  } = useProperty();

  return hasProperties;
}

/**
 * Selects the current property.
 *
 * PropertyProvider validates the requested ID against the authenticated
 * user's frontend property projection before persisting it.
 *
 * This remains UI context only. The Go API must independently authorize
 * every property-scoped request.
 */
export function useSelectProperty():
  PropertyContextValue["selectProperty"] {
  const {
    selectProperty,
  } = useProperty();

  return selectProperty;
}
