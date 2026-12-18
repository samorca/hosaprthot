import {
  useEffect,
  useId,
  useMemo,
  useState,
  type FormEvent,
} from "react";

import {
  Link,
  useParams,
  useSearchParams,
} from "react-router-dom";

import { appConfig } from "@/app/config";
import {
  getPublicProperty,
  publicPropertyLocation,
  publicReservationsApi,
  searchPublicAvailability,
  type PublicOffer,
  type PublicProperty,
  type PublicReservation,
} from "@/features/public/api";
import { accommodationPhotoFallback, HomepagePhoto } from "@/features/public/HomepagePhoto";
import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";
import { formatMoney } from "@/lib/money";

const countryCodes = `
  AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ
  CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR
  GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP
  KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ
  NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ
  TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW
`.trim().split(/\s+/);
const countryNames = new Intl.DisplayNames(["en"], { type: "region" });
const countries = countryCodes
  .map((code) => countryNames.of(code) ?? code)
  .sort((a, b) => a.localeCompare(b, "en"));

interface PublicBookingSelection {
  propertyId: string;

  propertySlug: string;

  roomId: string;

  ratePlanId: string;

  ratePlanName: string;

  roomType?: string;

  arrival: string;

  departure: string;

  adults: number;

  children: number;

  rooms: number;
}

interface PublicBookingFormState {
  title: string;

  firstName: string;

  lastName: string;

  email: string;

  phone: string;

  travelFromCountry: string;

  travelToCountry: string;

  specialRequests: string;

  acceptedTerms: boolean;

  acceptedPrivacy: boolean;
}

interface PublicBookingFormErrors {
  firstName?: string;

  lastName?: string;

  email?: string;

  phone?: string;

  travelFromCountry?: string;

  travelToCountry?: string;

  specialRequests?: string;

  acceptedTerms?: string;

  acceptedPrivacy?: string;
}

