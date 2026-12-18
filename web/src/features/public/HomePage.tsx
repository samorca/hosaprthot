import { useEffect, useState } from "react";
import { Link } from "react-router-dom";

import { appConfig } from "@/app/config";
import { PublicBookingBar } from "@/components/public/PublicBookingBar";
import {
  listPublicProperties,
  searchPublicAvailability,
  publicPropertyLocation,
  type PublicOffer,
  type PublicProperty,
  type PublicPropertyOffers,
} from "@/features/public/api";
import { publicBranchPath } from "@/features/public/routing";
import { accommodationPhotoFallback, HomepagePhoto } from "@/features/public/HomepagePhoto";
import { formatMoney } from "@/lib/money";

import "./guest-home.css";

const experiences = [
  {
    image: "/images/hospitality-dining.jpg",
    section: "dining",
    alt: "Illustrative photograph of a restaurant dining room",
    category: "DINING",
    title: "Good food, great company.",
    description: "Start the day with breakfast or enjoy a meal at the restaurant.",
    detail: "Restaurant · Breakfast · Coffee bar · Room service",
  },
  {
    image: "/images/illustrative-bar.jpg",
    section: "dining",
    alt: "Illustrative photograph of drinks being served at a bar",
    category: "BARS & LOUNGES",
    title: "Raise a glass together.",
    description: "Meet for drinks at the indoor bar or enjoy time together at the pool lounge.",
    detail: "Indoor bar: up to 50 guests · Pool lounge: up to 60 guests",
  },
  {
    image: "/images/hospitality-resort.jpg",
    section: "events",
    alt: "Illustrative photograph of a swimming pool and lounge",
    category: "POOL & RELAXATION",
    title: "Slow down by the pool.",
    description: "Take a refreshing swim or spend time relaxing by the pool.",
    detail: "Swimming pool · Jacuzzi · Pool lounge",
  },
  {
    image: "/images/hospitality-hotel.jpg",
    section: "events",
    alt: "Illustrative photograph of a poolside venue at night",
    category: "ENTERTAINMENT & EVENTS",
    title: "Make the occasion memorable.",
    description: "Bring people together for a conference, wedding, birthday, baby shower, pool party or private function.",
    detail: "Meetings · Celebrations · Pool parties · Private functions",
  },
  {
    image: "/images/hospitality-wellness.jpg",
    section: "spa",
    alt: "Illustrative photograph of spa amenities",
    category: "REST & RESTORE",
    title: "A moment just for you.",
    description: "Take time to slow down and recharge with a spa massage during your visit.",
    detail: "Spa · Massage · Relaxation",
  },
] as const;

const galleryPhotos = [
  { src: "/images/illustrative-apartment.jpg", alt: "Illustrative apartment living area", title: "Apartment living" },
  { src: "/images/illustrative-apartment-bedroom.jpg", alt: "Illustrative studio apartment bedroom", title: "Apartment bedroom" },
  { src: "/images/illustrative-pool.jpg", alt: "Illustrative swimming pool with loungers", title: "Swimming pool" },
  { src: "/images/hospitality-resort.jpg", alt: "Illustrative poolside relaxation area", title: "Poolside relaxation" },
  { src: "/images/illustrative-bar-lounge.jpg", alt: "Illustrative hotel bar and lounge", title: "Bar and lounge" },
  { src: "/images/illustrative-bar.jpg", alt: "Illustrative drinks being served at a bar", title: "Drinks at the bar" },
] as const;

function Arrow() {
  return <span aria-hidden="true">↗</span>;
}

