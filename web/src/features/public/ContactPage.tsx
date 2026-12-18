import {
  useState,
  type FormEvent,
} from "react";

import {
  Link,
} from "react-router-dom";

import {
  PublicBookingBar,
} from "@/components/public/PublicBookingBar";

type ContactSubject =
  | "GENERAL"
  | "RESERVATION"
  | "ROOMS"
  | "GROUP"
  | "ACCESSIBILITY"
  | "OTHER";

interface ContactFormState {
  firstName: string;

  lastName: string;

  email: string;

  phone: string;

  subject:
    ContactSubject;

  reservationReference: string;

  message: string;
}

interface ContactFormErrors {
  firstName?: string;

  lastName?: string;

  email?: string;

  message?: string;
}

/**
 * Public Gold Crown International Hotel contact page.
 *
 * The form currently validates and prepares the enquiry UX. Once the public
 * contact API is added, submitContactRequest() below should call that endpoint
 * rather than manufacturing a successful network submission.
 */
export function ContactPage() {
  const [form, setForm] =
    useState<ContactFormState>(
      emptyContactForm,
    );

  const [
    errors,
    setErrors,
  ] = useState<ContactFormErrors>(
    {},
  );

  const [
    submitted,
    setSubmitted,
  ] = useState(false);

  const updateField = <
    K extends keyof ContactFormState,
  >(
    field: K,
    value:
      ContactFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        value,
      }),
    );

    setSubmitted(false);

    if (
      field === "firstName" ||
      field === "lastName" ||
      field === "email" ||
      field === "message"
    ) {
      setErrors(
        (current) => ({
          ...current,
          undefined,
        }),
      );
    }
  };

  const handleSubmit = (
    event:
      FormEvent<HTMLFormElement>,
  ) => {
    event.preventDefault();

    const validation =
      validateContactForm(
        form,
      );

    setErrors(
      validation,
    );

    if (
      Object.keys(
        validation,
      ).length > 0
    ) {
      return;
    }

    /*
     * Do not pretend this enquiry has reached a server until the public
     * contact endpoint exists.
     *
     * For now this simply confirms that the form itself is complete.
     */
    setSubmitted(true);
  };

  return (
    <div className="public-contact">
      <ContactHero />

      <section className="public-section public-contact__main">
        <div className="public-container public-contact__grid">
          <div className="public-contact__information">
            <div className="public-section__eyebrow">
              Get in touch
            </div>

            <h2 className="public-contact__title">
              How can we help with your stay?
            </h2>

            <p className="public-contact__lead">
              Planning a stay, celebration or spa visit? Contact our
              Johannesburg South team directly:
            </p>

            <div className="public-contact__help-list">
              <p><strong>Phone or WhatsApp:</strong>{" "}
                <a href="tel:+27787582763">+27 78 758 2763</a>{" · "}
                <a href="https://wa.me/27787582763">Open WhatsApp</a>
              </p>
              <p><strong>Email:</strong>{" "}
                <a href="mailto:info@goldcrowninternationalhotel.co.za">info@goldcrowninternationalhotel.co.za</a>
              </p>
            </div>

            <div className="public-contact__help-list">
              <HelpItem
                number="01"
                title="Planning a stay"
                description="Use availability search for dates and rooms, or send an enquiry if you need additional guidance."
              />

              <HelpItem
                number="02"
                title="Existing reservation"
                description="Include your reservation reference so the hotel team can locate the correct booking."
              />

              <HelpItem
                number="03"
                title="Accessibility or stay requirements"
                description="Tell us what you need before arrival so the request can be reviewed with the appropriate hotel team."
              />
            </div>

            <div className="public-contact__quick-actions">
              <Link
                to="/availability"
                className="public-button public-button--dark"
              >
                Check availability
              </Link>

              <Link
                to="/rooms"
                className="public-button public-button--outline"
              >
                Explore rooms
              </Link>
            </div>
          </div>

          <div className="public-contact__form-container">
            <div className="public-contact__form-heading">
              <span>
                Guest enquiry
              </span>

              <h2>
                Send us a message
              </h2>

              <p>
                This form cannot send messages yet. Please use the phone,
                WhatsApp or email details above to reach the hotel.
              </p>
            </div>

            <form
              className="public-contact__form"
              onSubmit={
                handleSubmit
              }
              noValidate
            >
              <div className="public-contact__form-grid">
                <ContactField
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

                <ContactField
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

                <ContactField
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

                <ContactField
                  type="tel"
                  label="Phone"
                  value={
                    form.phone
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

              <label className="public-contact__field">
                <span className="public-contact__label">
                  Enquiry about
                </span>

                <select
                  className="public-contact__input"
                  value={
                    form.subject
                  }
                  onChange={(
                    event,
                  ) => {
                    updateField(
                      "subject",
                      event.target
                        .value as ContactSubject,
                    );
                  }}
                >
                  <option value="GENERAL">
                    General enquiry
                  </option>

                  <option value="RESERVATION">
                    Existing reservation
                  </option>

                  <option value="ROOMS">
                    Rooms & suites
                  </option>

                  <option value="GROUP">
                    Group stay
                  </option>

                  <option value="ACCESSIBILITY">
                    Accessibility or stay requirement
                  </option>

                  <option value="OTHER">
                    Other
                  </option>
                </select>
              </label>

              {form.subject ===
              "RESERVATION" ? (
                <ContactField
                  label="Reservation reference"
                  value={
                    form.reservationReference
                  }
                  placeholder="Your booking reference"
                  onChange={(
                    value,
                  ) => {
                    updateField(
                      "reservationReference",
                      value,
                    );
                  }}
                />
              ) : null}

              <label className="public-contact__field">
                <span className="public-contact__label">
                  Message
                  <span
                    aria-hidden="true"
                    className="public-contact__required"
                  >
                    *
                  </span>
                </span>

                <textarea
                  className={[
                    "public-contact__textarea",

                    errors.message
                      ? "public-contact__input--error"
                      : "",
                  ]
                    .filter(Boolean)
                    .join(" ")}
                  rows={7}
                  maxLength={3000}
                  required
                  value={
                    form.message
                  }
                  placeholder="How can we help?"
                  onChange={(
                    event,
                  ) => {
                    updateField(
                      "message",
                      event.target
                        .value,
                    );
                  }}
                />

                <div className="public-contact__field-footer">
                  {errors.message ? (
                    <span className="public-contact__error">
                      {
                        errors.message
                      }
                    </span>
                  ) : (
                    <span />
                  )}

                  <span className="public-contact__counter">
                    {form.message.length}
                    {" / "}
                    3000
                  </span>
                </div>
              </label>

              {submitted ? (
                <div
                  className="public-contact__form-notice"
                  role="status"
                >
                  <strong>
                    Your enquiry is ready.
                  </strong>

                  <span>
                    Public enquiry delivery still needs to be connected to the
                    backend before this form can send messages to the hotel
                    team.
                  </span>
                </div>
              ) : null}

              <button
                type="submit"
                className="public-contact__submit"
              >
                <span>
                  Review enquiry
                </span>

                <ArrowIcon />
              </button>
            </form>
          </div>
        </div>
      </section>

      <DirectBookingSection />

      <ContactBookingSection />
    </div>
  );
}