export function PublicBookingPage() {
  const [
    searchParams,
  ] = useSearchParams();
  const routeParams = useParams<{ propertySlug?: string }>();
  const propertySlug = resolvePropertySlug(routeParams.propertySlug);

  const selection =
    useMemo(
      () =>
        parseBookingSelection(
          searchParams,
        ),
      [searchParams],
    );

  const [form, setForm] =
    useState<PublicBookingFormState>(
      emptyBookingForm,
    );
  const [paymentChoice, setPaymentChoice] = useState<"reserve" | "online">("reserve");

  const [
    errors,
    setErrors,
  ] = useState<PublicBookingFormErrors>(
    {},
  );

  const [
    requestResult,
    setRequestResult,
  ] = useState<PublicReservation | null>(
    null,
  );

  const [
    isSubmitting,
    setIsSubmitting,
  ] = useState(false);

  const [
    submissionError,
    setSubmissionError,
  ] = useState<string | null>(null);

  const updateField = <
    K extends keyof PublicBookingFormState,
  >(
    field: K,
    value:
      PublicBookingFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        [field]: value,
      }),
    );

    if (
      field === "firstName" ||
      field === "lastName" ||
      field === "email" ||
      field === "phone" ||
      field === "travelFromCountry" ||
      field === "travelToCountry" ||
      field === "specialRequests" ||
      field === "acceptedTerms" ||
      field === "acceptedPrivacy"
    ) {
      setErrors(
        (current) => ({
          ...current,
          [field]:
            undefined,
        }),
      );
    }
  };

  const handleSubmit = async (
    event:
      FormEvent<HTMLFormElement>,
  ) => {
    event.preventDefault();

    if (!selection) {
      return;
    }

    const validation =
      validateBookingForm(
        form,
      );

    setErrors(
      validation,
    );

    setSubmissionError(null);
    setRequestResult(null);

    if (
      Object.keys(
        validation,
      ).length > 0
    ) {
      return;
    }

    if (
      !selection.propertyId ||
      !selection.ratePlanId
    ) {
      setSubmissionError(
        "This booking link is missing the selected stay or rate. Return to availability and select a room again.",
      );
      return;
    }

    if (selection.rooms !== 1) {
      setSubmissionError(
        "Please submit one room per booking request.",
      );
      return;
    }

    setIsSubmitting(true);

    try {
      const reservation =
        await publicReservationsApi.create(
          selection.propertyId,
          {
            payment_choice: paymentChoice,
            room_type_id:
              selection.roomId,

            rate_plan_id:
              selection.ratePlanId,

            check_in:
              selection.arrival,

            check_out:
              selection.departure,

            adults:
              selection.adults,

            children:
              selection.children,

            units: 1,

            guest_first_name:
              form.firstName.trim(),

            guest_last_name:
              form.lastName.trim(),

            guest_email:
              form.email.trim(),

            guest_phone:
              form.phone.trim(),

            guest_travel_from_country:
              form.travelFromCountry.trim() ||
              undefined,

            guest_travel_to_country:
              form.travelToCountry.trim() ||
              undefined,

            special_requests:
              form.specialRequests.trim() ||
              undefined,
          },
        );

      setRequestResult(reservation);
      if (reservation.checkout?.status === "redirect" && reservation.checkout.checkout_url) {
        try {
          window.sessionStorage.setItem("booking-payment-reference", reservation.confirmation_code);
          window.location.assign(reservation.checkout.checkout_url);
        } catch (error) {
          console.error("Could not open payment checkout", error);
        }
      }
    } catch (error) {
      setSubmissionError(
        error instanceof Error
          ? error.message
          : "We could not submit your booking request. Please try again.",
      );
    } finally {
      setIsSubmitting(false);
    }
  };

  if (!selection) {
    return (
      <div className="public-booking">
        <BookingHero />

        <section className="public-section">
          <div className="public-container">
            <MissingSelection propertySlug={propertySlug} />
          </div>
        </section>
      </div>
    );
  }

  const nights =
    calculateNights(
      selection.arrival,
      selection.departure,
    );
  const isDemo = selection.propertySlug === "gold-crown-demo-showcase";

  return (
    <div className="public-booking">
      <BookingHero />

      <section className="public-section public-booking__main">
        <div className="public-container public-booking__layout">
          <div className="public-booking__form-column">
            <div className="public-booking__section-heading">
              <div className="public-section__eyebrow">
                Guest details
              </div>

              <h2>
                Tell us who is staying.
              </h2>

              <p>
                Enter the primary guest’s contact details and any requests
                relevant to the stay.
              </p>
              {isDemo && <p role="note">Demo booking: use fictional guest details. No payment or email will be sent.</p>}
            </div>

            <form
              id="public-booking-form"
              className="public-booking__form"
              onSubmit={
                handleSubmit
              }
              noValidate
            >
              <section className="public-booking__form-section">
                <div className="public-booking__form-grid public-booking__form-grid--3">
                  <label className="public-booking__field">
                    <span className="public-booking__label">
                      Title
                    </span>

                    <select
                      className="public-booking__input"
                      value={
                        form.title
                      }
                      onChange={(
                        event,
                      ) => {
                        updateField(
                          "title",
                          event.target
                            .value,
                        );
                      }}
                    >
                      <option value="">
                        Select
                      </option>

                      <option value="MR">
                        Mr
                      </option>

                      <option value="MS">
                        Ms
                      </option>

                      <option value="MRS">
                        Mrs
                      </option>

                      <option value="DR">
                        Dr
                      </option>

                      <option value="OTHER">
                        Other
                      </option>
                    </select>
                  </label>

                  <BookingField
                    label="First name"
                    required
                    value={
                      form.firstName
                    }
                    error={
                      errors.firstName
                    }
                    autoComplete="given-name"
                    onChange={(
                      value,
                    ) => {
                      updateField(
                        "firstName",
                        value,
                      );
                    }}
                  />

                  <BookingField
                    label="Last name"
                    required
                    value={
                      form.lastName
                    }
                    error={
                      errors.lastName
                    }
                    autoComplete="family-name"
                    onChange={(
                      value,
                    ) => {
                      updateField(
                        "lastName",
                        value,
                      );
                    }}
                  />
                </div>

                <div className="public-booking__form-grid public-booking__form-grid--2">
                  <BookingField
                    type="email"
                    label="Email"
                    required
                    value={
                      form.email
                    }
                    error={
                      errors.email
                    }
                    autoComplete="email"
                    onChange={(
                      value,
                    ) => {
                      updateField(
                        "email",
                        value,
                      );
                    }}
                  />

                  <BookingField
                    type="tel"
                    label="Phone"
                    required
                    value={
                      form.phone
                    }
                    error={
                      errors.phone
                    }
                    autoComplete="tel"
                    onChange={(
                      value,
                    ) => {
                      updateField(
                        "phone",
                        value,
                      );
                    }}
                  />
                </div>

                  <div className="public-booking__form-grid public-booking__form-grid--2">
                    <CountryField
                      label="Traveling from"
                      value={
                        form.travelFromCountry
                      }
                      error={
                        errors.travelFromCountry
                      }
                      onChange={(
                        value,
                      ) => {
                        updateField(
                          "travelFromCountry",
                          value,
                        );
                      }}
                    />

                    <CountryField
                      label="Traveling to"
                      value={
                        form.travelToCountry
                      }
                      error={
                        errors.travelToCountry
                      }
                      onChange={(
                        value,
                      ) => {
                        updateField(
                          "travelToCountry",
                          value,
                        );
                      }}
                    />
                  </div>
              </section>

              <section className="public-booking__form-section">
                <div className="public-booking__form-section-heading">
                  <h3>
                    Stay requests
                  </h3>

                  <p>
                    Requests are reviewed by the hotel and are not guaranteed
                    until confirmed.
                  </p>
                </div>

                <label className="public-booking__field">
                  <span className="public-booking__label">
                    Special requests
                  </span>

                  <textarea
                    className={[
                      "public-booking__textarea",

                      errors.specialRequests
                        ? "public-booking__input--error"
                        : "",
                    ]
                      .filter(Boolean)
                      .join(" ")}
                    rows={6}
                    maxLength={2000}
                    value={
                      form.specialRequests
                    }
                    placeholder="Optional arrival, accessibility, or stay-related requests"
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

                  <div className="public-booking__field-footer">
                    {errors.specialRequests ? (
                      <span className="public-booking__error">
                        {
                          errors.specialRequests
                        }
                      </span>
                    ) : (
                      <span />
                    )}

                    <span className="public-booking__counter">
                      {form.specialRequests.length}
                      {" / "}
                      2000
                    </span>
                  </div>
                </label>
              </section>

              <section className="public-booking__form-section">
                <div className="public-booking__form-section-heading">
                  <h3>
                    Review and consent
                  </h3>

                  <p>
                    Confirm that the booking information is accurate before
                    continuing.
                  </p>
                </div>

                <BookingCheckbox
                  checked={
                    form.acceptedTerms
                  }
                  error={
                    errors.acceptedTerms
                  }
                  onChange={(
                    checked,
                  ) => {
                    updateField(
                      "acceptedTerms",
                      checked,
                    );
                  }}
                >
                  I confirm that the stay details and guest information entered
                  above are accurate.
                </BookingCheckbox>

                <BookingCheckbox
                  checked={
                    form.acceptedPrivacy
                  }
                  error={
                    errors.acceptedPrivacy
                  }
                  onChange={(
                    checked,
                  ) => {
                    updateField(
                      "acceptedPrivacy",
                      checked,
                    );
                  }}
                >
                  I understand that guest information will be used to process
                  and manage this booking.
                </BookingCheckbox>
              </section>

              <section className="public-booking__form-section">
                <fieldset className="public-booking__payment-options">
                  <legend>How would you like to book?</legend>
                  <label>
                    <input type="radio" name="payment-choice" value="reserve" checked={paymentChoice === "reserve"} disabled={requestResult !== null} onChange={() => setPaymentChoice("reserve")} />
                    <span><strong>Reserve without paying</strong><br />Confirm your reservation now and arrange payment with the hotel.</span>
                  </label>
                  <label>
                    <input type="radio" name="payment-choice" value="online" checked={paymentChoice === "online"} disabled={requestResult !== null} onChange={() => setPaymentChoice("online")} />
                    <span><strong>Pay online now</strong><br />{isDemo ? "Simulate a payment; no card will be charged." : "Continue to secure online checkout. Your reservation is held temporarily until payment is verified."}</span>
                  </label>
                </fieldset>
              </section>

              {submissionError ? (
                <div
                  className="public-booking__integration"
                  role="alert"
                >
                  <strong>
                    Booking request not submitted
                  </strong>
                  <p>{submissionError}</p>
                </div>
              ) : null}

              {requestResult ? (
                <div
                  className="public-booking__integration"
                  role="status"
                  aria-live="polite"
                >
                  <strong>
                    {requestResult.checkout?.status === "simulated" ? "Demo payment successful" :
                      requestResult.checkout?.status === "unpaid" ? "Reservation confirmed" :
                        requestResult.checkout?.status === "redirect" ? "Continue to payment" :
                          "Reservation received"}
                  </strong>
                  <p>
                    Your request reference is{" "}
                    <b>
                      {requestResult.confirmation_code}
                    </b>
                    {requestResult.checkout?.status === "simulated"
                      ? ". This payment was simulated; no money was charged."
                      : requestResult.checkout?.status === "unpaid"
                        ? ". No payment has been taken."
                        : requestResult.checkout?.status === "redirect"
                          ? ". Complete payment with the provider to confirm your reservation."
                          : ". Your reservation may still be pending. Contact the hotel with this reference; do not submit another booking."}
                  </p>
                  {requestResult.checkout?.status === "redirect" && requestResult.checkout.checkout_url && (
                    <a className="public-booking__integration-link" href={requestResult.checkout.checkout_url}>Continue to secure payment</a>
                  )}
                </div>
              ) : null}

              <button
                type="submit"
                className="public-booking__submit"
                disabled={
                  isSubmitting ||
                  requestResult !== null
                }
              >
                <span>
                  {isSubmitting
                    ? "Submitting request…"
                    : requestResult
                      ? "Request submitted"
                      : paymentChoice === "online" ? "Book and pay online" : "Confirm reservation"}
                </span>

                <ArrowIcon />
              </button>
            </form>
          </div>

          <aside className="public-booking__summary-column">
            <BookingSummary
              selection={
                selection
              }
              nights={nights}
            />
          </aside>
        </div>
      </section>

      <BookingAssurance />
    </div>
  );
}

