import {
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";

import {
  useParams,
  useNavigate,
} from "react-router-dom";

import {
  getHostPropertySlug,
} from "@/features/public/routing";
import {
  BookingDateCalendar,
} from "@/components/public/BookingDateCalendar";

export interface PublicBookingBarProps {
  compact?: boolean;

  initialArrival?: string;

  initialDeparture?: string;

  initialAdults?: number;

  initialChildren?: number;

  initialRooms?: number;

  initialPropertySlug?: string;

  initialGroupSearch?: boolean;

  initialLocation?: string;

  className?: string;
}

interface BookingBarState {
  arrival: string;

  departure: string;

  adults: string;

  children: string;

  rooms: string;

  propertySlug: string;

  location: string;
}

interface BookingBarErrors {
  arrival?: string;

  departure?: string;

  adults?: string;

  children?: string;

  rooms?: string;
}

export function PublicBookingBar({
  compact = false,
  initialArrival,
  initialDeparture,
  initialAdults = 2,
  initialChildren = 0,
  initialRooms = 1,
  initialPropertySlug,
  initialGroupSearch = false,
  initialLocation = "",
  className,
}: PublicBookingBarProps) {
  const navigate = useNavigate();
  const params = useParams<{ propertySlug?: string }>();

  const defaults =
    useMemo(
      defaultStayDates,
      [],
    );

  const [form, setForm] =
    useState<BookingBarState>(
      {
        arrival:
          initialArrival ??
          defaults.arrival,

        departure:
          initialDeparture ??
          defaults.departure,

        adults:
          String(
            initialAdults,
          ),

        children:
          String(
            initialChildren,
          ),

        rooms:
          String(
            initialRooms,
          ),

        propertySlug:
          initialGroupSearch
            ? ""
            : initialPropertySlug ??
              params.propertySlug ??
              getHostPropertySlug() ??
              "",

        location: initialLocation,
      },
    );

  const [calendarOpen, setCalendarOpen] = useState(false);
  const [calendarMonth, setCalendarMonth] = useState(() =>
    startOfMonth(new Date()),
  );
  const [selectingDeparture, setSelectingDeparture] = useState(false);

  useEffect(() => {
    setForm((current) => ({
      ...current,
      arrival: initialArrival ?? current.arrival,
      departure: initialDeparture ?? current.departure,
      adults: String(initialAdults),
      children: String(initialChildren),
      rooms: String(initialRooms),
      propertySlug: initialGroupSearch
        ? ""
        : initialPropertySlug ??
          params.propertySlug ??
          getHostPropertySlug() ??
          current.propertySlug,
      location: initialLocation,
    }));
    setCalendarOpen(false);
    setSelectingDeparture(false);
  }, [
    initialArrival,
    initialDeparture,
    initialAdults,
    initialChildren,
    initialRooms,
    initialPropertySlug,
    initialGroupSearch,
    initialLocation,
    params.propertySlug,
  ]);

  const [
    errors,
    setErrors,
  ] = useState<BookingBarErrors>(
    {},
  );

  const updateField = <
    K extends keyof BookingBarState,
  >(
    field: K,
    value:
      BookingBarState[K],
  ) => {
    if (field === "arrival" || field === "departure") {
      setSelectingDeparture(false);
    }

    setForm(
      (current) => ({
        ...current,
        [field]: value,
      }),
    );

    setErrors(
      (current) => ({
        ...current,
        [field]: undefined,
      }),
    );
  };

  const openCalendar = () => {
    const arrival = parseDateInput(form.arrival);
    const today = parseDateInput(todayDateInputValue());
    const monthToShow =
      arrival && today && arrival.getTime() >= today.getTime()
        ? arrival
        : today ?? new Date();
    setCalendarMonth(startOfMonth(monthToShow));
    setSelectingDeparture(false);
    setCalendarOpen((current) => !current);
  };

  const selectCalendarDate = (date: Date) => {
    const value = toDateInputValue(date);
    if (!selectingDeparture) {
      setForm((current) => ({
        ...current,
        arrival: value,
        departure: "",
      }));
      setErrors((current) => ({
        ...current,
        arrival: undefined,
        departure: undefined,
      }));
      setSelectingDeparture(true);
      return;
    }

    const arrival = parseDateInput(form.arrival);
    if (!arrival || date <= arrival) {
      setForm((current) => ({
        ...current,
        arrival: value,
        departure: "",
      }));
      setErrors((current) => ({
        ...current,
        arrival: undefined,
        departure: undefined,
      }));
      setSelectingDeparture(true);
      return;
    }

    setForm((current) => ({
      ...current,
      departure: value,
    }));
    setErrors((current) => ({
      ...current,
      departure: undefined,
    }));
    setSelectingDeparture(false);
    setCalendarOpen(false);
  };

  const handleSubmit = (
    event:
      FormEvent<HTMLFormElement>,
  ) => {
    event.preventDefault();

    const validation =
      validateBookingBar(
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

    const parameters =
      new URLSearchParams();

    const hostPropertySlug = getHostPropertySlug();
    const propertySlug = form.propertySlug;
    const basePath = propertySlug
      ? propertySlug === hostPropertySlug && !params.propertySlug
        ? ""
        : `/${encodeURIComponent(propertySlug)}`
      : "";

    parameters.set(
      "arrival",
      form.arrival,
    );

    parameters.set(
      "departure",
      form.departure,
    );

    parameters.set(
      "adults",
      form.adults,
    );

    parameters.set(
      "children",
      form.children ||
        "0",
    );

    parameters.set(
      "rooms",
      form.rooms,
    );

    if (form.location.trim()) {
      parameters.set("location", form.location.trim());
    }
    if (propertySlug && !basePath) {
      parameters.set("property_slug", propertySlug);
    }
    if (!propertySlug) {
      parameters.set("scope", "group");
    }

    navigate(
      `${basePath}/availability?${parameters.toString()}`,
    );
  };

  const nights =
    stayNights(
      form.arrival,
      form.departure,
    );

  const classes = [
    "public-booking-bar",

    compact
      ? "public-booking-bar--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <form
      className={classes}
      onSubmit={
        handleSubmit
      }
      noValidate
    >
      <div className="public-booking-bar__field">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-location"
        >
          Search location
        </label>
        <input
          id="public-booking-location"
          className="public-booking-bar__input"
          value={form.location}
          placeholder="City or area"
          onChange={(event) => updateField("location", event.target.value)}
        />
      </div>

      <div className="public-booking-bar__field">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-arrival"
        >
          Check in
        </label>

        <input
          id="public-booking-arrival"
          type="date"
          className={[
            "public-booking-bar__input",

            errors.arrival
              ? "public-booking-bar__input--error"
              : "",
          ]
            .filter(Boolean)
            .join(" ")}
          value={
            form.arrival
          }
          min={todayDateInputValue()}
          required
          onChange={(
            event,
          ) => {
            updateField(
              "arrival",
              event.target
                .value,
            );
          }}
        />
        <button
          type="button"
          className="public-booking-bar__calendar-toggle"
          aria-expanded={calendarOpen}
          aria-controls={calendarOpen ? "public-booking-date-calendar" : undefined}
          onClick={openCalendar}
        >
          {calendarOpen ? "Close calendar" : "Choose dates on calendar"}
        </button>

        {errors.arrival ? (
          <span className="public-booking-bar__error">
            {errors.arrival}
          </span>
        ) : null}
      </div>

      <div className="public-booking-bar__field">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-departure"
        >
          Check out
        </label>

        <input
          id="public-booking-departure"
          type="date"
          className={[
            "public-booking-bar__input",

            errors.departure
              ? "public-booking-bar__input--error"
              : "",
          ]
            .filter(Boolean)
            .join(" ")}
          value={
            form.departure
          }
          min={form.arrival ? dateAfter(form.arrival) : todayDateInputValue()}
          required
          onChange={(
            event,
          ) => {
            updateField(
              "departure",
              event.target
                .value,
            );
          }}
        />

        {errors.departure ? (
          <span className="public-booking-bar__error">
            {
              errors.departure
            }
          </span>
        ) : null}
      </div>

      {calendarOpen ? (
        <div id="public-booking-date-calendar" className="public-booking-bar__calendar">
          <BookingDateCalendar
            month={calendarMonth}
            arrival={form.arrival}
            departure={form.departure}
            minDate={todayDateInputValue()}
            selectingDeparture={selectingDeparture}
            onMonthChange={setCalendarMonth}
            onSelectDate={selectCalendarDate}
          />
        </div>
      ) : null}

      <div className="public-booking-bar__field public-booking-bar__field--small">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-adults"
        >
          Adults
        </label>

        <select
          id="public-booking-adults"
          className="public-booking-bar__input"
          value={
            form.adults
          }
          onChange={(
            event,
          ) => {
            updateField(
              "adults",
              event.target
                .value,
            );
          }}
        >
          {range(
            1,
            8,
          ).map(
            (value) => (
              <option
                key={value}
                value={value}
              >
                {value}
              </option>
            ),
          )}
        </select>

        {errors.adults ? (
          <span className="public-booking-bar__error">
            {errors.adults}
          </span>
        ) : null}
      </div>

      <div className="public-booking-bar__field public-booking-bar__field--small">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-children"
        >
          Children
        </label>

        <select
          id="public-booking-children"
          className="public-booking-bar__input"
          value={
            form.children
          }
          onChange={(
            event,
          ) => {
            updateField(
              "children",
              event.target
                .value,
            );
          }}
        >
          {range(
            0,
            6,
          ).map(
            (value) => (
              <option
                key={value}
                value={value}
              >
                {value}
              </option>
            ),
          )}
        </select>

        {errors.children ? (
          <span className="public-booking-bar__error">
            {
              errors.children
            }
          </span>
        ) : null}
      </div>

      <div className="public-booking-bar__field public-booking-bar__field--small">
        <label
          className="public-booking-bar__label"
          htmlFor="public-booking-rooms"
        >
          Rooms
        </label>

        <select
          id="public-booking-rooms"
          className="public-booking-bar__input"
          value={
            form.rooms
          }
          onChange={(
            event,
          ) => {
            updateField(
              "rooms",
              event.target
                .value,
            );
          }}
        >
          {range(
            1,
            5,
          ).map(
            (value) => (
              <option
                key={value}
                value={value}
              >
                {value}
              </option>
            ),
          )}
        </select>

        {errors.rooms ? (
          <span className="public-booking-bar__error">
            {errors.rooms}
          </span>
        ) : null}
      </div>

      {!compact ? (
        <div className="public-booking-bar__stay">
          <span>
            Stay
          </span>

          <strong>
            {nights === null
              ? "Select dates"
              : `${nights} ${
                  nights === 1
                    ? "night"
                    : "nights"
                }`}
          </strong>
        </div>
      ) : null}

      <button
        type="submit"
        className="public-booking-bar__submit"
      >
        <span>
          Check availability
        </span>

        <ArrowIcon />
      </button>
    </form>
  );
}

function validateBookingBar(
  form:
    BookingBarState,
): BookingBarErrors {
  const errors:
    BookingBarErrors = {};

  const arrival =
    parseDateInput(
      form.arrival,
    );

  const departure =
    parseDateInput(
      form.departure,
    );
  const today =
    parseDateInput(todayDateInputValue());

  if (!arrival) {
    errors.arrival =
      "Select a valid check-in date.";
  } else if (today && arrival < today) {
    errors.arrival =
      "Check-in date cannot be in the past.";
  }

  if (!departure) {
    errors.departure =
      "Select a valid checkout date.";
  }

  if (
    arrival &&
    departure &&
    departure.getTime() <=
      arrival.getTime()
  ) {
    errors.departure =
      "Checkout must be after check-in.";
  }

  const adults =
    Number(
      form.adults,
    );

  if (
    !Number.isInteger(
      adults,
    ) ||
    adults < 1
  ) {
    errors.adults =
      "At least one adult is required.";
  }

  const children =
    Number(
      form.children,
    );

  if (
    !Number.isInteger(
      children,
    ) ||
    children < 0
  ) {
    errors.children =
      "Invalid number of children.";
  }

  const rooms =
    Number(
      form.rooms,
    );

  if (
    !Number.isInteger(
      rooms,
    ) ||
    rooms < 1
  ) {
    errors.rooms =
      "At least one room is required.";
  }

  return errors;
}

function stayNights(
  arrival:
    string,
  departure:
    string,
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

function defaultStayDates() {
  const arrival =
    new Date();

  arrival.setHours(
    12,
    0,
    0,
    0,
  );

  const departure =
    new Date(
      arrival,
    );

  departure.setDate(
    departure.getDate() + 1,
  );

  return {
    arrival:
      toDateInputValue(
        arrival,
      ),

    departure:
      toDateInputValue(
        departure,
      ),
  };
}

function todayDateInputValue(): string {
  return toDateInputValue(new Date());
}

function dateAfter(value: string): string {
  const date = parseDateInput(value);
  if (!date) {
    return todayDateInputValue();
  }
  date.setDate(date.getDate() + 1);
  return toDateInputValue(date);
}

function startOfMonth(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), 1, 12);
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

function toDateInputValue(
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

  return `${year}-${month}-${day}`;
}

function range(
  from: number,
  to: number,
): number[] {
  return Array.from(
    {
      length:
        to - from + 1,
    },
    (
      _,
      index,
    ) =>
      from + index,
  );
}

function ArrowIcon() {
  return (
    <svg
      width="17"
      height="17"
      viewBox="0 0 18 18"
      fill="none"
      aria-hidden="true"
      focusable="false"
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
