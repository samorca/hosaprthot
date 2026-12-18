import {
  Link,
} from "react-router-dom";

import {
  PublicBookingBar,
} from "@/components/public/PublicBookingBar";

export function AboutPage() {
  return (
    <div className="public-about">
      <AboutHero />

      <AboutIntroduction />

      <HospitalityPrinciples />

      <GuestJourney />

      <AboutStatement />

      <AboutBooking />
    </div>
  );
}

function AboutHero() {
  return (
    <section className="public-about__hero">
      <div
        className="public-about__hero-background"
        aria-hidden="true"
      />

      <div className="public-container public-about__hero-inner">
        <div className="public-about__hero-copy">
          <div className="public-about__eyebrow">
            About Gold Crown Intl
          </div>

          <h1>
            Hospitality shaped
            <br />
            around the guest.
          </h1>

          <p>
            From our Johannesburg South hotel, Gold Crown International
            welcomes guests for comfortable stays, dining, relaxation and
            celebrations.
          </p>
        </div>

        <div
          className="public-about__hero-mark"
          aria-hidden="true"
        >
          <CrownLargeIcon />
        </div>
      </div>
    </section>
  );
}

function AboutIntroduction() {
  return (
    <section className="public-section public-about__introduction">
      <div className="public-container public-about__intro-grid">
        <div>
          <div className="public-section__eyebrow">
            Our approach
          </div>

          <h2 className="public-about__section-title">
            A better stay begins with thoughtful details.
          </h2>
        </div>

        <div className="public-about__intro-copy">
          <p>
            Travel can be busy enough. The hotel experience should make the
            rest of the journey easier, not add unnecessary complexity.
          </p>

          <p>
            That means making it simple to discover the right room, understand
            availability, complete a reservation, arrive comfortably, and
            receive attentive service throughout the stay.
          </p>

          <p>
            Gold Crown Intl brings those moments together around a consistent
            focus on comfort, clarity, and hospitality.
          </p>
        </div>
      </div>
    </section>
  );
}