function BookingHero() {
  return (
    <section className="public-booking__hero">
      <div
        className="public-booking__hero-background"
        aria-hidden="true"
      />

      <div className="public-container public-booking__hero-inner">
        <div className="public-section__eyebrow">
          Book your stay
        </div>

        <h1>
          Complete your
          <br />
          booking details.
        </h1>

        <p>
          Review your selected stay and enter the primary guest information
          required to continue.
        </p>
      </div>
    </section>
  );
}

function BookingSummary({
  selection,
  nights,
}: {
  selection:
    PublicBookingSelection;

  nights:
    number | null;
}) {
  const [property, setProperty] = useState<PublicProperty | null>(null);
  const [locationError, setLocationError] = useState(false);
  const [locationLoading, setLocationLoading] = useState(true);
  const [selectedOffer, setSelectedOffer] = useState<PublicOffer | null>(null);
  const [priceError, setPriceError] = useState(false);
  const [priceLoading, setPriceLoading] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    setProperty(null);
    setLocationError(false);
    setLocationLoading(true);
    void getPublicProperty(selection.propertySlug, controller.signal)
      .then((result) => {
        if (result.id !== selection.propertyId) {
          setLocationError(true);
          return;
        }
        setProperty(result);
      })
      .catch((error: unknown) => {
        if (!controller.signal.aborted) {
          console.error("Could not load the selected stay location", error);
          setLocationError(true);
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLocationLoading(false);
      });
    return () => controller.abort();
  }, [selection.propertyId, selection.propertySlug]);

  useEffect(() => {
    const controller = new AbortController();
    setSelectedOffer(null);
    setPriceError(false);
    setPriceLoading(true);
    const organizationSlug = appConfig.publicOrganizationSlug;

    if (!organizationSlug || nights === null) {
      setPriceError(true);
      setPriceLoading(false);
      return () => controller.abort();
    }

    void searchPublicAvailability(
      organizationSlug,
      {
        property_slug: selection.propertySlug,
        check_in: selection.arrival,
        check_out: selection.departure,
        adults: selection.adults,
        children: selection.children,
        rooms: selection.rooms,
      },
      1,
      controller.signal,
    )
      .then((result) => {
        if (controller.signal.aborted) return;
        const propertyOffers = result.properties.find(
          (entry) => entry.property.id === selection.propertyId,
        );
        const offer = propertyOffers?.offers.find(
          (entry) =>
            entry.room_type_id === selection.roomId &&
            entry.rate_plan_id === selection.ratePlanId,
        );
        if (!offer) {
          setPriceError(true);
          return;
        }
        setSelectedOffer(offer);
      })
      .catch((error: unknown) => {
        if (!controller.signal.aborted) {
          console.error("Could not reload the selected accommodation price", error);
          setPriceError(true);
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setPriceLoading(false);
      });

    return () => controller.abort();
  }, [
    nights,
    selection.adults,
    selection.arrival,
    selection.children,
    selection.departure,
    selection.propertyId,
    selection.propertySlug,
    selection.ratePlanId,
    selection.roomId,
    selection.rooms,
  ]);

  const availabilityUrl =
    availabilityUrlForSelection(
      selection,
    );

  return (
    <div className="public-booking__summary">
      <div className="public-booking__summary-visual">
        <HomepagePhoto
          section="rooms"
          fallback={accommodationPhotoFallback(selection.roomType || "").src}
          fallbackAlt={accommodationPhotoFallback(selection.roomType || "").alt}
          label={`${selection.roomType || "Selected accommodation"} photos`}
        />
        <span className="public-booking__summary-photo-label">
          Selected room
        </span>
      </div>

      <div className="public-booking__summary-content">
        <div className="public-booking__summary-eyebrow">
          Your stay
        </div>

        <h2>
          {selection.roomType ||
            "Selected guest room"}
        </h2>

        <SummaryRow
          label="Hotel address"
          value={locationLoading
            ? "Loading location…"
            : locationError
              ? "Address unavailable; please contact us."
              : property
                ? publicPropertyLocation(property) || "Please contact us for the address."
                : "Address unavailable; please contact us."}
        />
        <p className="public-availability__price-note">
          Please contact us to confirm the exact room or apartment address.
        </p>

        <SummaryRow
          label="Rate plan"
          value={selection.ratePlanName || "Selected rate"}
        />

        <SummaryRow
          label="Price per night"
          value={priceLoading
            ? "Checking current price…"
            : selectedOffer
              ? formatMoney({ currency: selectedOffer.currency, minor: Math.round(selectedOffer.total_minor / (nights || 1)) })
              : "Price unavailable"}
        />

        <SummaryRow
          label="Accommodation total"
          value={selectedOffer
            ? formatMoney({ currency: selectedOffer.currency, minor: selectedOffer.total_minor })
            : "—"}
        />

        {priceError ? (
          <p className="public-availability__price-note" role="status">
            We could not confirm a current price for these dates. Please return to availability to select an available room and rate.
          </p>
        ) : null}

        <SummaryRow
          label="Check in"
          value={
            displayDate(
              selection.arrival,
            )
          }
        />

        <SummaryRow
          label="Check out"
          value={
            displayDate(
              selection.departure,
            )
          }
        />

        <SummaryRow
          label="Stay"
          value={
            nights === null
              ? "—"
              : `${nights} ${
                  nights === 1
                    ? "night"
                    : "nights"
                }`
          }
        />

        <SummaryRow
          label="Guests"
          value={
            guestSummary(
              selection,
            )
          }
        />

        <SummaryRow
          label="Rooms"
          value={
            String(
              selection.rooms,
            )
          }
        />
       <div className="public-booking__summary-note">
          Final room availability, pricing, taxes, fees, and booking terms must
          be revalidated when the public reservation service creates the
          booking.
        </div>

        <Link
          to={availabilityUrl}
          className="public-booking__change-link"
        >
          Change room or dates
          <ArrowIcon />
        </Link>
      </div>
    </div>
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
    <div className="public-booking__summary-row">
      <span>
        {label}
      </span>

      <strong>
        {value}
      </strong>
    </div>
  );
}

