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
  Modal,
} from "@/components/ui/Modal";

import {
  reservationsApi,
} from "@/features/reservations/api";

import {
  normalizeReservationStatus,
  reservationDisplayReference,
  reservationGuestName,
  type Reservation,
} from "@/features/reservations/types";

import {
  useProperty,
} from "@/hooks/useProperty";

import {
  formatDate,
} from "@/lib/date";

export interface CancelReservationModalProps {
  open: boolean;

  reservation:
    Reservation | null;

  onClose: () => void;

  /**
   * Called with the authoritative reservation returned by the backend after
   * successful cancellation.
   */
  onCancelled?: (
    reservation:
      Reservation,
  ) => void;
}

export function CancelReservationModal({
  open,
  reservation,
  onClose,
  onCancelled,
}: CancelReservationModalProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [reason, setReason] =
    useState("");

  const [
    cancelling,
    setCancelling,
  ] = useState(false);

  const [
    error,
    setError,
  ] = useState<ApiError | null>(
    null,
  );

  /**
   * Start every cancellation attempt with clean local state.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setReason("");
    setError(null);
  }, [
    open,
    reservation?.id,
  ]);

  const status =
    normalizeReservationStatus(
      reservation?.status,
    );

  const canCancel =
    Boolean(
      reservation &&
      selectedPropertyId &&
      isCancellableStatus(
        status,
      ),
    );

  const unavailableReason =
    useMemo(
      () =>
        cancellationUnavailableReason(
          status,
          selectedPropertyId,
          reservation,
        ),
      [
        reservation,
        selectedPropertyId,
        status,
      ],
    );

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      if (
        cancelling ||
        !reservation ||
        !selectedPropertyId ||
        !canCancel
      ) {
        return;
      }

      setCancelling(true);
      setError(null);

      try {
        const cancelled =
          await reservationsApi.cancel(
            selectedPropertyId,
            reservation.id,
            {
              reason:
                reason.trim() ||
                undefined,
            },
          );

        onCancelled?.(
          cancelled,
        );

        setReason("");
        onClose();
      } catch (caught) {
        setError(
          normalizeApiError(
            caught,
          ),
        );
      } finally {
        setCancelling(false);
      }
    };

  if (!reservation) {
    return (
      <Modal
        open={open}
        title="Cancel reservation"
        description="No reservation was selected."
        onClose={onClose}
        footer={
          <Button
            type="button"
            variant="secondary"
            onClick={onClose}
          >
            Close
          </Button>
        }
      >
        <div
          className="cancel-reservation__warning"
          role="status"
        >
          Select a reservation before starting the cancellation workflow.
        </div>
      </Modal>
    );
  }

  return (
    <Modal
      open={open}
      title="Cancel reservation?"
      description="Cancellation is a reservation lifecycle operation and may release inventory or trigger downstream business workflows."
      size="md"
      onClose={onClose}
      closeDisabled={
        cancelling
      }
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={
              cancelling
            }
            onClick={
              onClose
            }
          >
            Keep reservation
          </Button>

          <Button
            type="submit"
            form="cancel-reservation-form"
            variant="danger"
            loading={
              cancelling
            }
            loadingLabel="Cancelling…"
            disabled={
              !canCancel
            }
          >
            Cancel reservation
          </Button>
        </>
      }
    >
      <form
        id="cancel-reservation-form"
        className="cancel-reservation"
        onSubmit={
          handleSubmit
        }
      >
        <div className="cancel-reservation__summary">
          <SummaryRow
            label="Reservation"
            value={
              reservationDisplayReference(
                reservation,
              )
            }
          />

          <SummaryRow
            label="Guest"
            value={
              reservationGuestName(
                reservation,
              )
            }
          />

          <SummaryRow
            label="Arrival"
            value={
              formatDate(
                reservation.arrival_at,
              )
            }
          />

          <SummaryRow
            label="Departure"
            value={
              formatDate(
                reservation.departure_at,
              )
            }
          />

          <SummaryRow
            label="Current status"
            value={
              displayStatus(
                reservation.status,
              )
            }
          />
        </div>

        {unavailableReason ? (
          <div
            className="cancel-reservation__warning"
            role="status"
          >
            {
              unavailableReason
            }
          </div>
        ) : (
          <>
            <label className="cancel-reservation__reason">
              <span className="field__label">
                Cancellation reason
              </span>

              <span className="field__description">
                Optional. Record a concise operational reason that is appropriate
                for staff and audit history.
              </span>

              <textarea
                className="cancel-reservation__textarea"
                rows={4}
                maxLength={1000}
                value={reason}
                disabled={
                  cancelling
                }
                placeholder="Reason for cancellation"
                onChange={(
                  event,
                ) => {
                  setReason(
                    event.target
                      .value,
                  );

                  setError(null);
                }}
              />

              <span className="cancel-reservation__counter">
                {reason.length}
                {" / "}
                1000
              </span>
            </label>

            <div className="cancel-reservation__notice">
              The backend remains responsible for validating whether this
              reservation can be cancelled and for coordinating any inventory,
              billing, payment, notification, or audit effects.
            </div>
          </>
        )}

        {error ? (
          <CancellationError
            error={error}
          />
        ) : null}
      </form>
    </Modal>
  );
}

function SummaryRow({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="cancel-reservation__summary-row">
      <span>
        {label}
      </span>

      <strong>
        {value || "—"}
      </strong>
    </div>
  );
}

function CancellationError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="cancel-reservation__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to cancel reservation
      </strong>

      <div>
        {cancellationErrorMessage(
          error,
        )}
      </div>

      {error.requestId ? (
        <div className="cancel-reservation__reference">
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

function cancellationErrorMessage(
  error: ApiError,
): string {
  if (
    error.status === 409
  ) {
    return "The reservation changed or can no longer be cancelled in its current state. Refresh the reservation and try again.";
  }

  if (
    error.status === 403
  ) {
    return "You are not authorized to cancel this reservation.";
  }

  return error.message;
}

function isCancellableStatus(
  status: string,
): boolean {
  return (
    status === "PENDING" ||
    status === "CONFIRMED"
  );
}

function cancellationUnavailableReason(
  status: string,
  propertyId:
    | string
    | null,
  reservation:
    | Reservation
    | null,
): string | null {
  if (!propertyId) {
    return "Select a property before cancelling a reservation.";
  }

  if (!reservation) {
    return "No reservation is selected.";
  }

  switch (status) {
    case "CANCELLED":
      return "This reservation is already cancelled.";

    case "CHECKED_IN":
      return "This reservation has already entered the stay workflow. Manage the active stay instead of cancelling the booking.";

    case "CHECKED_OUT":
      return "This reservation has already completed its stay.";

    case "NO_SHOW":
      return "This reservation is already recorded as a no-show.";

    case "PENDING":
    case "CONFIRMED":
      return null;

    default:
      return "This reservation cannot be cancelled from its current state.";
  }
}

function displayStatus(
  status: string,
): string {
  const normalized =
    normalizeReservationStatus(
      status,
    );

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
