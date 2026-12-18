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
  staysApi,
} from "@/features/stays/api";

import {
  isInHouseStay,
  stayGuestName,
  stayReservationReference,
  stayRoomName,
  type Stay,
} from "@/features/stays/types";

import {
  useProperty,
} from "@/hooks/useProperty";

import {
  formatDateTime,
} from "@/lib/date";

export interface CheckOutModalProps {
  open: boolean;

  stay:
    Stay | null;

  onClose: () => void;

  /**
   * Receives the authoritative stay returned by the backend after checkout.
   */
  onCheckedOut?: (
    stay: Stay,
  ) => void;
}

interface CheckOutFormState {
  checkedOutAt: string;

  notes: string;
}

interface CheckOutErrors {
  checkedOutAt?: string;
}

export function CheckOutModal({
  open,
  stay,
  onClose,
  onCheckedOut,
}: CheckOutModalProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [form, setForm] =
    useState<CheckOutFormState>(
      createInitialForm,
    );

  const [
    errors,
    setErrors,
  ] = useState<CheckOutErrors>(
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
   * Reset local state whenever a stay is opened for checkout.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      createInitialForm(),
    );

    setErrors({});
    setError(null);
  }, [
    open,
    stay?.id,
  ]);

  /**
   * Changing property invalidates the checkout workflow.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setError(null);
  }, [
    open,
    selectedPropertyId,
  ]);

  const canCheckOut =
    Boolean(
      stay &&
      selectedPropertyId &&
      isInHouseStay(stay),
    );

  const updateField = <
    K extends keyof CheckOutFormState,
  >(
    field: K,
    value:
      CheckOutFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        [field]: value,
      }),
    );

    setError(null);

    if (
      field ===
      "checkedOutAt"
    ) {
      setErrors(
        (current) => ({
          ...current,
          checkedOutAt:
            undefined,
        }),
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
        !stay ||
        !selectedPropertyId ||
        !canCheckOut
      ) {
        return;
      }

      const validation =
        validateCheckOut(
          form,
          stay,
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

      setSubmitting(true);

      try {
        const checkedOut =
          await staysApi.checkOut(
            selectedPropertyId,
            stay.id,
            {
              checked_out_at:
                localDateTimeToISOString(
                  form.checkedOutAt,
                ),

              notes:
                form.notes.trim() ||
                undefined,
            },
          );

        onCheckedOut?.(
          checkedOut,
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

  if (!stay) {
    return (
      <Modal
        open={open}
        title="Check out guest"
        description="No stay was selected."
        onClose={
          handleClose
        }
        footer={
          <Button
            type="button"
            variant="secondary"
            onClick={
              handleClose
            }
          >
            Close
          </Button>
        }
      >
        <div
          className="check-out-form__warning"
          role="status"
        >
          Select an active stay before starting checkout.
        </div>
      </Modal>
    );
  }

  return (
    <Modal
      open={open}
      title="Check out guest?"
      description="Complete the active occupancy workflow and record the actual checkout time."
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
            Keep stay open
          </Button>

          <Button
            type="submit"
            form="check-out-form"
            loading={
              submitting
            }
            loadingLabel="Checking out…"
            disabled={
              !canCheckOut
            }
          >
            Check out guest
          </Button>
        </>
      }
    >
      <form
        id="check-out-form"
        className="check-out-form"
        onSubmit={
          handleSubmit
        }
        noValidate
      >
        <StaySummary
          stay={stay}
        />

        {!selectedPropertyId ? (
          <div
            className="check-out-form__warning"
            role="status"
          >
            Select a property before checking out this guest.
          </div>
        ) : null}

        {!isInHouseStay(
          stay,
        ) ? (
          <div
            className="check-out-form__warning"
            role="status"
          >
            This stay is not currently in an in-house state and cannot be
            checked out from this workflow.
          </div>
        ) : null}

        {error ? (
          <CheckOutError
            error={error}
          />
        ) : null}

        <section className="check-out-form__section">
          <div className="check-out-form__heading">
            <h3>
              Checkout details
            </h3>

            <p>
              Record when the guest actually left the property.
            </p>
          </div>

          <label className="check-out-form__field">
            <span className="field__label">
              Checkout time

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
                "check-out-form__input",

                errors.checkedOutAt
                  ? "check-out-form__input--error"
                  : "",
              ]
                .filter(Boolean)
                .join(" ")}
              required
              value={
                form.checkedOutAt
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "checkedOutAt",
                  event.target
                    .value,
                );
              }}
            />

            {errors.checkedOutAt ? (
              <span
                className="field__error"
                role="alert"
              >
                {
                  errors.checkedOutAt
                }
              </span>
            ) : null}
          </label>

          <label className="check-out-form__field">
            <span className="field__label">
              Checkout notes
            </span>

            <span className="field__description">
              Optional operational notes for the completed stay.
            </span>

            <textarea
              className="check-out-form__textarea"
              rows={4}
              maxLength={2000}
              value={
                form.notes
              }
              disabled={
                submitting
              }
              placeholder="Optional checkout notes"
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

            <span className="check-out-form__counter">
              {form.notes.length}
              {" / "}
              2000
            </span>
          </label>
        </section>

        <div className="check-out-form__notice">
          Checkout completes the occupancy lifecycle. The backend remains
          responsible for coordinating room state, housekeeping requirements,
          billing, audit history, and any other downstream effects.
        </div>
      </form>
    </Modal>
  );
}

function StaySummary({
  stay,
}: {
  stay: Stay;
}) {
  return (
    <div className="check-out-form__summary">
      <SummaryItem
        label="Guest"
        value={
          stayGuestName(
            stay,
          )
        }
      />

      <SummaryItem
        label="Room"
        value={
          stayRoomName(
            stay,
          )
        }
      />

      <SummaryItem
        label="Reservation"
        value={
          stayReservationReference(
            stay,
          )
        }
      />

      <SummaryItem
        label="Checked in"
        value={
          formatDateTime(
            stay.checked_in_at,
          )
        }
      />

      <SummaryItem
        label="Expected departure"
        value={
          formatDateTime(
            stay.expected_departure_at,
          )
        }
      />

      <SummaryItem
        label="Stay status"
        value={
          displayStatus(
            stay.status,
          )
        }
      />
    </div>
  );
}

function SummaryItem({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="check-out-form__summary-item">
      <span>
        {label}
      </span>

      <strong>
        {value || "—"}
      </strong>
    </div>
  );
}

function CheckOutError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="check-out-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to check out guest
      </strong>

      <div>
        {checkOutErrorMessage(
          error,
        )}
      </div>

      {error.requestId ? (
        <div className="check-out-form__reference">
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

function checkOutErrorMessage(
  error: ApiError,
): string {
  if (
    error.status === 409
  ) {
    return "The stay changed or can no longer be checked out in its current state. Refresh the stay and try again.";
  }

  if (
    error.status === 403
  ) {
    return "You are not authorized to check out this guest.";
  }

  return error.message;
}

function validateCheckOut(
  form: CheckOutFormState,
  stay: Stay,
): CheckOutErrors {
  const errors:
    CheckOutErrors = {};

  const checkedOut =
    parseLocalDateTime(
      form.checkedOutAt,
    );

  if (!checkedOut) {
    errors.checkedOutAt =
      "Enter a valid checkout time.";

    return errors;
  }

  if (stay.checked_in_at) {
    const checkedIn =
      new Date(
        stay.checked_in_at,
      );

    if (
      !Number.isNaN(
        checkedIn.getTime(),
      ) &&
      checkedOut.getTime() <
        checkedIn.getTime()
    ) {
      errors.checkedOutAt =
        "Checkout cannot be before check-in.";
    }
  }

  return errors;
}

function createInitialForm():
  CheckOutFormState {
  return {
    checkedOutAt:
      toLocalDateTimeInput(
        new Date(),
      ),

    notes: "",
  };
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
      "A valid checkout time is required.",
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

function displayStatus(
  status: string,
): string {
  const normalized =
    status
      .trim()
      .replace(
        /[\s-]+/g,
        "_",
      )
      .toUpperCase();

  if (!normalized) {
    return "Unknown";
  }

  return normalized
    .replace(
      /_/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /^./,
      (character) =>
        character.toUpperCase(),
    );
}