function BookingField({
  label,
  value,
  onChange,
  type = "text",
  required = false,
  error,
  placeholder,
  autoComplete,
}: {
  label: string;

  value: string;

  onChange: (
    value: string,
  ) => void;

  type?: string;

  required?: boolean;

  error?: string;

  placeholder?: string;

  autoComplete?: string;
}) {
  return (
    <label className="public-booking__field">
      <span className="public-booking__label">
        {label}

        {required ? (
          <span
            className="public-booking__required"
            aria-hidden="true"
          >
            *
          </span>
        ) : null}
      </span>

      <input
        type={type}
        className={[
          "public-booking__input",

          error
            ? "public-booking__input--error"
            : "",
        ]
          .filter(Boolean)
          .join(" ")}
        required={required}
        value={value}
        placeholder={
          placeholder
        }
        autoComplete={
          autoComplete
        }
        onChange={(
          event,
        ) => {
          onChange(
            event.target.value,
          );
        }}
      />

      {error ? (
        <span className="public-booking__error">
          {error}
        </span>
      ) : null}
    </label>
  );
}

function CountryField({ label, value, error, onChange }: {
  label: string;
  value: string;
  error?: string;
  onChange: (value: string) => void;
}) {
  const errorId = useId();
  return (
    <label className="public-booking__field">
      <span className="public-booking__label">
        {label}<span className="public-booking__required" aria-hidden="true">*</span>
      </span>
      <select
        className={`public-booking__input${error ? " public-booking__input--error" : ""}`}
        required
        value={value}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? errorId : undefined}
        onChange={(event) => onChange(event.target.value)}
      >
        <option value="">Select a country</option>
        {countries.map((country) => <option key={country} value={country}>{country}</option>)}
      </select>
      {error && <span id={errorId} className="public-booking__error">{error}</span>}
    </label>
  );
}

