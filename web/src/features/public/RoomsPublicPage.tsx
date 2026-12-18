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

import { FeaturedStays } from "@/features/public/HomePage";

import {
  getPublicProperty,
  publicPropertyLocation,
  type PublicProperty,
} from "@/features/public/api";

import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";

export function RoomsPublicPage() {
  const { propertySlug: routeSlug } = useParams<{ propertySlug?: string }>();
  const propertySlug = resolvePropertySlug(routeSlug);
  const [property, setProperty] = useState<PublicProperty | null>(null);
  const [propertyError, setPropertyError] = useState<string | null>(null);
  const [loading, setLoading] = useState(Boolean(propertySlug));

  useEffect(() => {
    if (!propertySlug) {
      setProperty(null);
      setPropertyError(null);
      setLoading(false);
      return;
    }

    const controller = new AbortController();
    setLoading(true);
    setPropertyError(null);
    void getPublicProperty(propertySlug, controller.signal)
      .then(setProperty)
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) {
          setPropertyError(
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
    <div className="public-rooms">
      <section className="public-rooms__hero">
        <div className="public-rooms__hero-background" aria-hidden="true" />
        <div className="public-container public-rooms__hero-inner">
          <div>
            <div className="public-rooms__eyebrow">
              Rooms & stays
            </div>
            <h1>
              {loading
                ? "Explore your stay"
                : property
                  ? `Stay at ${property.name}`
                  : "Find your room"}
            </h1>
            <p>
              Search by hotel area and choose your travel dates to see
              available stays and current prices. Contact us for the exact
              room or apartment address.
            </p>
            {location ? <p>{location}</p> : null}
            {propertyError ? <p role="alert">{propertyError}</p> : null}
          </div>
        </div>
      </section>

      <section className="public-home__booking" aria-label="Search rooms and rates">
        <div className="public-container">
          <PublicBookingBar initialPropertySlug={property?.slug ?? propertySlug} />
        </div>
      </section>

      <section className="public-section public-section--soft">
        <div className="public-container">
          <div className="public-rooms__directory-header">
            <div>
              <div className="public-section__eyebrow">Live availability</div>
              <h2 className="public-rooms__section-title">
                Compare rooms that can actually be booked.
              </h2>
            </div>
            <Link
              to={publicBranchPath("/availability", propertySlug)}
              className="public-rooms__text-link"
            >
              Check availability
            </Link>
          </div>
          <p className="public-section__intro">
            Preview a one-night stay below, or select your dates above to see matching rooms and prices.
          </p>
          <div className="guest-home">
            <FeaturedStays propertySlug={propertySlug} />
          </div>
        </div>
      </section>
    </div>
  );
}
