import {
  useEffect,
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
  Modal,
} from "@/components/ui/Modal";

import {
  GuestSelector,
} from "@/features/guests/GuestSelector";

import type {
  Guest,
} from "@/features/guests/types";

import type {
  Reservation,
} from "@/features/reservations/types";

import {
  reservationDisplayReference,
  reservationGuestName,
  reservationRoomName,
} from "@/features/reservations/types";

import {
  RoomSelector,
} from "@/features/rooms/RoomSelector";

import type {
  Room,
} from "@/features/rooms/types";

import {
  staysApi,
} from "@/features/stays/api";

import type {
  Stay,
} from "@/features/stays/types";

import {
  useProperty,
} from "@/hooks/useProperty";

import {
  formatDateTime,
} from "@/lib/date";

export interface CheckInModalProps {
  open: boolean;

  onClose: () => void;

  /**
   * Optional reservation that initiated the check-in workflow.
   *
   * The modal can also support a direct/walk-in stay when reservation is null.
   */
  reservation?: Reservation | null;

  onCheckedIn?: (
    stay: Stay,
  ) => void;
}

interface CheckInFormState {
  guestId:
    string | null;

  roomId:
    string | null;

  checkedInAt: string;

  notes: string;
}

interface CheckInErrors {
  guestId?: string;

  roomId?: string;

  checkedInAt?: string;
}