function BookingCheckbox({
  checked,
  error,
  onChange,
  children,
}: {
  checked: boolean;

  error?: string;

  onChange: (
    checked: boolean,
  ) => void;

  children:
    React.ReactNode;
}) {
  return (
    <div>
      <label className="public-booking__checkbox">
        <input
          type="checkbox"
          checked={checked}
          onChange={(
            event,
          ) => {
            onChange(
              event.target
                .checked,
            );
          }}
        />

        <span>
          {children}
        </span>
      </label>

      {error ? (
        <div className="public-booking__error public-booking__checkbox-error">
          {error}
        </div>
      ) : null}
    </div>
  );
}

function MissingSelection({ propertySlug }: { propertySlug?: string }) {
  return (
    <div className="public-booking__missing">
      <div className="public-section__eyebrow">
        No room selected
      </div>

      <h2>
        Start with availability.
      </h2>

      <p>
        Choose your dates and select an available room before entering guest
        booking details.
      </p>

      <div className="public-booking__missing-actions">
        <Link
          to={publicBranchPath("/availability", propertySlug)}
          className="public-button public-button--dark"
        >
          Check availability
        </Link>

        <Link
          to={publicBranchPath("/rooms", propertySlug)}
          className="public-button public-button--outline"
        >
          Explore rooms
        </Link>
      </div>
    </div>
  );
}