function HospitalityPrinciples() {
  const principles = [
    {
      number: "01",

      title:
        "Comfort with purpose",

      description:
        "Guest spaces should feel welcoming, calm, and practical, with every detail contributing to an easier stay.",

      icon:
        <RestIcon />,
    },

    {
      number: "02",

      title:
        "Service that notices",

      description:
        "Good hospitality is attentive without becoming complicated. It responds to what guests need at the right moment.",

      icon:
        <ServiceIcon />,
    },

    {
      number: "03",

      title:
        "Clarity throughout",

      description:
        "From room discovery and booking through arrival and departure, the guest journey should remain understandable and straightforward.",

      icon:
        <JourneyIcon />,
    },
  ] as const;

  return (
    <section className="public-section public-section--soft public-about__principles">
      <div className="public-container">
        <div className="public-about__section-heading">
          <div className="public-section__eyebrow">
            Our principles
          </div>

          <h2 className="public-about__section-title">
            The experience matters at every step.
          </h2>

          <p>
            Our approach to hospitality is shaped by how the entire stay
            feels, not only the room itself.
          </p>
        </div>

        <div className="public-about__principle-grid">
          {principles.map(
            (principle) => (
              <article
                key={
                  principle.number
                }
                className="public-about__principle"
              >
                <div className="public-about__principle-top">
                  <span className="public-about__principle-number">
                    {
                      principle.number
                    }
                  </span>

                  <span className="public-about__principle-icon">
                    {
                      principle.icon
                    }
                  </span>
                </div>

                <h3>
                  {
                    principle.title
                  }
                </h3>

                <p>
                  {
                    principle.description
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

function GuestJourney() {
  const steps = [
    {
      number: "01",
      label: "Discover",
      description:
        "Explore rooms and identify the stay that suits your plans.",
    },

    {
      number: "02",
      label: "Reserve",
      description:
        "Check your dates and move through a clear booking journey.",
    },

    {
      number: "03",
      label: "Arrive",
      description:
        "Begin your stay with an organised and welcoming arrival experience.",
    },

    {
      number: "04",
      label: "Stay",
      description:
        "Settle into a comfortable environment supported by thoughtful hotel operations.",
    },

    {
      number: "05",
      label: "Depart",
      description:
        "Complete your stay with a straightforward departure experience.",
    },
  ] as const;

  return (
    <section className="public-section public-section--dark public-about__journey">
      <div className="public-container">
        <div className="public-about__journey-header">
          <div>
            <div className="public-section__eyebrow">
              The guest journey
            </div>

            <h2 className="public-section__title">
              One stay, considered from beginning to end.
            </h2>
          </div>

          <p className="public-section__intro">
            A hotel experience is made up of many small moments. Each one
            should contribute to a stay that feels smooth and well organised.
          </p>
        </div>

        <div className="public-about__journey-list">
          {steps.map(
            (step) => (
              <article
                key={step.number}
                className="public-about__journey-step"
              >
                <span className="public-about__journey-number">
                  {step.number}
                </span>

                <h3>
                  {step.label}
                </h3>

                <p>
                  {
                    step.description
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

function AboutStatement() {
  return (
    <section className="public-section public-about__statement">
      <div className="public-container public-about__statement-grid">
        <div className="public-about__statement-visual">
          <div className="public-about__statement-card">
            <CrownLargeIcon />

            <span>
              Gold Crown Intl
            </span>
          </div>
        </div>

        <div className="public-about__statement-copy">
          <div className="public-section__eyebrow">
            Gold Crown Intl
          </div>

          <h2 className="public-about__section-title">
            A place to arrive, settle in, and feel looked after.
          </h2>

          <p>
            Whether the stay is short or extended, business or personal, the
            goal remains the same: create an environment where guests can
            focus on their time away rather than the mechanics of the hotel.
          </p>

          <p>
            Our rooms, service, and hotel operations are designed to work
            together around that experience.
          </p>

          <div className="public-about__statement-actions">
            <Link
              to="/rooms"
              className="public-button public-button--dark"
            >
              Explore rooms
            </Link>

            <Link
              to="/contact"
              className="public-button public-button--outline"
            >
              Contact us
            </Link>
          </div>
        </div>
      </div>
    </section>
  );
}

function AboutBooking() {
  return (
    <section className="public-about__booking">
      <div className="public-container">
        <div className="public-about__booking-heading">
          <div>
            <div className="public-about__booking-eyebrow">
              Plan your stay
            </div>

            <h2>
              Find your dates at Gold Crown Intl.
            </h2>
          </div>

          <p>
            Choose your stay dates and begin with current availability.
          </p>
        </div>

        <PublicBookingBar />
      </div>
    </section>
  );
}

function RestIcon() {
  return (
    <svg
      width="32"
      height="32"
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M5 19V15C5 12.8 6.8 11 9 11H23C25.2 11 27 12.8 27 15V19"
        stroke="currentColor"
        strokeWidth="1.7"
      />

      <path
        d="M4 19H28V24H4V19Z"
        stroke="currentColor"
        strokeWidth="1.7"
      />

      <path
        d="M7 24V27M25 24V27"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
      />
    </svg>
  );
}

function ServiceIcon() {
  return (
    <svg
      width="32"
      height="32"
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M6 22H26"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
      />

      <path
        d="M8 22C8.5 15 11.5 11 16 11C20.5 11 23.5 15 24 22"
        stroke="currentColor"
        strokeWidth="1.7"
      />

      <path
        d="M16 8V11"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
      />
    </svg>
  );
}

function JourneyIcon() {
  return (
    <svg
      width="32"
      height="32"
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
    >
      <circle
        cx="7"
        cy="16"
        r="3"
        stroke="currentColor"
        strokeWidth="1.7"
      />

      <circle
        cx="25"
        cy="16"
        r="3"
        stroke="currentColor"
        strokeWidth="1.7"
      />

      <path
        d="M10 16H22"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
        strokeDasharray="3 3"
      />
    </svg>
  );
}

function CrownLargeIcon() {
  return (
    <svg
      width="110"
      height="110"
      viewBox="0 0 100 100"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M15 32L35 47L50 19L65 47L85 32L76 72H24L15 32Z"
        fill="currentColor"
      />

      <path
        d="M29 79H71"
        stroke="currentColor"
        strokeWidth="5"
        strokeLinecap="round"
      />
    </svg>
  );
}