export function HomePage() {
  return (
    <div className="guest-home">
      <section className="guest-hero">
        <HomepagePhoto section="hero" fallback="/images/hospitality-resort.jpg" fallbackAlt="Illustrative resort pool" label="Homepage" hero />
        <div className="guest-wrap guest-hero__content">
          <p className="guest-kicker guest-kicker--light"><span /> WELCOME TO GOLD CROWN INTERNATIONAL</p>
          <h1>Stay beautifully.<br /><em>Feel at home.</em></h1>
          <p className="guest-hero__lead">
            A warm welcome, thoughtful comfort and memorable moments await.
            Discover a place to relax, connect and enjoy every part of your stay.
          </p>
          <div className="guest-actions">
            <Link to="/availability" className="guest-button guest-button--gold">Check availability <Arrow /></Link>
            <Link to="/rooms" className="guest-button guest-button--ghost">Explore rooms <Arrow /></Link>
          </div>
          <div className="guest-hero__bottom">
            <span>HOSPITALITY, FROM THE HEART</span>
            <a href="#welcome">DISCOVER GOLD CROWN <span aria-hidden="true">↓</span></a>
          </div>
        </div>
      </section>

      <section className="guest-search" aria-label="Search for a stay">
        <div className="guest-wrap">
          <div className="guest-search__heading">
            <div><p className="guest-kicker"><span /> YOUR NEXT STAY</p><h2>Find your room.</h2></div>
            <p>Choose your dates and find a stay that suits your plans.</p>
          </div>
          <PublicBookingBar />
          <p className="guest-search__note">Booking requests are reviewed by the hotel before confirmation and payment instructions are sent.</p>
        </div>
      </section>

      <section className="guest-section guest-gallery" aria-labelledby="guest-gallery-heading">
        <div className="guest-wrap">
          <div className="guest-heading">
            <div>
              <p className="guest-kicker"><span /> STAY, RELAX &amp; UNWIND</p>
              <h2 id="guest-gallery-heading">Discover more of <em>your stay.</em></h2>
            </div>
            <p>Explore apartments, poolside relaxation and spaces to meet for a drink.</p>
          </div>
          <div className="guest-gallery__grid">
            {galleryPhotos.map((photo) => (
              <figure className="guest-gallery__photo" key={photo.src}>
                <img src={photo.src} alt={photo.alt} loading="lazy" />
                <figcaption>{photo.title}</figcaption>
              </figure>
            ))}
          </div>
          <p className="guest-gallery__note">Illustrative photos; please contact us for details and photographs of our actual facilities.</p>
          <div className="guest-gallery__actions">
            <Link to="/availability" className="guest-button guest-button--gold">Find a stay <Arrow /></Link>
            <Link to="/contact" className="guest-text-link">ASK ABOUT OUR FACILITIES <Arrow /></Link>
          </div>
        </div>
      </section>

      <section className="guest-section guest-intro" id="welcome">
        <div className="guest-wrap guest-intro__grid">
          <div><p className="guest-kicker"><span /> A WARMER WELCOME</p><h2>Come for the stay.<br /><em>Remember the feeling.</em></h2></div>
          <div className="guest-intro__copy">
            <p>At Gold Crown International in Johannesburg South, hospitality is about more than a room. Settle in, share a meal, enjoy the pool or bring people together for a special occasion.</p>
            <Link to="/about" className="guest-text-link">DISCOVER OUR STORY <Arrow /></Link>
          </div>
        </div>
      </section>

      <section className="guest-section guest-featured-stays" id="accommodation">
        <div className="guest-wrap">
          <div className="guest-heading">
            <div>
              <p className="guest-kicker"><span /> ROOMS & APARTMENTS</p>
              <h2>Find a stay that<br /><em>feels just right.</em></h2>
            </div>
            <p>Explore accommodation options, illustrative photos and one-night rates.</p>
          </div>
          <FeaturedStays />
        </div>
      </section>

      <section className="guest-section guest-rooms">
        <div className="guest-wrap guest-split">
          <div className="guest-rooms__visual">
            <HomepagePhoto section="rooms" fallback="/images/illustrative-bedroom.jpg" fallbackAlt="Illustrative hotel bedroom" label="Rooms" />
            <div className="guest-rooms__visual-copy"><span>REST EASY</span>
            <strong>Comfort for<br />every journey.</strong></div>
          </div>
          <div className="guest-split__copy">
            <p className="guest-kicker"><span /> ROOMS & STAYS</p>
            <h2>Make yourself <em>comfortable.</em></h2>
            <p>From budget, standard and family rooms to suites, find a stay for business, a family visit or a special occasion. Ask our team about Jacuzzi suites and short stays.</p>
            <p>Explore available rooms and rates for your dates, then send a booking request for our team to review.</p>
            <Link to="/rooms" className="guest-text-link">EXPLORE ROOMS <Arrow /></Link>
          </div>
        </div>
      </section>

      <section className="guest-section guest-apartments" aria-labelledby="guest-apartments-heading">
        <div className="guest-wrap guest-split">
          <div className="guest-apartments__visual">
            <HomepagePhoto
              section="rooms"
              fallback="/images/illustrative-apartment.jpg"
              fallbackAlt="Illustrative photograph of an apartment living area"
              label="Rooms and apartments"
            />
          </div>
          <div className="guest-split__copy">
            <p className="guest-kicker"><span /> APARTMENTS & LONGER STAYS</p>
            <h2 id="guest-apartments-heading">More space to <em>feel at home.</em></h2>
            <p>Discover apartment stays for your visit. Search your dates to see current options, locations and prices.</p>
            <Link to="/availability" className="guest-text-link">EXPLORE AVAILABLE STAYS <Arrow /></Link>
          </div>
        </div>
      </section>

      <section className="guest-section guest-experiences" id="experiences">
        <div className="guest-wrap">
          <div className="guest-heading">
            <div><p className="guest-kicker"><span /> MORE TO ENJOY</p><h2>Moments made<br /><em>for enjoying.</em></h2></div>
            <p>Discover our bars, swimming pool, dining, entertainment and relaxing spa experiences.</p>
          </div>
          <div className="guest-experience-grid">
            {experiences.map((experience) => (
              <article className="guest-experience" key={experience.title}>
                <HomepagePhoto section={experience.section} fallback={experience.image} fallbackAlt={experience.alt} label={experience.category} />
                <div className="guest-experience__body">
                  <span>{experience.category}</span>
                  <h3>{experience.title}</h3>
                  <p>{experience.description}</p>
                  <p className="guest-experience__detail">{experience.detail}</p>
                </div>
              </article>
            ))}
          </div>
          <p className="guest-experiences__note">
            Dining, bar, pool, events and spa arrangements are handled by our team. Contact us for availability, prices and bookings.
          </p>
          <Link to="/contact" className="guest-text-link">ENQUIRE ABOUT AN EXPERIENCE <Arrow /></Link>
        </div>
      </section>

      <section className="guest-section guest-amenities" aria-labelledby="guest-amenities-heading">
        <div className="guest-wrap">
          <div className="guest-heading">
            <div><p className="guest-kicker"><span /> DURING YOUR STAY</p><h2 id="guest-amenities-heading">A little more <em>to enjoy.</em></h2></div>
            <p>Discover amenities offered at our Johannesburg South hotel. Please ask our team about availability and any additional charges.</p>
          </div>
          <ul className="guest-amenities__list">
            <li>Swimming pool &amp; Jacuzzi</li>
            <li>Free Wi-Fi</li>
            <li>24-hour reception</li>
            <li>Free private parking</li>
            <li>Restaurant &amp; breakfast</li>
            <li>Room service</li>
            <li>Spa &amp; massage</li>
            <li>Meeting &amp; event spaces</li>
          </ul>
        </div>
      </section>

      <PropertiesSection />

      <section className="guest-final">
        <div className="guest-wrap guest-final__inner">
          <p className="guest-kicker guest-kicker--light"><span /> WE LOOK FORWARD TO WELCOMING YOU</p>
          <h2>Your next memorable<br /><em>stay begins here.</em></h2>
          <p>Choose your dates and let us help you plan your stay at Gold Crown International.</p>
          <div className="guest-actions">
            <Link to="/availability" className="guest-button guest-button--gold">Check availability <Arrow /></Link>
            <Link to="/rooms" className="guest-button guest-button--ghost">Explore rooms <Arrow /></Link>
          </div>
          <small className="guest-final__photo-note">Background photograph is illustrative.</small>
        </div>
      </section>
    </div>
  );
}