function BookingAssurance() {
  const items = [
    {
      number: "01",
      title:
        "Availability rechecked",
      description:
        "The booking service must verify the selected room is still available before creating the reservation.",
    },

    {
      number: "02",
      title:
        "Pricing confirmed",
      description:
        "The final booking response must provide the authoritative rate, taxes, fees, and currency.",
    },

    {
      number: "03",
      title:
        "Reference returned",
      description:
        "A booking is complete only after the backend returns an authoritative reservation reference.",
    },
  ] as const;

  return (
    <section className="public-section public-section--dark">
      <div className="public-container">
        <div className="public-booking__assurance-header">
          <div className="public-section__eyebrow">
            Booking protection
          </div>

          <h2 className="public-section__title">
            A booking should only be confirmed by the reservation service.
          </h2>
        </div>

        <div className="public-booking__assurance-grid">
          {items.map(
            (item) => (
              <article
                key={item.number}
                className="public-booking__assurance-item"
              >
                <span>
                  {item.number}
                </span>

                <h3>
                  {item.title}
                </h3>

                <p>
                  {
                    item.description
                  }
                </p>
              </article>
            ),
          )}
        </div>
      </div>
    </section>
  );
}

function validateBookingForm(
  form:
    PublicBookingFormState,
): PublicBookingFormErrors {
  const errors:
    PublicBookingFormErrors = {};

  if (
    !form.firstName.trim()
  ) {
    errors.firstName =
      "First name is required.";
  }

  if (
    !form.lastName.trim()
  ) {
    errors.lastName =
      "Last name is required.";
  }

  const email =
    form.email.trim();

  if (!email) {
    errors.email =
      "Email is required.";
  } else if (
    !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(
      email,
    )
  ) {
    errors.email =
      "Enter a valid email address.";
  }

  const phone =
    form.phone.trim();

  if (!phone) {
    errors.phone =
      "Phone number is required.";
  } else if (
    phone.length < 5
  ) {
    errors.phone =
      "Enter a valid phone number.";
  }

  if (!form.travelFromCountry.trim()) {
    errors.travelFromCountry =
      "Country traveling from is required.";
  } else if (form.travelFromCountry.trim().length > 100) {
    errors.travelFromCountry =
      "Country name cannot exceed 100 characters.";
  }

  if (!form.travelToCountry.trim()) {
    errors.travelToCountry =
      "Country traveling to is required.";
  } else if (form.travelToCountry.trim().length > 100) {
    errors.travelToCountry =
      "Country name cannot exceed 100 characters.";
  }

  if (
    form.specialRequests.length >
    2000
  ) {
    errors.specialRequests =
      "Special requests cannot exceed 2000 characters.";
  }

  if (!form.acceptedTerms) {
    errors.acceptedTerms =
      "Confirm that the booking details are accurate.";
  }

  if (!form.acceptedPrivacy) {
    errors.acceptedPrivacy =
      "Confirm that guest information may be used to process the booking.";
  }

  return errors;
}

