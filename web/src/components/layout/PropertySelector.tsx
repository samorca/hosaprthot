import {
  useId,
} from "react";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface PropertySelectorProps {
  compact?: boolean;

  className?: string;
}

/**
 * Application-level property selector.
 *
 * Property selection controls frontend workspace context only.
 * The backend must independently authorize every property-scoped request.
 */
export function PropertySelector({
  compact = false,
  className,
}: PropertySelectorProps) {
  const selectId =
    useId();

  const {
    properties,
    selectedPropertyId,
    selectedProperty,
    selectProperty,
  } = useProperty();

  const classes = [
    "property-selector",

    compact
      ? "property-selector--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  if (properties.length === 0) {
    return (
      <div
        className={[
          classes,
          "property-selector--empty",
        ]
          .filter(Boolean)
          .join(" ")}
      >
        {!compact ? (
          <span className="property-selector__label">
            Property
          </span>
        ) : null}

        <span className="property-selector__empty">
          No properties
        </span>
      </div>
    );
  }

  if (
    properties.length === 1 &&
    selectedProperty
  ) {
    return (
      <div className={classes}>
        {!compact ? (
          <span className="property-selector__label">
            Property
          </span>
        ) : null}

        <div
          className="property-selector__single"
          title={
            selectedProperty.name
          }
        >
          <PropertyMark
            name={
              selectedProperty.name
            }
          />

          <span className="property-selector__single-name">
            {
              selectedProperty.name
            }
          </span>
        </div>
      </div>
    );
  }

  return (
    <div className={classes}>
      <label
        className={
          compact
            ? "sr-only"
            : "property-selector__label"
        }
        htmlFor={selectId}
      >
        Property
      </label>

      <div className="property-selector__control">
        <PropertyMark
          name={
            selectedProperty?.name ??
            ""
          }
        />

        <select
          id={selectId}
          className="property-selector__select"
          value={
            selectedPropertyId ??
            ""
          }
          aria-label={
            compact
              ? "Current property"
              : undefined
          }
          onChange={(event) => {
            const propertyId =
              event.target.value;

            selectProperty(
              propertyId ||
                null,
            );
          }}
        >
          {!selectedPropertyId ? (
            <option value="">
              Select property
            </option>
          ) : null}

          {properties.map(
            (property) => (
              <option
                key={property.id}
                value={property.id}
              >
                {property.name}
                {property.role
                  ? ` · ${property.role}`
                  : ""}
              </option>
            ),
          )}
        </select>

        <span
          className="property-selector__chevron"
          aria-hidden="true"
        >
          ▾
        </span>
      </div>
    </div>
  );
}

function PropertyMark({
  name,
}: {
  name: string;
}) {
  return (
    <span
      className="property-selector__mark"
      aria-hidden="true"
    >
      {propertyInitials(
        name,
      )}
    </span>
  );
}

function propertyInitials(
  name: string,
): string {
  const words =
    name
      .trim()
      .split(/\s+/)
      .filter(Boolean);

  if (words.length === 0) {
    return "P";
  }

  const first =
    words[0]
      ?.charAt(0) ??
    "";

  if (words.length === 1) {
    return first
      .toUpperCase();
  }

  const last =
    words[
      words.length - 1
    ]?.charAt(0) ??
    "";

  return `${first}${last}`
    .toUpperCase();
}