interface FeaturedStay {
  property: PublicPropertyOffers["property"];
  offer: PublicOffer;
  arrival: string;
  departure: string;
}

export function FeaturedStays({ propertySlug }: { propertySlug?: string }) {
  const [stays, setStays] = useState<FeaturedStay[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const organizationSlug = appConfig.publicOrganizationSlug;
    if (!organizationSlug) {
      setLoading(false);
      setError("Accommodation pricing is not configured yet.");
      return;
    }

    const controller = new AbortController();
    const { arrival, departure } = nextNightDates();
    void searchPublicAvailability(
      organizationSlug,
      {
        property_slug: propertySlug,
        check_in: arrival,
        check_out: departure,
        adults: 2,
        children: 0,
        rooms: 1,
      },
      1,
      controller.signal,
    )
      .then((result) => {
        if (controller.signal.aborted) return;
        setStays(
          result.properties.flatMap((property) =>
            property.offers.map((offer) => ({
              property: property.property,
              offer,
              arrival,
              departure,
            })),
          ).slice(0, 6),
        );
      })
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) {
          console.error("Could not load featured accommodation rates", caught);
          setError("Current accommodation prices could not be loaded. Please try the date search or contact our team.");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, [propertySlug]);

  if (loading) {
    return <p role="status">Loading available rooms, apartments and rates…</p>;
  }

  if (error) {
    return <p role="alert">{error}</p>;
  }

  if (!stays.length) {
    return (
      <div className="guest-featured-stays__empty">
        <p>No accommodation is available for the sample dates. Choose your own dates to check current availability and prices.</p>
        <Link to="/availability" className="guest-button guest-button--gold">Search dates <Arrow /></Link>
      </div>
    );
  }

  return (
    <div className="guest-featured-stays__grid">
      {stays.map(({ property, offer, arrival, departure }) => (
        <article className="guest-featured-stay" key={`${property.id}-${offer.room_type_id}-${offer.rate_plan_id}`}>
          <HomepagePhoto
            section="rooms"
            fallback={accommodationPhotoFallback(offer.room_type_name).src}
            fallbackAlt={accommodationPhotoFallback(offer.room_type_name).alt}
            label={`${offer.room_type_name} photos`}
          />
          <div className="guest-featured-stay__body">
            <p className="guest-featured-stay__location">
              {publicPropertyLocation(property) || "Gold Crown International"}
            </p>
            <h3>{offer.room_type_name}</h3>
            <p className="guest-featured-stay__facts">
              Up to {offer.capacity} guests · {offer.remaining_inventory} available
            </p>
            <p className="guest-featured-stay__price">
              From {formatMoney({ currency: offer.currency, minor: offer.total_minor })} <span>/ night</span>
            </p>
            <Link
              to={featuredBookingUrl(property, offer, arrival, departure)}
              className="guest-button guest-button--gold"
            >
              View & request booking <Arrow />
            </Link>
          </div>
        </article>
      ))}
    </div>
  );
}