function parseBookingSelection(
  parameters:
    URLSearchParams,
): PublicBookingSelection | null {
  const roomId =
    parameters.get("roomTypeId")?.trim() ||
    parameters.get("roomId")?.trim() ||
    "";
  const propertyId = parameters.get("propertyId")?.trim() ?? "";
  const propertySlug = parameters.get("propertySlug")?.trim() ?? "";
  const ratePlanId = parameters.get("ratePlanId")?.trim() ?? "";

  const arrival =
    parameters.get(
      "arrival",
    )?.trim() ??
    "";

  const departure =
    parameters.get(
      "departure",
    )?.trim() ??
    "";

  if (
    !propertyId ||
    !propertySlug ||
    !ratePlanId ||
    !roomId ||
    !parseDateInput(
      arrival,
    ) ||
    !parseDateInput(
      departure,
    )
  ) {
    return null;
  }

  const arrivalDate =
    parseDateInput(
      arrival,
    );

  const departureDate =
    parseDateInput(
      departure,
    );

  if (
    !arrivalDate ||
    !departureDate ||
    departureDate.getTime() <=
      arrivalDate.getTime()
  ) {
    return null;
  }

  return {
    propertyId,
    propertySlug,
    roomId,
    ratePlanId,
    ratePlanName: parameters.get("ratePlanName")?.trim() ?? "",

    roomType:
      parameters.get(
        "roomType",
      )?.trim() ||
      undefined,

    arrival,

    departure,

    adults:
      positiveInteger(
        parameters.get(
          "adults",
        ),
        2,
      ),

    children:
      nonNegativeInteger(
        parameters.get(
          "children",
        ),
        0,
      ),

    rooms:
      positiveInteger(
        parameters.get(
          "rooms",
        ),
        1,
      ),
  };
}

