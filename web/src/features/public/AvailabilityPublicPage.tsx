import {
  useCallback,
  useEffect,
  useMemo,
} from "react";

import {
  Link,
  useParams,
  useSearchParams,
} from "react-router-dom";

import {
  appConfig,
} from "@/app/config";

import {
  PublicBookingBar,
} from "@/components/public/PublicBookingBar";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  searchPublicAvailability,
  publicPropertyLocation,
  type PublicPropertyOffers,
} from "@/features/public/api";

import {
  publicBranchPath,
  resolvePropertySlug,
} from "@/features/public/routing";
import { accommodationPhotoFallback, HomepagePhoto } from "@/features/public/HomepagePhoto";

import {
  formatMoney,
} from "@/lib/money";

interface AvailabilitySearch {
  arrival: string;

  departure: string;

  adults: number;

  children: number;

  rooms: number;

  location: string;

  page: number;
}

export function AvailabilityPublicPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const routeParams = useParams<{ propertySlug?: string }>();

  const search =
    useMemo(
      () =>
        parseAvailabilitySearch(
          searchParams,
        ),
      [searchParams],
    );
  const propertySlug = resolvePropertySlug(
    routeParams.propertySlug,
    searchParams,
  );

  const loadAvailability =
    useAsync<
      Awaited<ReturnType<typeof searchPublicAvailability>>,
      readonly [
        string,
        AvailabilitySearch,
        string | undefined,
      ]
    >(
      (
        signal,
        organizationSlug,
        requestedSearch,
        requestedPropertySlug,
      ) =>
        searchPublicAvailability(
          organizationSlug,
          {
            property_slug: requestedPropertySlug,
            location: requestedSearch.location,
            check_in: requestedSearch.arrival,
            check_out: requestedSearch.departure,
            adults: requestedSearch.adults,
            children: requestedSearch.children,
            rooms: requestedSearch.rooms,
          },
          requestedSearch.page,
          signal,
        ),
      {
        keepPreviousData: true,
      },
    );

  const runSearch =
    useCallback(() => {
      if (
        !appConfig.publicOrganizationSlug ||
        !search
      ) {
        return;
      }

      void loadAvailability.execute(
        appConfig.publicOrganizationSlug,
        search,
        propertySlug,
      );
    }, [
      loadAvailability.execute,
      search,
      propertySlug,
    ]);

  useEffect(() => {
    runSearch();
  }, [
    runSearch,
  ]);

  const availableProperties =
    useMemo(
      () =>
        (
          loadAvailability
            .data
            ?.properties ??
          []
        ).filter((property) => property.offers.length > 0),
      [
        loadAvailability.data,
      ],
    );
  const offerCount = availableProperties.reduce(
    (total, property) => total + property.offers.length,
    0,
  );

  const nights =
    search
      ? calculateNights(
          search.arrival,
          search.departure,
        )
      : null;

  return (
    <div className="public-availability">
      <AvailabilityHero />

      <section className="public-availability__search">
        <div className="public-container">
          <PublicBookingBar
            compact
            initialPropertySlug={propertySlug}
            initialGroupSearch={searchParams.get("scope") === "group"}
            initialArrival={
              search?.arrival
            }
            initialDeparture={
              search?.departure
            }
            initialAdults={
              search?.adults
            }
            initialChildren={
              search?.children
            }
            initialRooms={
              search?.rooms
            }
            initialLocation={search?.location}
          />
        </div>
      </section>

      <section className="public-section public-availability__results">
        <div className="public-container">
          {!search ? (
            <InvalidSearch />
          ) : !appConfig.publicOrganizationSlug ? (
            <PropertyUnavailable />
          ) : loadAvailability.isLoading ? (
            <LoadingAvailability />
          ) : loadAvailability.isError ? (
            <AvailabilityError
              message={
                loadAvailability
                  .error
                  ?.message ??
                "We could not retrieve availability."
              }
              onRetry={
                runSearch
              }
            />
          ) : (
            <>
              <ResultsHeader
                search={search}
                nights={nights}
                count={offerCount}
              />

              {availableProperties.length >
              0 ? (
                <div className="room-card-grid">
                  {availableProperties.flatMap((property) =>
                    property.offers.map((offer) => (
                      <AvailableRoomCard
                        key={`${property.property.id}-${offer.room_type_id}-${offer.rate_plan_id}`}
                        property={property}
                        offer={offer}
                        search={search}
                      />
                    )),
                  )}
                </div>
              ) : (
                <NoAvailability
                  search={
                    search
                  }
                  propertySlug={propertySlug}
                />
              )}
              {loadAvailability.data &&
              search.page <
                (loadAvailability.data.meta.total_pages ?? 1) ? (
                <div className="public-availability__pagination">
                  <button
                    type="button"
                    className="public-button public-button--outline"
                    onClick={() => {
                      const next = new URLSearchParams(searchParams);
                      next.set("page", String(search.page + 1));
                      setSearchParams(next);
                    }}
                  >
                    Show more stays
                  </button>
                </div>
              ) : null}
            </>
          )}
        </div>
      </section>

      <AvailabilityHelp />
    </div>
  );
}