export function CheckInModal({
  open,
  onClose,
  reservation = null,
  onCheckedIn,
}: CheckInModalProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [form, setForm] =
    useState<CheckInFormState>(
      () =>
        initialForm(
          reservation,
        ),
    );

  const [
    errors,
    setErrors,
  ] = useState<CheckInErrors>(
    {},
  );

  const [
    error,
    setError,
  ] = useState<ApiError | null>(
    null,
  );

  const [
    submitting,
    setSubmitting,
  ] = useState(false);

  /**
   * Reset the modal whenever a different reservation is selected or the modal
   * is reopened.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      initialForm(
        reservation,
      ),
    );

    setErrors({});
    setError(null);
  }, [
    open,
    reservation?.id,
  ]);

  /**
   * Property changes invalidate a pending check-in.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      initialForm(
        null,
      ),
    );

    setErrors({});
    setError(null);
  }, [
    open,
    selectedPropertyId,
  ]);

  const updateField = <
    K extends keyof CheckInFormState,
  >(
    field: K,
    value:
      CheckInFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        value,
      }),
    );

    setError(null);

    if (
      field === "guestId" ||
      field === "roomId" ||
      field ===
        "checkedInAt"
    ) {
      setErrors(
        (current) => ({
          ...current,
          undefined,
        }),
      );
    }
  };

  const handleGuestChange = (
    guest: Guest | null,
  ) => {
    updateField(
      "guestId",
      guest?.id ?? null,
    );
  };

  const handleRoomChange = (
    room: Room | null,
  ) => {
    updateField(
      "roomId",
      room?.id ?? null,
    );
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
        validateCheckIn(
          form,
        );

      setErrors(
        validation,
      );

      setError(null);

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      if (
        !form.guestId ||
        !form.roomId
      ) {
        return;
      }

      setSubmitting(true);

      try {
        const stay =
          await staysApi.checkIn(
            selectedPropertyId,
            {
              reservation_id:
                reservation?.id,

              guest_id:
                form.guestId,

              room_id:
                form.roomId,

              checked_in_at:
                localDateTimeToISOString(
                  form.checkedInAt,
                ),

              notes:
                form.notes.trim() ||
                undefined,
            },
          );

        onCheckedIn?.(
          stay,
        );

        onClose();
      } catch (caught) {
        setError(
          normalizeApiError(
            caught,
          ),
        );
      } finally {
        setSubmitting(false);
      }
    };

  const handleClose = () => {
    if (submitting) {
      return;
    }

    onClose();
  };

  return (
    <Modal
      open={open}
      title={
        reservation
          ? "Check in reservation"
          : "Check in guest"
      }
      description={
        reservation
          ? "Start the operational stay for this confirmed reservation."
          : "Start a direct stay for a guest."
      }
      size="lg"
      closeDisabled={
        submitting
      }
      onClose={
        handleClose
      }
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={
              submitting
            }
            onClick={
              handleClose
            }
          >
            Cancel
          </Button>

          <Button
            type="submit"
            form="check-in-form"
            loading={
              submitting
            }
            loadingLabel="Checking in…"
            disabled={
              !selectedPropertyId
            }
          >
            Check in guest
          </Button>
        </>
      }
    >
      <form
        id="check-in-form"
        className="check-in-form"
        onSubmit={
          handleSubmit
        }
        noValidate
      >
        {reservation ? (
          <ReservationSummary
            reservation={
              reservation
            }
          />
        ) : null}

        {!selectedPropertyId ? (
          <div
            className="check-in-form__warning"
            role="status"
          >
            Select a property before checking in a guest.
          </div>
        ) : null}

        {error ? (
          <CheckInError
            error={error}
          />
        ) : null}

        <section className="check-in-form__section">
          <div className="check-in-form__heading">
            <h3>
              Occupancy
            </h3>

            <p>
              Verify the guest and physical room that will become the active
              stay.
            </p>
          </div>

          <div className="check-in-form__grid">
            <GuestSelector
              value={
                form.guestId
              }
              required
              disabled={
                submitting
              }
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
              disabled={
                submitting
              }
              error={
                errors.roomId
              }
              description="The backend will revalidate room/property and active-stay constraints."
              onChange={
                handleRoomChange
              }
            />
          </div>
        </section>

        <section className="check-in-form__section">
          <div className="check-in-form__heading">
            <h3>
              Check-in details
            </h3>

            <p>
              Record the actual operational check-in time and any relevant
              front-desk notes.
            </p>
          </div>

          <label className="check-in-form__field">
            <span className="field__label">
              Check-in time

              <span
                className="field__required"
                aria-hidden="true"
              >
                *
              </span>
            </span>

            <input
              type="datetime-local"
              className={[
                "check-in-form__input",

                errors.checkedInAt
                  ? "check-in-form__input--error"
                  : "",
              ]
                .filter(Boolean)
                .join(" ")}
              required
              value={
                form.checkedInAt
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "checkedInAt",
                  event.target
                    .value,
                );
              }}
            />

            {errors.checkedInAt ? (
              <span
                className="field__error"
                role="alert"
              >
                {
                  errors.checkedInAt
                }
              </span>
            ) : null}
          </label>

          <label className="check-in-form__field">
            <span className="field__label">
              Notes
            </span>

            <textarea
              className="check-in-form__textarea"
              rows={4}
              maxLength={2000}
              value={
                form.notes
              }
              disabled={
                submitting
              }
              placeholder="Optional check-in notes"
              onChange={(
                event,
              ) => {
                updateField(
                  "notes",
                  event.target
                    .value,
                );
              }}
            />

            <span className="check-in-form__counter">
              {form.notes.length}
              {" / "}
              2000
            </span>
          </label>
        </section>

        <div className="check-in-form__notice">
          Check-in creates or activates the occupancy workflow. The backend
          remains responsible for validating the reservation lifecycle, guest,
          room, property access, conflicting stays, and any associated room
          state transition.
        </div>
      </form>
    </Modal>
  );
}

function ReservationSummary({
  reservation,
}: {
  reservation: Reservation;
}) {
  return (
    <div className="check-in-form__reservation">
      <div className="check-in-form__reservation-title">
        Reservation{" "}

        <strong>
          {reservationDisplayReference(
            reservation,
          )}
        </strong>
      </div>

      <div className="check-in-form__reservation-grid">
        <ReservationValue
          label="Guest"
          value={
            reservationGuestName(
              reservation,
            )
          }
        />

        <ReservationValue
          label="Room"
          value={
            reservationRoomName(
              reservation,
            )
          }
        />

        <ReservationValue
          label="Arrival"
          value={
            formatDateTime(
              reservation.arrival_at,
            )
          }
        />

        <ReservationValue
          label="Departure"
          value={
            formatDateTime(
              reservation.departure_at,
            )
          }
        />
      </div>
    </div>
  );
}

function ReservationValue({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="check-in-form__reservation-value">
      <span>
        {label}
      </span>

      <strong>
        {value || "—"}
      </strong>
    </div>
  );
}

function CheckInError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="check-in-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to check in guest
      </strong>

      <div>
        {checkInErrorMessage(
          error,
        )}
      </div>

      {error.requestId ? (
        <div className="check-in-form__reference">
          Reference:{" "}

          <code>
            {
              error.requestId
            }
          </code>
        </div>
      ) : null}
    </div>
  );
}

function checkInErrorMessage(
  error: ApiError,
): string {
  if (
    error.status === 409
  ) {
    return "The reservation, room, or stay state changed and check-in can no longer proceed as requested. Refresh the related records and try again.";
  }

  if (
    error.status === 403
  ) {
    return "You are not authorized to check in this guest.";
  }

  return error.message;
}

function initialForm(
  reservation:
    | Reservation
    | null
    | undefined,
): CheckInFormState {
  return {
    guestId:
      reservation
        ?.guest_id ??
      reservation
        ?.guest
        ?.id ??
      null,

    roomId:
      reservation
        ?.room_id ??
      reservation
        ?.room
        ?.id ??
      null,

    checkedInAt:
      toLocalDateTimeInput(
        new Date(),
      ),

    notes: "",
  };
}

function validateCheckIn(
  form: CheckInFormState,
): CheckInErrors {
  const errors:
    CheckInErrors = {};

  if (!form.guestId) {
    errors.guestId =
      "Select a guest.";
  }

  if (!form.roomId) {
    errors.roomId =
      "Select a room.";
  }

  if (
    !form.checkedInAt ||
    !parseLocalDateTime(
      form.checkedInAt,
    )
  ) {
    errors.checkedInAt =
      "Enter a valid check-in time.";
  }

  return errors;
}

function localDateTimeToISOString(
  value: string,
): string {
  const date =
    parseLocalDateTime(
      value,
    );

  if (!date) {
    throw new Error(
      "A valid check-in time is required.",
    );
  }

  return date.toISOString();
}

function parseLocalDateTime(
  value: string,
): Date | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(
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

  const hour =
    Number(match[4]);

  const minute =
    Number(match[5]);

  const result =
    new Date(
      year,
      month - 1,
      day,
      hour,
      minute,
      0,
      0,
    );

  if (
    result.getFullYear() !==
      year ||
    result.getMonth() !==
      month - 1 ||
    result.getDate() !==
      day ||
    result.getHours() !==
      hour ||
    result.getMinutes() !==
      minute
  ) {
    return null;
  }

  return result;
}

function toLocalDateTimeInput(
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

  const hour =
    String(
      date.getHours(),
    ).padStart(
      2,
      "0",
    );

  const minute =
    String(
      date.getMinutes(),
    ).padStart(
      2,
      "0",
    );

  return `${year}-${month}-${day}T${hour}:${minute}`;
}
