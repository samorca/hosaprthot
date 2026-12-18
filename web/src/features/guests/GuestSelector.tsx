import {
  useEffect,
  useId,
  useRef,
  useState,
} from "react";

import {
  guestsApi,
} from "@/features/guests/api";

import {
  guestContactLabel,
  guestDisplayName,
  type Guest,
} from "@/features/guests/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface GuestSelectorProps {
  /**
   * Currently selected guest ID.
   */
  value:
    string | null;

  /**
   * Called whenever the selected guest changes.
   */
  onChange: (
    guest:
      Guest | null,
  ) => void;

  label?: string;

  placeholder?: string;

  description?: string;

  error?: string;

  disabled?: boolean;

  required?: boolean;

  /**
   * Minimum query length before API search begins.
   */
  minimumSearchLength?: number;

  className?: string;
}

/**
 * Property-scoped guest lookup for reservations, stays, billing, and other
 * operational workflows.
 *
 * The backend remains authoritative for guest/property authorization.
 */
export function GuestSelector({
  value,
  onChange,
  label = "Guest",
  placeholder = "Search by name, email, or phone",
  description,
  error,
  disabled = false,
  required = false,
  minimumSearchLength = 2,
  className,
}: GuestSelectorProps) {
  const generatedId =
    useId();

  const {
    selectedPropertyId,
  } = useProperty();

  const [
    query,
    setQuery,
  ] = useState("");

  const [
    selectedGuest,
    setSelectedGuest,
  ] = useState<Guest | null>(
    null,
  );

  const [
    open,
    setOpen,
  ] = useState(false);

  const containerRef =
    useRef<HTMLDivElement | null>(
      null,
    );

  const search =
    useAsync<
      Guest[],
      readonly [
        string,
        string,
      ]
    >(
      (
        signal,
        propertyId,
        searchValue,
      ) =>
        guestsApi.search(
          propertyId,
          searchValue,
          signal,
        ),
    );

  /**
   * If the owning form clears the selected ID, clear the local projection as
   * well.
   */
  useEffect(() => {
    if (value) {
      return;
    }

    setSelectedGuest(null);
  }, [value]);

  /**
   * Search after a short typing delay.
   */
  useEffect(() => {
    const normalized =
      query.trim();

    if (
      !selectedPropertyId ||
      selectedGuest ||
      normalized.length <
        minimumSearchLength
    ) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          void search.execute(
            selectedPropertyId,
            normalized,
          );
        },
        250,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    minimumSearchLength,
    query,
    search.execute,
    selectedGuest,
    selectedPropertyId,
  ]);

  /**
   * Close the results when the user clicks somewhere else.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    const handlePointerDown = (
      event: MouseEvent,
    ) => {
      const target =
        event.target;

      if (
        !(target instanceof Node)
      ) {
        return;
      }

      if (
        containerRef.current
          ?.contains(target)
      ) {
        return;
      }

      setOpen(false);
    };

    const handleKeyDown = (
      event: KeyboardEvent,
    ) => {
      if (
        event.key === "Escape"
      ) {
        setOpen(false);
      }
    };

    document.addEventListener(
      "mousedown",
      handlePointerDown,
    );

    document.addEventListener(
      "keydown",
      handleKeyDown,
    );

    return () => {
      document.removeEventListener(
        "mousedown",
        handlePointerDown,
      );

      document.removeEventListener(
        "keydown",
        handleKeyDown,
      );
    };
  }, [open]);

  const selectGuest = (
    guest: Guest,
  ) => {
    setSelectedGuest(
      guest,
    );

    setQuery("");

    setOpen(false);

    onChange(guest);
  };

  const clearGuest = () => {
    setSelectedGuest(null);

    setQuery("");

    setOpen(false);

    onChange(null);
  };

  const inputId =
    `guest-selector-${generatedId}`;

  const descriptionId =
    description
      ? `${inputId}-description`
      : undefined;

  const errorId =
    error
      ? `${inputId}-error`
      : undefined;

  const resultsId =
    `${inputId}-results`;

  const normalizedQuery =
    query.trim();

  const showResults =
    open &&
    !selectedGuest &&
    normalizedQuery.length >=
      minimumSearchLength;

  const classes = [
    "guest-selector",
    error
      ? "guest-selector--error"
      : "",
    disabled
      ? "guest-selector--disabled"
      : "",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      ref={containerRef}
      className={classes}
    >
      <label
        className="field__label"
        htmlFor={inputId}
      >
        <span>
          {label}
        </span>

        {required ? (
          <>
            <span
              className="field__required"
              aria-hidden="true"
            >
              *
            </span>

            <span className="sr-only">
              required
            </span>
          </>
        ) : null}
      </label>

      {description ? (
        <div
          id={descriptionId}
          className="field__description"
        >
          {description}
        </div>
      ) : null}

      {selectedGuest ? (
        <div className="guest-selector__selected">
          <GuestAvatar
            guest={
              selectedGuest
            }
          />

          <div className="guest-selector__selected-copy">
            <strong className="guest-selector__selected-name">
              {guestDisplayName(
                selectedGuest,
              )}
            </strong>

            <span className="guest-selector__selected-contact">
              {guestContactLabel(
                selectedGuest,
              ) ||
                "No contact information"}
            </span>
          </div>

          <button
            type="button"
            className="guest-selector__clear"
            disabled={disabled}
            aria-label={`Remove ${guestDisplayName(
              selectedGuest,
            )}`}
            onClick={
              clearGuest
            }
          >
            ×
          </button>
        </div>
      ) : (
        <div className="guest-selector__input-wrapper">
          <span
            className="guest-selector__search-icon"
            aria-hidden="true"
          >
            <SearchIcon />
          </span>

          <input
            id={inputId}
            type="search"
            className="guest-selector__input"
            value={query}
            placeholder={
              placeholder
            }
            disabled={
              disabled ||
              !selectedPropertyId
            }
            required={required}
            autoComplete="off"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={
              showResults
            }
            aria-controls={
              resultsId
            }
            aria-invalid={
              error
                ? true
                : undefined
            }
            aria-describedby={[
              descriptionId,
              errorId,
            ]
              .filter(Boolean)
              .join(" ") ||
              undefined}
            onFocus={() => {
              setOpen(true);
            }}
            onChange={(
              event,
            ) => {
              setQuery(
                event.target.value,
              );

              setOpen(true);
            }}
          />

          {search.isLoading ? (
            <span
              className="guest-selector__spinner"
              aria-hidden="true"
            />
          ) : null}
        </div>
      )}

      {!selectedPropertyId &&
      !selectedGuest ? (
        <div className="guest-selector__hint">
          Select a property before searching for guests.
        </div>
      ) : null}

      {showResults ? (
        <div
          id={resultsId}
          className="guest-selector__results"
          role="listbox"
          aria-label="Guest search results"
        >
          {search.isLoading ? (
            <div className="guest-selector__message">
              Searching guests…
            </div>
          ) : null}

          {search.isError ? (
            <div
              className="guest-selector__message guest-selector__message--error"
              role="alert"
            >
              {search.error?.message ??
                "Unable to search guests."}
            </div>
          ) : null}

          {search.isSuccess &&
          search.data?.length ===
            0 ? (
            <div className="guest-selector__message">
              No matching guests.
            </div>
          ) : null}

          {search.data?.map(
            (guest) => (
              <button
                key={guest.id}
                type="button"
                className="guest-selector__option"
                role="option"
                aria-selected={
                  guest.id ===
                  value
                }
                onClick={() => {
                  selectGuest(
                    guest,
                  );
                }}
              >
                <GuestAvatar
                  guest={guest}
                />

                <span className="guest-selector__option-copy">
                  <strong className="guest-selector__option-name">
                    {guestDisplayName(
                      guest,
                    )}
                  </strong>

                  <span className="guest-selector__option-contact">
                    {guestContactLabel(
                      guest,
                    ) ||
                      "No contact information"}
                  </span>
                </span>
              </button>
            ),
          )}
        </div>
      ) : null}

      {error ? (
        <div
          id={errorId}
          className="field__error"
          role="alert"
        >
          {error}
        </div>
      ) : null}
    </div>
  );
}

function GuestAvatar({
  guest,
}: {
  guest: Guest;
}) {
  const first =
    guest.first_name
      .trim()
      .charAt(0);

  const last =
    guest.last_name
      .trim()
      .charAt(0);

  const initials =
    `${first}${last}`
      .toUpperCase() ||
    "G";

  return (
    <span
      className="guest-selector__avatar"
      aria-hidden="true"
    >
      {initials}
    </span>
  );
}

function SearchIcon() {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 16 16"
      fill="none"
      aria-hidden="true"
      focusable="false"
    >
      <circle
        cx="7"
        cy="7"
        r="4.25"
        stroke="currentColor"
        strokeWidth="1.4"
      />

      <path
        d="M10.25 10.25L13.25 13.25"
        stroke="currentColor"
        strokeWidth="1.4"
        strokeLinecap="round"
      />
    </svg>
  );
}
