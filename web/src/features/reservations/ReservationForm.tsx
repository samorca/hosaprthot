import {
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";

import {
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

import {
  Button,
} from "@/components/ui/Button";

import {
  Input,
} from "@/components/ui/Input";

import {
  Select,
} from "@/components/ui/Select";

import {
  availabilityApi,
} from "@/features/availability/api";

import type {
  RoomAvailability,
} from "@/features/availability/types";

import {
  GuestSelector,
} from "@/features/guests/GuestSelector";

import type {
  Guest,
} from "@/features/guests/types";

import {
  reservationsApi,
} from "@/features/reservations/api";

import type {
  CreateReservationInput,
  Reservation,
} from "@/features/reservations/types";

import {
  RoomSelector,
} from "@/features/rooms/RoomSelector";

import type {
  Room,
} from "@/features/rooms/types";

import {
  useProperty,
} from "@/hooks/useProperty";

import {
  formatMoney,
} from "@/lib/money";

export interface ReservationFormProps {
  onSaved?: (
    reservation:
      Reservation,
  ) => void;

  onCancel?: () => void;

  /**
   * Optional initial values supplied from an availability result or another
   * booking workflow.
   */
  initialGuest?: Guest | null;

  initialRoom?: Room | null;

  initialArrival?: string;

  initialDeparture?: string;

  submitLabel?: string;
}

interface ReservationFormState {
  guestId:
    string | null;

  roomId:
    string | null;

  arrival: string;

  departure: string;

  adults: string;

  children: string;

  source: string;

  specialRequests: string;
}

interface ReservationFormErrors {
  guestId?: string;

  roomId?: string;

  arrival?: string;

  departure?: string;

  adults?: string;

  children?: string;
}

export function ReservationForm({
  onSaved,
  onCancel,
  initialGuest = null,
  initialRoom = null,
  initialArrival,
  initialDeparture,
  submitLabel =
    "Create reservation",
}: ReservationFormProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [form, setForm] =
    useState<ReservationFormState>(
      () =>
        createInitialForm({
          initialGuest,
          initialRoom,
          initialArrival,
          initialDeparture,
        }),
    );

  const [
    selectedGuest,
    setSelectedGuest,
  ] = useState<Guest | null>(
    initialGuest,
  );

  const [
    selectedRoom,
    setSelectedRoom,
  ] = useState<Room | null>(
    initialRoom,
  );

  const [
    roomAvailability,
    setRoomAvailability,
  ] =
    useState<RoomAvailability | null>(
      null,
    );

  const [
    availabilityChecked,
    setAvailabilityChecked,
  ] = useState(false);

  const [
    checkingAvailability,
    setCheckingAvailability,
  ] = useState(false);

  const [
    availabilityError,
    setAvailabilityError,
  ] = useState<ApiError | null>(
    null,
  );

  const [
    errors,
    setErrors,
  ] =
    useState<ReservationFormErrors>(
      {},
    );

  const [
    submitError,
    setSubmitError,
  ] = useState<ApiError | null>(
    null,
  );

  const [
    submitting,
    setSubmitting,
  ] = useState(false);

  /**
   * An availability result becomes stale whenever a field affecting inventory
   * eligibility changes.
   */
  useEffect(() => {
    setAvailabilityChecked(
      false,
    );

    setRoomAvailability(
      null,
    );

    setAvailabilityError(
      null,
    );
  }, [
    form.roomId,
    form.arrival,
    form.departure,
    form.adults,
    form.children,
  ]);

  /**
   * A room selected under one property must not carry into another property.
   */
  useEffect(() => {
    setSelectedRoom(null);

    setForm(
      (current) => ({
        ...current,
        roomId: null,
      }),
    );

    setAvailabilityChecked(
      false,
    );

    setRoomAvailability(
      null,
    );
  }, [selectedPropertyId]);

  const updateField = <
    K extends keyof ReservationFormState,
  >(
    field: K,
    value:
      ReservationFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        [field]: value,
      }),
    );

    setSubmitError(null);

    if (
      field === "guestId" ||
      field === "roomId" ||
      field === "arrival" ||
      field === "departure" ||
      field === "adults" ||
      field === "children"
    ) {
      setErrors(
        (current) => ({
          ...current,
          [field]: undefined,
        }),
      );
    }
  };

  const handleGuestChange = (
    guest: Guest | null,
  ) => {
    setSelectedGuest(guest);

    updateField(
      "guestId",
      guest?.id ?? null,
    );
  };

  const handleRoomChange = (
    room: Room | null,
  ) => {
    setSelectedRoom(room);

    updateField(
      "roomId",
      room?.id ?? null,
    );
  };

  const checkAvailability =
    async (): Promise<boolean> => {
      if (!selectedPropertyId) {
        setAvailabilityError(
          localError(
            "Select a property before checking availability.",
          ),
        );

        return false;
      }

      const validation =
        validateAvailabilityFields(
          form,
        );

      setErrors(
        (current) => ({
          ...current,
          ...validation,
        }),
      );

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return false;
      }

      setCheckingAvailability(
        true,
      );

      setAvailabilityError(
        null,
      );

      setAvailabilityChecked(
        false,
      );

      setRoomAvailability(
        null,
      );

      try {
        const result =
          await availabilityApi.search(
            selectedPropertyId,
            {
              from:
                dateInputToISOString(
                  form.arrival,
                  "arrival",
                ),

              to:
                dateInputToISOString(
                  form.departure,
                  "departure",
                ),

              adults:
                Number(
                  form.adults,
                ),

              children:
                Number(
                  form.children ||
                    "0",
                ),

              rooms: 1,

              room_type:
                selectedRoom
                  ?.room_type_id,
            },
          );

        const matchingRoom =
          result.available_rooms.find(
            (room) =>
              room.room_id ===
              form.roomId,
          ) ??
          null;

        setRoomAvailability(
          matchingRoom,
        );

        setAvailabilityChecked(
          true,
        );

        if (
          !matchingRoom ||
          normalizeStatus(
            matchingRoom.status,
          ) !== "AVAILABLE"
        ) {
          setAvailabilityError(
            localError(
              matchingRoom
                ?.unavailable_reason ||
                "The selected room is not available for this stay period.",
            ),
          );

          return false;
        }

        return true;
      } catch (error) {
        setAvailabilityError(
          normalizeApiError(
            error,
          ),
        );

        return false;
      } finally {
        setCheckingAvailability(
          false,
        );
      }
    };

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      if (
        submitting ||
        !selectedPropertyId
      ) {
        return;
      }

      const validation =
        validateReservationForm(
          form,
        );

      setErrors(
        validation,
      );

      setSubmitError(null);

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      let available =
        availabilityChecked &&
        normalizeStatus(
          roomAvailability?.status,
        ) === "AVAILABLE";

      if (!available) {
        available =
          await checkAvailability();
      }

      if (!available) {
        return;
      }

      setSubmitting(true);

      try {
        const reservation =
          await reservationsApi.create(
            selectedPropertyId,
            toCreateInput(
              form,
            ),
          );

        onSaved?.(
          reservation,
        );
      } catch (error) {
        setSubmitError(
          normalizeApiError(
            error,
          ),
        );
      } finally {
        setSubmitting(false);
      }
    };

  const nights =
    useMemo(
      () =>
        calculateNights(
          form.arrival,
          form.departure,
        ),
      [
        form.arrival,
        form.departure,
      ],
    );

  if (!selectedPropertyId) {
    return (
      <div
        className="reservation-form__warning"
        role="status"
      >
        Select a property before creating a reservation.
      </div>
    );
  }

  return (
    <form
      className="reservation-form"
      onSubmit={
        handleSubmit
      }
      noValidate
    >
      {submitError ? (
        <FormError
          title="Unable to create reservation"
          error={
            submitError
          }
        />
      ) : null}

      <section className="reservation-form__section">
        <div className="reservation-form__section-heading">
          <h3>
            Guest and room
          </h3>

          <p>
            Select an existing guest and the room requested for this booking.
          </p>
        </div>

        <div className="reservation-form__grid reservation-form__grid--2">
          <GuestSelector
            value={
              form.guestId
            }
            required
            error={
              errors.guestId
            }
            onChange={
              handleGuestChange
            }
          />

          <RoomSelector
            value={
              form.roomId
            }
            required
            error={
              errors.roomId
            }
            description="Operational room status does not replace date-range availability validation."
            onChange={
              handleRoomChange
            }
          />
        </div>

        {selectedGuest ||
        selectedRoom ? (
          <div className="reservation-form__selection-summary">
            {selectedGuest ? (
              <span>
                Guest selected:{" "}
                <strong>
                  {[
                    selectedGuest
                      .first_name,
                    selectedGuest
                      .last_name,
                  ]
                    .filter(Boolean)
                    .join(" ")}
                </strong>
              </span>
            ) : null}

            {selectedRoom ? (
              <span>
                Room selected:{" "}
                <strong>
                  {
                    selectedRoom.number
                  }
                </strong>
              </span>
            ) : null}
          </div>
        ) : null}
      </section>

      <section className="reservation-form__section">
        <div className="reservation-form__section-heading">
          <h3>
            Stay details
          </h3>

          <p>
            Choose the stay period, occupancy, and booking source.
          </p>
        </div>

        <div className="reservation-form__grid reservation-form__grid--3">
          <Input
            type="date"
            label="Arrival"
            required
            value={
              form.arrival
            }
            error={
              errors.arrival
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "arrival",
                event.target
                  .value,
              );
            }}
          />

          <Input
            type="date"
            label="Departure"
            required
            value={
              form.departure
            }
            error={
              errors.departure
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "departure",
                event.target
                  .value,
              );
            }}
          />

          <div className="reservation-form__nights">
            <span>
              Stay length
            </span>

            <strong>
              {nights === null
                ? "—"
                : `${nights} ${
                    nights === 1
                      ? "night"
                      : "nights"
                  }`}
            </strong>
          </div>

          <Input
            type="number"
            label="Adults"
            min={1}
            step={1}
            required
            value={
              form.adults
            }
            error={
              errors.adults
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "adults",
                event.target
                  .value,
              );
            }}
          />

          <Input
            type="number"
            label="Children"
            min={0}
            step={1}
            value={
              form.children
            }
            error={
              errors.children
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "children",
                event.target
                  .value,
              );
            }}
          />

          <Select
            label="Booking source"
            value={
              form.source
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "source",
                event.target
                  .value,
              );
            }}
          >
            <option value="DIRECT">
              Direct
            </option>

            <option value="PHONE">
              Phone
            </option>

            <option value="EMAIL">
              Email
            </option>

            <option value="WALK_IN">
              Walk in
            </option>

            <option value="ONLINE">
              Online
            </option>

            <option value="AGENT">
              Agent
            </option>

            <option value="OTHER">
              Other
            </option>
          </Select>
        </div>
      </section>

      <section className="reservation-form__section">
        <div className="reservation-form__section-heading">
          <h3>
            Special requests
          </h3>

          <p>
            Record booking-relevant requests only. Avoid unnecessary sensitive
            personal information.
          </p>
        </div>

        <label className="reservation-form__textarea-field">
          <span className="field__label">
            Requests
          </span>

          <textarea
            className="reservation-form__textarea"
            rows={4}
            value={
              form.specialRequests
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "specialRequests",
                event.target
                  .value,
              );
            }}
          />
        </label>
      </section>

      <AvailabilityPanel
        checked={
          availabilityChecked
        }
        checking={
          checkingAvailability
        }
        availability={
          roomAvailability
        }
        error={
          availabilityError
        }
        onCheck={() => {
          void checkAvailability();
        }}
      />

      <div className="reservation-form__actions">
        {onCancel ? (
          <Button
            type="button"
            variant="secondary"
            disabled={
              submitting ||
              checkingAvailability
            }
            onClick={
              onCancel
            }
          >
            Cancel
          </Button>
        ) : null}

        <Button
          type="submit"
          loading={
            submitting
          }
          loadingLabel="Creating reservation…"
          disabled={
            checkingAvailability
          }
        >
          {submitLabel}
        </Button>
      </div>
    </form>
  );
}