function ContactHero() {
  return (
    <section className="public-contact__hero">
      <div
        className="public-contact__hero-background"
        aria-hidden="true"
      />

      <div className="public-container public-contact__hero-inner">
        <div className="public-contact__eyebrow">
          Contact Gold Crown Intl
        </div>

        <h1>
          We are here to help
          <br />
          with your stay.
        </h1>

        <p>
          Planning a visit or looking for help with an existing reservation?
          Start here and connect your enquiry with the right hotel workflow.
        </p>
      </div>
    </section>
  );
}

function HelpItem({
  number,
  title,
  description,
}: {
  number: string;

  title: string;

  description: string;
}) {
  return (
    <div className="public-contact__help-item">
      <span className="public-contact__help-number">
        {number}
      </span>

      <div>
        <h3>
          {title}
        </h3>

        <p>
          {description}
        </p>
      </div>
    </div>
  );
}

function ContactField({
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
    <label className="public-contact__field">
      <span className="public-contact__label">
        {label}

        {required ? (
          <span
            aria-hidden="true"
            className="public-contact__required"
          >
            *
          </span>
        ) : null}
      </span>

      <input
        type={type}
        className={[
          "public-contact__input",

          error
            ? "public-contact__input--error"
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
        <span className="public-contact__error">
          {error}
        </span>
      ) : null}
    </label>
  );
}

function DirectBookingSection() {
  return (
    <section className="public-section public-section--dark public-contact__direct">
      <div className="public-container public-contact__direct-grid">
        <div>
          <div className="public-section__eyebrow">
            Ready to book?
          </div>

          <h2 className="public-section__title">
            You may not need to wait for a reply.
          </h2>
        </div>

        <div>
          <p className="public-section__intro">
            If you already know your travel dates, check current availability
            and continue directly into the booking journey.
          </p>

          <Link
            to="/availability"
            className="public-button public-button--primary public-contact__direct-button"
          >
            Check availability
          </Link>
        </div>
      </div>
    </section>
  );
}

function ContactBookingSection() {
  return (
    <section className="public-contact__booking">
      <div className="public-container">
        <div className="public-contact__booking-header">
          <div>
            <div className="public-section__eyebrow">
              Plan your stay
            </div>

            <h2>
              Find your dates.
            </h2>
          </div>

          <p>
            Search for a stay before contacting the hotel if your question is
            primarily about availability.
          </p>
        </div>

        <PublicBookingBar />
      </div>
    </section>
  );
}

function validateContactForm(
  form:
    ContactFormState,
): ContactFormErrors {
  const errors:
    ContactFormErrors = {};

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

  if (
    !form.message.trim()
  ) {
    errors.message =
      "Tell us how we can help.";
  }

  return errors;
}

function emptyContactForm():
  ContactFormState {
  return {
    firstName: "",
    lastName: "",
    email: "",
    phone: "",
    subject: "GENERAL",
    reservationReference:
      "",
    message: "",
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