function AvailabilityHero() {
  return (
    <section className="public-availability__hero">
      <div className="public-container">
        <div className="public-section__eyebrow">
          Find your stay
        </div>

        <h1>
          Check availability
        </h1>

        <p>
          Search your travel dates to see the rooms and prices currently
          returned for your stay.
        </p>
      </div>
    </section>
  );
}

function ResultsHeader({
  search,
  nights,
  count,
}: {
  search:
    AvailabilitySearch;

  nights:
    number | null;

  count: number;
}) {
  return (
    <div className="public-availability__results-header">
      <div>
        <div className="public-section__eyebrow">
          Available stays
        </div>

        <h2>
          {count === 0
            ? "No matching rooms found"
            : `${count} ${
                count === 1
                  ? "room"
                  : "rooms"
              } available`}
        </h2>

        <p>
          {displayDate(
            search.arrival,
          )}
          {" → "}
          {displayDate(
            search.departure,
          )}

          {nights !== null
            ? ` · ${nights} ${
                nights === 1
                  ? "night"
                  : "nights"
              }`
            : ""}

          {` · ${search.adults} ${
            search.adults === 1
              ? "adult"
              : "adults"
          }`}

          {search.children > 0
            ? ` · ${search.children} ${
                search.children === 1
                  ? "child"
                  : "children"
              }`
            : ""}
        </p>
      </div>

      {search.location ? (
        <div className="public-availability__filter">
          Location
          <strong>{search.location}</strong>
        </div>
      ) : null}
    </div>
  );
}

function AvailableRoomCard({
  property,
  offer,
  search,
}: {
  property: PublicPropertyOffers;
  offer: PublicPropertyOffers["offers"][number];
  search: AvailabilitySearch;
}) {
  const address = publicPropertyLocation(property.property);

  return (
    <article className="room-card">
      <div className="room-card__photo">
        <HomepagePhoto
          section="rooms"
          fallback={accommodationPhotoFallback(offer.room_type_name).src}
          fallbackAlt={accommodationPhotoFallback(offer.room_type_name).alt}
          label={`${offer.room_type_name} photos`}
        />
      </div>

      <div className="room-card__body">
        <p className="room-card__location">
          {address || "Gold Crown International"}
        </p>
        <h3>{offer.room_type_name}</h3>
        {property.property.slug === "gold-crown-demo-showcase" ? (
          <p className="room-card__note">Demo stay · Sample price · No real payment</p>
        ) : null}
        <p className="room-card__facts">
          {offer.capacity} guests · {offer.remaining_inventory} available
          {offer.breakfast_included ? " · Breakfast included" : ""}
          {offer.refundable ? " · Refundable" : ""}
        </p>
        <p className="room-card__note">{offer.rate_plan_name}</p>

        <div className="room-card__footer">
          <div className="room-card__price">
            <strong>
              {formatMoney({
                currency: offer.currency,
                minor: offer.total_minor,
              })}
            </strong>
            <span>accommodation total</span>
          </div>
          {search.rooms === 1 ? (
            <Link
              to={bookingUrlForOffer(property, offer, search)}
              className="public-button public-button--dark"
            >
              Select room
            </Link>
          ) : (
            <span className="room-card__note">
              Reduce rooms to one to continue.
            </span>
          )}
        </div>
      </div>
    </article>
  );
}

function RoomFact({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="public-availability__fact">
      <span>
        {label}
      </span>

      <strong>
        {value}
      </strong>
    </div>
  );
}

