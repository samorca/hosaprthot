import {
  useEffect,
  useId,
  useRef,
  useState,
} from "react";

import {
  roomsApi,
} from "@/features/rooms/api";

import {
  roomDisplayName,
  type Room,
} from "@/features/rooms/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface RoomSelectorProps {
  /**
   * Currently selected room ID.
   */
  value:
    string | null;

  /**
   * Called whenever the selected room changes.
   */
  onChange: (
    room:
      Room | null,
  ) => void;

  label?: string;

  placeholder?: string;

  description?: string;

  error?: string;

  disabled?: boolean;

  required?: boolean;

  /**
   * Optional room-status restriction.
   *
   * Example:
   *
   *   AVAILABLE
   *
   * This filters the directory only. Reservation availability for a date
   * range must still be checked through the availability domain.
   */
  status?: string;

  roomType?: string;

  minimumSearchLength?: number;

  className?: string;
}

/**
 * Property-scoped room lookup.
 *
 * Important:
 *
 * A room with operational status AVAILABLE is not automatically bookable for
 * a requested stay period. Reservation workflows must still use the
 * availability API.
 */
export function RoomSelector({
  value,
  onChange,
  label = "Room",
  placeholder = "Search by room number, name, or type",
  description,
  error,
  disabled = false,
  required = false,
  status,
  roomType,
  minimumSearchLength = 0,
  className,
}: RoomSelectorProps) {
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
    selectedRoom,
    setSelectedRoom,
  ] = useState<Room | null>(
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
      Awaited<
        ReturnType<
          typeof roomsApi.list
        >
      >,
      readonly [
        string,
        string,
        string | undefined,
        string | undefined,
      ]
    >(
      (
        signal,
        propertyId,
        searchValue,
        statusValue,
        roomTypeValue,
      ) =>
        roomsApi.list(
          propertyId,
          {
            page: 1,

            pageSize: 20,

            search:
              searchValue ||
              undefined,

            status:
              statusValue,

            roomType:
              roomTypeValue,
          },
          signal,
        ),
    );

  /**
   * Keep local presentation state aligned when the owning form clears the
   * selected room.
   */
  useEffect(() => {
    if (value) {
      return;
    }

    setSelectedRoom(null);
  }, [value]);

  /**
   * Clear a selected room if the active property changes.
   *
   * A room ID selected under one property must not silently carry into
   * another property's form.
   */
  useEffect(() => {
    setSelectedRoom(null);
    setQuery("");
    setOpen(false);

    if (value) {
      onChange(null);
    }
    // value and onChange are deliberately not dependencies here. This effect
    // is specifically a selected-property boundary reset.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedPropertyId]);

  /**
   * Query rooms after a short debounce.
   *
   * minimumSearchLength defaults to zero because room inventories are often
   * small enough that opening the selector should show the first page.
   */
  useEffect(() => {
    if (
      !selectedPropertyId ||
      selectedRoom ||
      !open
    ) {
      return;
    }

    const normalized =
      query.trim();

    if (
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
            status?.trim() ||
              undefined,
            roomType?.trim() ||
              undefined,
          );
        },
        normalized
          ? 250
          : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    minimumSearchLength,
    open,
    query,
    roomType,
    search.execute,
    selectedPropertyId,
    selectedRoom,
    status,
  ]);

  /**
   * Close the result list when clicking elsewhere or pressing Escape.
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

  const selectRoom = (
    room: Room,
  ) => {
    setSelectedRoom(
      room,
    );

    setQuery("");

    setOpen(false);

    onChange(room);
  };

  const clearRoom = () => {
    setSelectedRoom(null);

    setQuery("");

    setOpen(false);

    onChange(null);
  };

  const inputId =
    `room-selector-${generatedId}`;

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
    !selectedRoom &&
    normalizedQuery.length >=
      minimumSearchLength;

  const rooms =
    search.data?.rooms ??
    [];

  const classes = [
    "room-selector",

    error
      ? "room-selector--error"
      : "",

    disabled
      ? "room-selector--disabled"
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

      {selectedRoom ? (
        <div className="room-selector__selected">
          <RoomMark
            room={
              selectedRoom
            }
          />

          <div className="room-selector__selected-copy">
            <strong className="room-selector__selected-name">
              {roomDisplayName(
                selectedRoom,
              )}
            </strong>

            <span className="room-selector__selected-meta">
              {roomMeta(
                selectedRoom,
              )}
            </span>
          </div>

          <button
            type="button"
            className="room-selector__clear"
            disabled={disabled}
            aria-label={`Remove room ${roomDisplayName(
              selectedRoom,
            )}`}
            onClick={
              clearRoom
            }
          >
            ×
          </button>
        </div>
      ) : (
        <div className="room-selector__input-wrapper">
          <span
            className="room-selector__search-icon"
            aria-hidden="true"
          >
            <SearchIcon />
          </span>

          <input
            id={inputId}
            type="search"
            className="room-selector__input"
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
              className="room-selector__spinner"
              aria-hidden="true"
            />
          ) : null}
        </div>
      )}

      {!selectedPropertyId &&
      !selectedRoom ? (
        <div className="room-selector__hint">
          Select a property before searching for rooms.
        </div>
      ) : null}

      {showResults ? (
        <div
          id={resultsId}
          className="room-selector__results"
          role="listbox"
          aria-label="Room search results"
        >
          {search.isLoading &&
          rooms.length === 0 ? (
            <div className="room-selector__message">
              Loading rooms…
            </div>
          ) : null}

          {search.isError ? (
            <div
              className="room-selector__message room-selector__message--error"
              role="alert"
            >
              {search.error?.message ??
                "Unable to search rooms."}
            </div>
          ) : null}

          {search.isSuccess &&
          rooms.length === 0 ? (
            <div className="room-selector__message">
              No matching rooms.
            </div>
          ) : null}

          {rooms.map(
            (room) => (
              <button
                key={room.id}
                type="button"
                className="room-selector__option"
                role="option"
                aria-selected={
                  room.id ===
                  value
                }
                onClick={() => {
                  selectRoom(
                    room,
                  );
                }}
              >
                <RoomMark
                  room={room}
                />

                <span className="room-selector__option-copy">
                  <strong className="room-selector__option-name">
                    {roomDisplayName(
                      room,
                    )}
                  </strong>

                  <span className="room-selector__option-meta">
                    {roomMeta(
                      room,
                    )}
                  </span>
                </span>

                <RoomStatus
                  status={
                    room.status
                  }
                />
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

function RoomMark({
  room,
}: {
  room: Room;
}) {
  const label =
    room.number
      .trim()
      .slice(0, 3)
      .toUpperCase() ||
    "R";

  return (
    <span
      className="room-selector__mark"
      aria-hidden="true"
    >
      {label}
    </span>
  );
}

function RoomStatus({
  status,
}: {
  status:
    | string
    | null
    | undefined;
}) {
  const normalized =
    status
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    "";

  const label =
    normalized
      ? normalized
          .replace(
            /_/g,
            " ",
          )
          .toLowerCase()
          .replace(
            /^./,
            (character) =>
              character.toUpperCase(),
          )
      : "Unknown";

  return (
    <span
      className={[
        "room-selector__status",

        normalized ===
        "AVAILABLE"
          ? "room-selector__status--available"
          : "",

        normalized ===
        "OUT_OF_SERVICE"
          ? "room-selector__status--danger"
          : "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {label}
    </span>
  );
}

function roomMeta(
  room: Room,
): string {
  const parts = [
    room.room_type
      ?.trim(),

    room.floor
      ?.trim()
      ? `Floor ${room.floor.trim()}`
      : undefined,

    room.capacity !==
    undefined
      ? `${room.capacity} ${
          room.capacity === 1
            ? "guest"
            : "guests"
        }`
      : undefined,
  ].filter(
    (
      value,
    ): value is string =>
      Boolean(value),
  );

  return (
    parts.join(" · ") ||
    "Room"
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
