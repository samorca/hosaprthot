import {
  Badge,
  StatusBadge,
} from "@/components/ui/Badge";

import {
  Card,
  CardBody,
  CardHeader,
} from "@/components/ui/Card";

import {
  normalizeReservationStatus,
  reservationDisplayReference,
  reservationGuestName,
  reservationRoomName,
  type Reservation,
} from "@/features/reservations/types";

import {
  formatDate,
  formatDateTime,
} from "@/lib/date";

import {
  formatMoney,
} from "@/lib/money";

export interface ReservationDetailsProps {
  reservation: Reservation;

  /**
   * Compact mode is useful when rendering inside a Modal.
   */
  compact?: boolean;

  className?: string;
}

export function ReservationDetails({
  reservation,
  compact = false,
  className,
}: ReservationDetailsProps) {
  const classes = [
    "reservation-details",

    compact
      ? "reservation-details--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  const nights =
    calculateNights(
      reservation.arrival_at,
      reservation.departure_at,
    );

  return (
    <div className={classes}>
      <section className="reservation-details__hero">
        <div className="reservation-details__identity">
          <div className="reservation-details__eyebrow">
            Reservation
          </div>

          <div className="reservation-details__reference">
            {reservationDisplayReference(
              reservation,
            )}
          </div>

          <div className="reservation-details__badges">
            <StatusBadge
              status={
                reservation.status
              }
            />

            {reservation.source ? (
              <Badge variant="neutral">
                {displayEnum(
                  reservation.source,
                )}
              </Badge>
            ) : null}
          </div>
        </div>

        {reservation.total_price ? (
          <div className="reservation-details__total">
            <span>
              Booked total
            </span>

            <strong>
              {formatMoney(
                reservation.total_price,
              )}
            </strong>
          </div>
        ) : null}
      </section>

      <div className="reservation-details__grid">
        <Card>
          <CardHeader
            title="Guest"
            description="Guest attached to this reservation."
          />

          <CardBody>
            <DetailValue
              label="Name"
              value={
                reservationGuestName(
                  reservation,
                )
              }
            />

            {reservation.guest
              ?.email ? (
              <DetailValue
                label="Email"
                value={
                  reservation.guest
                    .email
                }
              />
            ) : null}

            {reservation.guest
              ?.phone ? (
              <DetailValue
                label="Phone"
                value={
                  reservation.guest
                    .phone
                }
              />
            ) : null}

            {reservation.guest
              ?.travel_from_country ? (
              <DetailValue
                label="Traveling from"
                value={
                  reservation.guest
                    .travel_from_country
                }
              />
            ) : null}

            {reservation.guest
              ?.travel_to_country ? (
              <DetailValue
                label="Traveling to"
                value={
                  reservation.guest
                    .travel_to_country
                }
              />
            ) : null}

          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title="Room"
            description="Room currently assigned to this reservation."
          />

          <CardBody>
            <DetailValue
              label="Room"
              value={
                reservationRoomName(
                  reservation,
                )
              }
            />

            {reservation.room
              ?.room_type ? (
              <DetailValue
                label="Room type"
                value={
                  reservation.room
                    .room_type
                }
              />
            ) : null}

          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader
          title="Stay"
          description="Planned dates and occupancy for the booking."
        />

        <CardBody>
          <div className="reservation-details__stay-grid">
            <StayDate
              label="Arrival"
              value={
                reservation.arrival_at
              }
            />

            <StayDate
              label="Departure"
              value={
                reservation.departure_at
              }
            />

            <div className="reservation-details__stay-stat">
              <span>
                Length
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

            <div className="reservation-details__stay-stat">
              <span>
                Adults
              </span>

              <strong>
                {reservation.adults ??
                  "—"}
              </strong>
            </div>

            <div className="reservation-details__stay-stat">
              <span>
                Children
              </span>

              <strong>
                {reservation.children ??
                  0}
              </strong>
            </div>
          </div>
        </CardBody>
      </Card>

      {reservation.total_price ? (
        <Card>
          <CardHeader
            title="Booked pricing"
            description="Financial amount captured by this reservation."
          />

          <CardBody>
            <div className="reservation-details__pricing">
              <div>
                <span>
                  Reservation total
                </span>

                <strong>
                  {formatMoney(
                    reservation.total_price,
                  )}
                </strong>
              </div>

              <div>
                <span>
                  Currency
                </span>

                <strong>
                  {reservation
                    .total_price
                    .currency
                    .trim()
                    .toUpperCase()}
                </strong>
              </div>
            </div>

            <p className="reservation-details__pricing-note">
              This is the amount represented by the reservation. Billing,
              invoice balances, payment collections, and refunds remain
              separate financial domains.
            </p>
          </CardBody>
        </Card>
      ) : null}

      {reservation.special_requests ||
      reservation.notes ? (
        <Card>
          <CardHeader
            title="Operational notes"
          />

          <CardBody>
            {reservation.special_requests ? (
              <TextDetail
                label="Special requests"
                value={
                  reservation.special_requests
                }
              />
            ) : null}

            {reservation.notes ? (
              <TextDetail
                label="Notes"
                value={
                  reservation.notes
                }
              />
            ) : null}
          </CardBody>
        </Card>
      ) : null}

      <Card variant="subtle">
        <CardHeader
          title="Lifecycle"
          description="Reservation lifecycle timestamps reported by the backend."
        />

        <CardBody>
          <div className="reservation-details__lifecycle">
            <LifecycleItem
              label="Created"
              value={
                reservation.created_at
              }
            />

            <LifecycleItem
              label="Last updated"
              value={
                reservation.updated_at
              }
            />

            <LifecycleItem
              label="Confirmed"
              value={
                reservation.confirmed_at
              }
            />

            <LifecycleItem
              label="Cancelled"
              value={
                reservation.cancelled_at
              }
            />
          </div>
        </CardBody>
      </Card>

      <ReservationStateHint
        reservation={
          reservation
        }
      />
    </div>
  );
}

function DetailValue({
  label,
  value,
  code = false,
}: {
  label: string;

  value:
    | string
    | null
    | undefined;

  code?: boolean;
}) {
  return (
    <div className="reservation-details__row">
      <span>
        {label}
      </span>

      {code ? (
        <code>
          {value || "—"}
        </code>
      ) : (
        <strong>
          {value || "—"}
        </strong>
      )}
    </div>
  );
}

function StayDate({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="reservation-details__stay-stat">
      <span>
        {label}
      </span>

      <strong>
        {formatDate(value)}
      </strong>
    </div>
  );
}

function TextDetail({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="reservation-details__text-detail">
      <strong>
        {label}
      </strong>

      <p>
        {value}
      </p>
    </div>
  );
}

function LifecycleItem({
  label,
  value,
}: {
  label: string;

  value:
    | string
    | null
    | undefined;
}) {
  return (
    <div className="reservation-details__lifecycle-item">
      <span>
        {label}
      </span>

      <strong>
        {value
          ? formatDateTime(
              value,
            )
          : "—"}
      </strong>
    </div>
  );
}

function ReservationStateHint({
  reservation,
}: {
  reservation: Reservation;
}) {
  const status =
    normalizeReservationStatus(
      reservation.status,
    );

  let message:
    string | null = null;

  switch (status) {
    case "PENDING":
      message =
        "This reservation is pending. Confirmation remains a backend-controlled lifecycle transition.";
      break;

    case "CONFIRMED":
      message =
        "This reservation is confirmed. Actual guest occupancy should transition through the stay/check-in workflow.";
      break;

    case "CHECKED_IN":
      message =
        "The guest has checked in. Current occupancy should be managed through the stay workflow.";
      break;

    case "CHECKED_OUT":
      message =
        "The associated stay has completed. Billing, payments, and housekeeping remain separate workflows.";
      break;

    case "CANCELLED":
      message =
        "This reservation has been cancelled.";
      break;

    case "NO_SHOW":
      message =
        "This reservation is recorded as a no-show.";
      break;
  }

  if (!message) {
    return null;
  }

  return (
    <div className="reservation-details__state-hint">
      {message}
    </div>
  );
}

function calculateNights(
  arrivalAt: string,
  departureAt: string,
): number | null {
  const arrival =
    new Date(arrivalAt);

  const departure =
    new Date(
      departureAt,
    );

  if (
    Number.isNaN(
      arrival.getTime(),
    ) ||
    Number.isNaN(
      departure.getTime(),
    ) ||
    departure.getTime() <=
      arrival.getTime()
  ) {
    return null;
  }

  const milliseconds =
    departure.getTime() -
    arrival.getTime();

  return Math.max(
    1,
    Math.round(
      milliseconds /
        86_400_000,
    ),
  );
}

function displayEnum(
  value: string,
): string {
  const normalized =
    value
      .trim()
      .replace(
        /[\s_-]+/g,
        " ",
      )
      .toLowerCase();

  if (!normalized) {
    return "—";
  }

  return (
    normalized
      .charAt(0)
      .toUpperCase() +
    normalized.slice(1)
  );
}