function InvalidSearch() {
  return (
    <StatePanel
      title="Choose your stay dates"
      description="Enter your arrival, departure, guests, and room requirements above to search current availability."
    />
  );
}

function PropertyUnavailable() {
  return (
    <StatePanel
      title="Availability is temporarily unavailable"
      description="Please contact us for help planning your stay."
    />
  );
}

function LoadingAvailability() {
  return (
    <div
      className="public-availability__state"
      role="status"
    >
      <span className="public-availability__spinner" />

      <h2>
        Checking availability…
      </h2>

      <p>
        We are looking for rooms that match your stay.
      </p>
    </div>
  );
}

function AvailabilityError({
  message,
  onRetry,
}: {
  message: string;

  onRetry: () => void;
}) {
  return (
    <div
      className="public-availability__state public-availability__state--error"
      role="alert"
    >
      <h2>
        Availability could not be loaded
      </h2>

      <p>
        {message}
      </p>

      <button
        type="button"
        className="public-button public-button--dark"
        onClick={
          onRetry
        }
      >
        Try again
      </button>
    </div>
  );
}

function NoAvailability({
  search,
  propertySlug,
}: {
  search: AvailabilitySearch;
  propertySlug?: string;
}) {
  return (
    <div className="public-availability__state">
      <h2>
        No rooms match these dates
      </h2>

      <p>
        Try adjusting your check-in or checkout dates, changing the number of
        rooms, or searching a different location.
      </p>

      <div className="public-availability__state-actions">
        <Link
          to={publicBranchPath("/rooms", propertySlug)}
          className="public-button public-button--dark"
        >
          Explore rooms
        </Link>

        <Link
          to={publicBranchPath(
            `/availability?arrival=${encodeURIComponent(search.arrival)}&departure=${encodeURIComponent(search.departure)}&adults=${search.adults}&children=${search.children}&rooms=${search.rooms}&location=${encodeURIComponent(search.location)}`,
            propertySlug,
          )}
          className="public-button public-button--outline"
        >
          Change search
        </Link>
      </div>
    </div>
  );
}

function StatePanel({
  title,
  description,
}: {
  title: string;

  description: string;
}) {
  return (
    <div className="public-availability__state">
      <h2>
        {title}
      </h2>

      <p>
        {description}
      </p>
    </div>
  );
}

function AvailabilityHelp() {
  return (
    <section className="public-section public-section--dark">
      <div className="public-container public-availability__help">
        <div>
          <div className="public-section__eyebrow">
            Need help?
          </div>

          <h2 className="public-section__title">
            Have a question before you book?
          </h2>
        </div>

        <div>
          <p className="public-section__intro">
            If your stay has specific requirements or you need help choosing a
            room, send an enquiry through the contact page.
          </p>

          <Link
            to="/contact"
            className="public-button public-button--primary public-availability__help-button"
          >
            Contact us
          </Link>
        </div>
      </div>
    </section>
  );
}

function bookingUrlForOffer(
  property: PublicPropertyOffers,
  offer: PublicPropertyOffers["offers"][number],
  search: AvailabilitySearch,
): string {
  const parameters = new URLSearchParams({
    propertyId: property.property.id,
    propertySlug: property.property.slug,
    roomTypeId: offer.room_type_id,
    ratePlanId: offer.rate_plan_id,
    ratePlanName: offer.rate_plan_name,
    roomType: offer.room_type_name,
    arrival: search.arrival,
    departure: search.departure,
    adults: String(search.adults),
    children: String(search.children),
    rooms: String(search.rooms),
  });
  return publicBranchPath(`/book?${parameters.toString()}`, property.property.slug);
}

function parseAvailabilitySearch(
  parameters:
    URLSearchParams,
): AvailabilitySearch | null {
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
    !parseDateInput(
      arrival,
    ) ||
    !parseDateInput(
      departure,
    )
  ) {
    return null;
  }

  const adults =
    positiveInteger(
      parameters.get(
        "adults",
      ),
      2,
    );

  const children =
    nonNegativeInteger(
      parameters.get(
        "children",
      ),
      0,
    );

  const rooms =
    positiveInteger(
      parameters.get(
        "rooms",
      ),
      1,
    );
  const page = positiveInteger(parameters.get("page"), 1);

  return {
    arrival,
    departure,
    adults,
    children,
    rooms,
    location: parameters.get("location")?.trim() ?? "",
    page,
  };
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