function nextNightDates(): { arrival: string; departure: string } {
  const arrival = new Date();
  arrival.setDate(arrival.getDate() + 1);
  const departure = new Date(arrival);
  departure.setDate(departure.getDate() + 1);
  return {
    arrival: localDateKey(arrival),
    departure: localDateKey(departure),
  };
}

function localDateKey(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function featuredBookingUrl(
  property: PublicPropertyOffers["property"],
  offer: PublicOffer,
  arrival: string,
  departure: string,
): string {
  const params = new URLSearchParams({
    propertyId: property.id,
    propertySlug: property.slug,
    roomTypeId: offer.room_type_id,
    ratePlanId: offer.rate_plan_id,
    ratePlanName: offer.rate_plan_name,
    roomType: offer.room_type_name,
    arrival,
    departure,
    adults: "2",
    children: "0",
    rooms: "1",
  });
  return publicBranchPath(`/book?${params.toString()}`, property.slug);
}

function PropertiesSection() {
  const [properties, setProperties] = useState<PublicProperty[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!appConfig.publicOrganizationSlug) {
      setLoading(false);
      setError("Our property directory is not available right now.");
      return;
    }

    const controller = new AbortController();
    void listPublicProperties(appConfig.publicOrganizationSlug, "", controller.signal)
      .then(setProperties)
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) {
          setError(caught instanceof Error ? caught.message : "We could not load our properties.");
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });

    return () => controller.abort();
  }, []);

  return (
    <section className="guest-section guest-properties" id="properties">
      <div className="guest-wrap">
        <div className="guest-heading">
          <div><p className="guest-kicker"><span /> FIND YOUR PLACE</p><h2>Discover <em>Gold Crown.</em></h2></div>
          <p>Explore our available properties and find the right setting for your next visit.</p>
        </div>
        {loading ? <p role="status">Loading our properties…</p> : error ? (
          <p role="alert">{error}</p>
        ) : properties.length ? (
          <div className="guest-property-grid">
            {properties.slice(0, 3).map((property) => {
              const location = [property.address?.city, property.address?.region, property.address?.country_code].filter(Boolean).join(", ");
              return (
                <article className="guest-property" key={property.id}>
                  <p className="guest-property__label">GOLD CROWN INTERNATIONAL</p>
                  <h3>{property.name}</h3>
                  <p>{location || property.description || "Discover this property and search availability for your stay."}</p>
                  <Link to={publicBranchPath("/", property.slug)} className="guest-text-link">VIEW PROPERTY <Arrow /></Link>
                </article>
              );
            })}
          </div>
        ) : <p>No properties are available to browse right now.</p>}
        <Link to="/availability" className="guest-properties__link">SEARCH ALL PROPERTIES <Arrow /></Link>
      </div>
    </section>
  );
}