function availabilityUrlForSelection(
  selection:
    PublicBookingSelection,
): string {
  const parameters =
    new URLSearchParams();

  parameters.set(
    "arrival",
    selection.arrival,
  );

  parameters.set(
    "departure",
    selection.departure,
  );

  parameters.set(
    "adults",
    String(
      selection.adults,
    ),
  );

  parameters.set(
    "children",
    String(
      selection.children,
    ),
  );

  parameters.set(
    "rooms",
    String(
      selection.rooms,
    ),
  );

  parameters.set("property_slug", selection.propertySlug);

  if (selection.roomType) {
    parameters.set(
      "roomType",
      selection.roomType,
    );
  }

  return publicBranchPath(
    `/availability?${parameters.toString()}`,
    selection.propertySlug,
  );
}

function guestSummary(
  selection:
    PublicBookingSelection,
): string {
  const parts = [
    `${selection.adults} ${
      selection.adults === 1
        ? "adult"
        : "adults"
    }`,
  ];

  if (
    selection.children > 0
  ) {
    parts.push(
      `${selection.children} ${
        selection.children === 1
          ? "child"
          : "children"
      }`,
    );
  }

  return parts.join(", ");
}

function calculateNights(
  arrival: string,
  departure: string,
): number | null {
  const start =
    parseDateInput(
      arrival,
    );

  const end =
    parseDateInput(
      departure,
    );

  if (
    !start ||
    !end ||
    end.getTime() <=
      start.getTime()
  ) {
    return null;
  }

  return Math.round(
    (
      end.getTime() -
      start.getTime()
    ) /
      86_400_000,
  );
}

function displayDate(
  value: string,
): string {
  const date =
    parseDateInput(
      value,
    );

  if (!date) {
    return value;
  }

  return new Intl.DateTimeFormat(
    "en-ZA",
    {
      weekday: "short",
      day: "numeric",
      month: "short",
      year: "numeric",
    },
  ).format(date);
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

  const date =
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
    date.getFullYear() !==
      year ||
    date.getMonth() !==
      month - 1 ||
    date.getDate() !==
      day
  ) {
    return null;
  }

  return date;
}

function positiveInteger(
  value:
    | string
    | null,
  fallback: number,
): number {
  const parsed =
    Number(value);

  return Number.isInteger(
    parsed,
  ) &&
    parsed > 0
    ? parsed
    : fallback;
}

function nonNegativeInteger(
  value:
    | string
    | null,
  fallback: number,
): number {
  const parsed =
    Number(value);

  return Number.isInteger(
    parsed,
  ) &&
    parsed >= 0
    ? parsed
    : fallback;
}

function emptyBookingForm():
  PublicBookingFormState {
  return {
    title: "",
    firstName: "",
    lastName: "",
    email: "",
    phone: "",
    travelFromCountry: "",
    travelToCountry: "",
    specialRequests: "",
    acceptedTerms: false,
    acceptedPrivacy: false,
  };
}

function ArrowIcon() {
  return (
    <svg
      width="17"
      height="17"
      viewBox="0 0 18 18"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M3 9H15M10.5 4.5L15 9L10.5 13.5"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
