import {
  createContext,
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import {
  useAuth,
} from "@/hooks/useAuth";

import type {
  AuthProperty,
} from "@/features/auth/types";

import {
  getSelectedPropertyId,
  setSelectedPropertyId,
} from "@/lib/storage";

export interface PropertyContextValue {
  properties:
    readonly AuthProperty[];

  selectedPropertyId:
    string | null;

  selectedProperty:
    AuthProperty | null;

  hasProperties: boolean;

  selectProperty: (
    propertyId:
      string | null,
  ) => void;
}

export const PropertyContext =
  createContext<PropertyContextValue | null>(
    null,
  );

export interface PropertyProviderProps {
  children: ReactNode;
}

/**
 * Owns the frontend's currently selected property.
 *
 * This is application UI context only.
 *
 * Selecting a property here does NOT grant access to it. The Go API must
 * authorize every property-scoped request independently.
 */
export function PropertyProvider({
  children,
}: PropertyProviderProps) {
  const {
    user,
    isAuthenticated,
  } = useAuth();

  const properties =
    user?.properties ??
    [];

  const [
    selectedPropertyId,
    setSelectedPropertyIdState,
  ] = useState<string | null>(
    getSelectedPropertyId,
  );

  /**
   * Reconcile the locally selected property whenever the authenticated user's
   * property memberships change.
   */
  useEffect(() => {
    if (!isAuthenticated) {
      setSelectedPropertyIdState(
        null,
      );

      setSelectedPropertyId(
        null,
      );

      return;
    }

    if (
      properties.length === 0
    ) {
      setSelectedPropertyIdState(
        null,
      );

      setSelectedPropertyId(
        null,
      );

      return;
    }

    const selectedStillAvailable =
      selectedPropertyId !==
        null &&
      properties.some(
        (property) =>
          property.id ===
          selectedPropertyId,
      );

    if (
      selectedStillAvailable
    ) {
      return;
    }

    const firstProperty =
      properties[0];

    const nextPropertyId =
      firstProperty?.id ??
      null;

    setSelectedPropertyIdState(
      nextPropertyId,
    );

    setSelectedPropertyId(
      nextPropertyId,
    );
  }, [
    isAuthenticated,
    properties,
    selectedPropertyId,
  ]);

  const selectProperty =
    useCallback(
      (
        propertyId:
          string | null,
      ) => {
        if (propertyId === null) {
          setSelectedPropertyIdState(
            null,
          );

          setSelectedPropertyId(
            null,
          );

          return;
        }

        const normalized =
          propertyId.trim();

        if (!normalized) {
          return;
        }

        const allowed =
          properties.some(
            (property) =>
              property.id ===
              normalized,
          );

        if (!allowed) {
          throw new Error(
            "The selected property is not available in the current session.",
          );
        }

        setSelectedPropertyIdState(
          normalized,
        );

        setSelectedPropertyId(
          normalized,
        );
      },
      [properties],
    );

  const selectedProperty =
    useMemo(
      () =>
        properties.find(
          (property) =>
            property.id ===
            selectedPropertyId,
        ) ??
        null,
      [
        properties,
        selectedPropertyId,
      ],
    );

  const value =
    useMemo<PropertyContextValue>(
      () => ({
        properties,

        selectedPropertyId,

        selectedProperty,

        hasProperties:
          properties.length > 0,

        selectProperty,
      }),
      [
        properties,
        selectedPropertyId,
        selectedProperty,
        selectProperty,
      ],
    );

  return (
    <PropertyContext.Provider
      value={value}
    >
      {children}
    </PropertyContext.Provider>
  );
}
