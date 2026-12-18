import type {
  ReportingQuery,
} from "@/features/reporting/types";

/**
 * Builds an inclusive timestamp range for the current calendar day in the
 * property's timezone.
 */
export function currentPropertyDayQuery(
  timeZone: string,
  now: Date = new Date(),
): ReportingQuery {
  const dateFormatter =
    new Intl.DateTimeFormat(
      "en-CA",
      {
        timeZone,
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
      },
    );

  const currentDate =
    dateKey(
      dateFormatter,
      now,
    );

  const [year, month, day] =
    dateComponents(currentDate);

  const nextDate =
    new Date(
      Date.UTC(
        year,
        month - 1,
        day + 1,
      ),
    )
      .toISOString()
      .slice(0, 10);

  const from =
    firstInstantOfLocalDate(
      currentDate,
      dateFormatter,
    );

  const nextDay =
    firstInstantOfLocalDate(
      nextDate,
      dateFormatter,
    );

  return {
    from:
      from.toISOString(),
    to:
      new Date(
        nextDay.getTime() -
          1,
      ).toISOString(),
  };
}

function firstInstantOfLocalDate(
  targetDate: string,
  formatter: Intl.DateTimeFormat,
): Date {
  const [year, month, day] =
    dateComponents(targetDate);

  const approximateUtc =
    Date.UTC(
      year,
      month - 1,
      day,
    );

  let lower =
    approximateUtc -
    36 * 60 * 60 * 1000;

  let upper =
    approximateUtc +
    36 * 60 * 60 * 1000;

  while (upper - lower > 1) {
    const midpoint =
      Math.floor(
        (lower + upper) / 2,
      );

    if (
      dateKey(
        formatter,
        new Date(midpoint),
      ) >= targetDate
    ) {
      upper = midpoint;
    } else {
      lower = midpoint;
    }
  }

  return new Date(upper);
}

function dateKey(
  formatter: Intl.DateTimeFormat,
  date: Date,
): string {
  const parts =
    formatter.formatToParts(
      date,
    );

  const values = new Map(
    parts.map(
      (part) => [
        part.type,
        part.value,
      ],
    ),
  );

  const year = values.get("year");
  const month = values.get("month");
  const day = values.get("day");

  if (!year || !month || !day) {
    throw new Error(
      "Could not determine the property-local date.",
    );
  }

  return `${year.padStart(4, "0")}-${month.padStart(2, "0")}-${day.padStart(2, "0")}`;
}

function dateComponents(
  value: string,
): [number, number, number] {
  const year = Number(value.slice(0, 4));
  const month = Number(value.slice(5, 7));
  const day = Number(value.slice(8, 10));

  if (
    !Number.isInteger(year) ||
    !Number.isInteger(month) ||
    !Number.isInteger(day) ||
    month < 1 ||
    month > 12 ||
    day < 1 ||
    day > 31
  ) {
    throw new Error(
      "Could not parse the property-local date.",
    );
  }

  return [year, month, day];
}
