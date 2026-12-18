interface BookingDateCalendarProps {
  month: Date;
  arrival: string;
  departure: string;
  minDate: string;
  selectingDeparture: boolean;
  onMonthChange: (month: Date) => void;
  onSelectDate: (date: Date) => void;
}

const weekDays = ["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"];

export function BookingDateCalendar({
  month,
  arrival,
  departure,
  minDate,
  selectingDeparture,
  onMonthChange,
  onSelectDate,
}: BookingDateCalendarProps) {
  const secondMonth = addMonths(month, 1);
  const firstMonth = startOfMonth(new Date());
  const previousMonth = addMonths(month, -1);
  const canGoBack =
    previousMonth.getTime() >= firstMonth.getTime();

  return (
    <div
      className="public-booking-calendar"
      role="group"
      aria-label="Choose check-in and check-out dates"
    >
      <div className="public-booking-calendar__toolbar">
        <button
          type="button"
          className="public-booking-calendar__nav"
          aria-label="Show previous month"
          disabled={!canGoBack}
          onClick={() => onMonthChange(previousMonth)}
        >
          ‹
        </button>
        <p aria-live="polite">
          {selectingDeparture ? "Choose your check-out date" : "Choose your check-in date"}
        </p>
        <button
          type="button"
          className="public-booking-calendar__nav"
          aria-label="Show next month"
          onClick={() => onMonthChange(addMonths(month, 1))}
        >
          ›
        </button>
      </div>

      <div className="public-booking-calendar__months">
        <CalendarMonth
          month={month}
          arrival={arrival}
          departure={departure}
          minDate={minDate}
          selectingDeparture={selectingDeparture}
          onSelectDate={onSelectDate}
        />
        <CalendarMonth
          month={secondMonth}
          arrival={arrival}
          departure={departure}
          minDate={minDate}
          selectingDeparture={selectingDeparture}
          onSelectDate={onSelectDate}
        />
      </div>
    </div>
  );
}

function CalendarMonth({
  month,
  arrival,
  departure,
  minDate,
  selectingDeparture,
  onSelectDate,
}: Omit<BookingDateCalendarProps, "month" | "onMonthChange"> & {
  month: Date;
}) {
  const year = month.getFullYear();
  const monthIndex = month.getMonth();
  const dayCount = new Date(year, monthIndex + 1, 0).getDate();
  const leadingDays = (new Date(year, monthIndex, 1).getDay() + 6) % 7;

  return (
    <section className="public-booking-calendar__month" aria-label={monthLabel(month)}>
      <h3>{monthLabel(month)}</h3>
      <div className="public-booking-calendar__grid">
        {weekDays.map((day) => (
          <span key={day} className="public-booking-calendar__weekday">
            {day}
          </span>
        ))}
        {Array.from({ length: leadingDays }, (_, index) => (
          <span
            key={`blank-${index}`}
            className="public-booking-calendar__blank"
            aria-hidden="true"
          />
        ))}
        {Array.from({ length: dayCount }, (_, index) => {
          const date = new Date(year, monthIndex, index + 1, 12);
          const value = toDateValue(date);
          const isArrival = value === arrival;
          const isDeparture = value === departure;
          const isBetween = arrival < value && value < departure;
          const disabled =
            value < minDate ||
            (selectingDeparture && (!arrival || value <= arrival));
          const classes = [
            "public-booking-calendar__day",
            isArrival || isDeparture
              ? "public-booking-calendar__day--selected"
              : "",
            isBetween ? "public-booking-calendar__day--between" : "",
          ].filter(Boolean).join(" ");

          return (
            <button
              key={value}
              type="button"
              className={classes}
              disabled={disabled}
              aria-pressed={isArrival || isDeparture}
              aria-label={date.toLocaleDateString("en-ZA", {
                weekday: "long",
                day: "numeric",
                month: "long",
                year: "numeric",
              })}
              onClick={() => onSelectDate(date)}
            >
              {index + 1}
            </button>
          );
        })}
      </div>
    </section>
  );
}

function addMonths(date: Date, amount: number): Date {
  return new Date(date.getFullYear(), date.getMonth() + amount, 1, 12);
}

function startOfMonth(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), 1, 12);
}

function monthLabel(date: Date): string {
  return date.toLocaleDateString("en-ZA", {
    month: "long",
    year: "numeric",
  });
}

function toDateValue(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}