function AvailabilityPanel({
  checked,
  checking,
  availability,
  error,
  onCheck,
}: {
  checked: boolean;

  checking: boolean;

  availability:
    RoomAvailability | null;

  error:
    ApiError | null;

  onCheck: () => void;
}) {
  const available =
    checked &&
    normalizeStatus(
      availability?.status,
    ) === "AVAILABLE";

  return (
    <section
      className={[
        "reservation-form__availability",

        available
          ? "reservation-form__availability--success"
          : "",

        error
          ? "reservation-form__availability--error"
          : "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      <div>
        <strong>
          Availability
        </strong>

        <p>
          {available
            ? "The selected room is currently available for this stay."
            : error
              ? error.message
              : "Check the selected room against the requested stay period before creating the reservation."}
        </p>

        {availability
          ?.total_price ? (
          <p>
            Quoted stay total:{" "}

            <strong>
              {formatMoney(
                availability.total_price,
              )}
            </strong>
          </p>
        ) : null}

        {error?.requestId ? (
          <p className="reservation-form__reference">
            Reference:{" "}

            <code>
              {
                error.requestId
              }
            </code>
          </p>
        ) : null}
      </div>

      <Button
        type="button"
        variant={
          available
            ? "secondary"
            : "primary"
        }
        size="sm"
        loading={
          checking
        }
        loadingLabel="Checking…"
        onClick={
          onCheck
        }
      >
        {available
          ? "Check again"
          : "Check availability"}
      </Button>
    </section>
  );
}

function FormError({
  title,
  error,
}: {
  title: string;

  error: ApiError;
}) {
  return (
    <div
      className="reservation-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        {title}
      </strong>

      <div>
        {error.message}
      </div>

      {error.requestId ? (
        <div className="reservation-form__reference">
          Reference:{" "}

          <code>
            {error.requestId}
          </code>
        </div>
      ) : null}
    </div>
  );
}

function validateReservationForm(
  form: ReservationFormState,
): ReservationFormErrors {
  return {
    ...validateAvailabilityFields(
      form,
    ),

    ...(
      form.guestId
        ? {}
        : {
            guestId:
              "Select a guest.",
          }
    ),
  };
}

function validateAvailabilityFields(
  form: ReservationFormState,
): ReservationFormErrors {
  const errors:
    ReservationFormErrors = {};

  if (!form.roomId) {
    errors.roomId =
      "Select a room.";
  }

  const arrival =
    parseDateInput(
      form.arrival,
    );

  const departure =
    parseDateInput(
      form.departure,
    );

  if (!arrival) {
    errors.arrival =
      "Arrival date is required.";
  }

  if (!departure) {
    errors.departure =
      "Departure date is required.";
  }

  if (
    arrival &&
    departure &&
    departure.getTime() <=
      arrival.getTime()
  ) {
    errors.departure =
      "Departure must be after arrival.";
  }

  const adults =
    Number(form.adults);

  if (
    !Number.isInteger(
      adults,
    ) ||
    adults < 1
  ) {
    errors.adults =
      "Adults must be at least 1.";
  }

  const children =
    Number(
      form.children ||
      "0",
    );

  if (
    !Number.isInteger(
      children,
    ) ||
    children < 0
  ) {
    errors.children =
      "Children cannot be negative.";
  }

  return errors;
}

function toCreateInput(
  form: ReservationFormState,
): CreateReservationInput {
  if (
    !form.guestId ||
    !form.roomId
  ) {
    throw new Error(
      "Guest and room are required.",
    );
  }

  return {
    guest_id:
      form.guestId,

    room_id:
      form.roomId,

    arrival_at:
      dateInputToISOString(
        form.arrival,
        "arrival",
      ),

    departure_at:
      dateInputToISOString(
        form.departure,
        "departure",
      ),

    adults:
      Number(form.adults),

    children:
      Number(
        form.children ||
        "0",
      ),

    source:
      form.source,

    special_requests:
      emptyToUndefined(
        form.specialRequests,
      ),

    idempotency_key:
      createIdempotencyKey(),
  };
}

function createInitialForm({
  initialGuest,
  initialRoom,
  initialArrival,
  initialDeparture,
}: {
  initialGuest:
    Guest | null;

  initialRoom:
    Room | null;

  initialArrival?:
    string;

  initialDeparture?:
    string;
}): ReservationFormState {
  const defaultDates =
    defaultStayDates();

  return {
    guestId:
      initialGuest?.id ??
      null,

    roomId:
      initialRoom?.id ??
      null,

    arrival:
      initialArrival ??
      defaultDates.arrival,

    departure:
      initialDeparture ??
      defaultDates.departure,

    adults: "1",

    children: "0",

    source: "DIRECT",

    specialRequests: "",
  };
}

function defaultStayDates() {
  const arrival =
    new Date();

  const departure =
    new Date(arrival);

  departure.setDate(
    departure.getDate() + 1,
  );

  return {
    arrival:
      toDateInputValue(
        arrival,
      ),

    departure:
      toDateInputValue(
        departure,
      ),
  };
}

function calculateNights(
  arrivalValue: string,
  departureValue: string,
): number | null {
  const arrival =
    parseDateInput(
      arrivalValue,
    );

  const departure =
    parseDateInput(
      departureValue,
    );

  if (
    !arrival ||
    !departure ||
    departure.getTime() <=
      arrival.getTime()
  ) {
    return null;
  }

  return Math.round(
    (
      departure.getTime() -
      arrival.getTime()
    ) /
      86_400_000,
  );
}

function dateInputToISOString(
  value: string,
  type:
    | "arrival"
    | "departure",
): string {
  const date =
    parseDateInput(value);

  if (!date) {
    throw new Error(
      `A valid ${type} date is required.`,
    );
  }

  date.setHours(
    type === "arrival"
      ? 15
      : 11,
    0,
    0,
    0,
  );

  return date.toISOString();
}

function parseDateInput(
  value: string,
): Date | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})$/.exec(
      value,
    );

  if (!match) {
    return null;
  }

  const year =
    Number(match[1]);

  const month =
    Number(match[2]);

  const day =
    Number(match[3]);

  const result =
    new Date(
      year,
      month - 1,
      day,
      12,
      0,
      0,
      0,
    );

  if (
    result.getFullYear() !==
      year ||
    result.getMonth() !==
      month - 1 ||
    result.getDate() !==
      day
  ) {
    return null;
  }

  return result;
}

function toDateInputValue(
  date: Date,
): string {
  const year =
    date.getFullYear();

  const month =
    String(
      date.getMonth() + 1,
    ).padStart(
      2,
      "0",
    );

  const day =
    String(
      date.getDate(),
    ).padStart(
      2,
      "0",
    );

  return `${year}-${month}-${day}`;
}

function normalizeStatus(
  status:
    | string
    | null
    | undefined,
): string {
  return (
    status
      ?.trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase() ??
    ""
  );
}

function emptyToUndefined(
  value: string,
): string | undefined {
  const normalized =
    value.trim();

  return normalized ||
    undefined;
}

function createIdempotencyKey():
  string {
  if (
    typeof crypto !==
      "undefined" &&
    "randomUUID" in crypto
  ) {
    return crypto.randomUUID();
  }

  return [
    "reservation",
    Date.now(),
    Math.random()
      .toString(36)
      .slice(2),
  ].join("-");
}

function localError(
  message: string,
): ApiError {
  return normalizeApiError(
    new Error(message),
  );
}
