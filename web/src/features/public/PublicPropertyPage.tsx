import {
  useEffect,
  useState,
} from "react";

import {
  Link,
  useParams,
} from "react-router-dom";

import {
  PublicBookingBar,
} from "@/components/public/PublicBookingBar";

import {
  getPublicProperty,
  publicPropertyLocation,
  type PublicProperty,
} from "@/features/public/api";

import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";

export function PublicPropertyPage({
  propertySlug: suppliedSlug,
}: {
  propertySlug?: string;
}) {
  const params = useParams<{ propertySlug?: string }>();
  const propertySlug = resolvePropertySlug(
    suppliedSlug ?? params.propertySlug,
  );
  const [property, setProperty] = useState<PublicProperty | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!propertySlug) {
      setProperty(null);
      setError("This location could not be identified.");
      setLoading(false);
      return;
    }

    const controller = new AbortController();
    setLoading(true);
    setError(null);
    void getPublicProperty(propertySlug, controller.signal)
      .then(setProperty)
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) {
          setError(
            caught instanceof Error
              ? caught.message
              : "We could not load this location.",
          );
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [propertySlug]);

  const location = property ? publicPropertyLocation(property) : "";

  return (
    <div className="public-property">
      <section className="public-home__hero">
        <div className="public-home__hero-backdrop" aria-hidden="true" />
        <div className="public-container public-home__hero-inner">
          <div className="public-home__hero-copy">
            <div className="public-home__eyebrow">
              <strong>Gold Crown Intl</strong>
              <span>{location || "Hotel & Hospitality"}</span>
            </div>
            <h1 className="public-home__hero-title">
              {loading ? "Discover your stay" : property?.name ?? "Location unavailable"}
            </h1>
            <p className="public-home__hero-description">
              {error
                ? error
                : property?.description ||
                  "Explore this location and check room availability for your dates."}
            </p>
            {property ? (
              <Link
                to={publicBranchPath("/rooms", property.slug)}
                className="public-button public-button--primary"
              >
                Explore available rooms
              </Link>
            ) : null}
          </div>
        </div>
      </section>

      <section className="public-home__booking" aria-label="Search availability">
        <div className="public-container">
          <PublicBookingBar initialPropertySlug={property?.slug ?? propertySlug} />
        </div>
      </section>

      {property ? (
        <section className="public-section">
          <div className="public-container public-property__details">
            <div className="public-section__eyebrow">Your stay</div>
            <h2 className="public-section__title">{property.name}</h2>
            {property.slug === "gold-crown-demo-showcase" ? (
              <p role="note">Demo property: sample rates and bookings. No real payments or emails are sent.</p>
            ) : null}
            {location ? <p className="public-section__intro">{location}</p> : null}
            {property.contact?.phone ? (
              <p>
                <a href={`tel:${property.contact.phone}`}>{property.contact.phone}</a>
              </p>
            ) : null}
          </div>
        </section>
      ) : null}
    </div>
  );
}
