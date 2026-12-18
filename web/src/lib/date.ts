import type {
  RFC3339Timestamp,
} from "@/types/api";

export interface DateTimeFormatOptions {
  locale?: string;

  timeZone?: string;

  includeSeconds?: boolean;
}

export interface DateRange {
  from: Date;

  to: Date;
}

const DEFAULT_LOCALE = "en-ZA";
const DEFAULT_TIME_ZONE =
  "Africa/Johannesburg";

/**
 * Parses a timestamp returned by the Gold Crown International Hotel API.
 *
 * Returns null instead of producing an Invalid Date object.
 */
export function parseDate(
  value:
    | RFC3339Timestamp
    | string
    | Date
    | null
    | undefined,
): Date | null {
  if (value === null || value === undefined) {
    return null;
  }

  if (value instanceof Date) {
    if (
      Number.isNaN(
        value.getTime(),
      )
    ) {
      return null;
    }

    return new Date(
      value.getTime(),
    );
  }

  const normalized =
    value.trim();

  if (!normalized) {
    return null;
  }

  const date =
    new Date(normalized);

  if (
    Number.isNaN(
      date.getTime(),
    )
  ) {
    return null;
  }

  return date;
}

/**
 * Converts a Date into the RFC3339/ISO timestamp representation expected by
 * the Go API.
 */
export function toRFC3339(
  value: Date,
): RFC3339Timestamp {
  assertValidDate(value);

  return value.toISOString();
}

/**
 * Formats a full date and time for normal Gold Crown International Hotel UI display.
 */
export function formatDateTime(
  value:
    | string
    | Date
    | null
    | undefined,
  options: DateTimeFormatOptions = {},
): string {
  const date =
    parseDate(value);

  if (!date) {
    return "—";
  }

  const locale =
    options.locale ??
    DEFAULT_LOCALE;

  const timeZone =
    options.timeZone ??
    DEFAULT_TIME_ZONE;

  const formatOptions:
    Intl.DateTimeFormatOptions = {
      dateStyle: "medium",
      timeStyle:
        options.includeSeconds
          ? "medium"
          : "short",
      timeZone,
    };

  return new Intl.DateTimeFormat(
    locale,
    formatOptions,
  ).format(date);
}

/**
 * Formats only the calendar date.
 */
export function formatDate(
  value:
    | string
    | Date
    | null
    | undefined,
  options: Omit<
    DateTimeFormatOptions,
    "includeSeconds"
  > = {},
): string {
  const date =
    parseDate(value);

  if (!date) {
    return "—";
  }

  return new Intl.DateTimeFormat(
    options.locale ??
      DEFAULT_LOCALE,
    {
      dateStyle: "medium",

      timeZone:
        options.timeZone ??
        DEFAULT_TIME_ZONE,
    },
  ).format(date);
}

/**
 * Formats only the time portion.
 */
export function formatTime(
  value:
    | string
    | Date
    | null
    | undefined,
  options: DateTimeFormatOptions = {},
): string {
  const date =
    parseDate(value);

  if (!date) {
    return "—";
  }

  return new Intl.DateTimeFormat(
    options.locale ??
      DEFAULT_LOCALE,
    {
      timeStyle:
        options.includeSeconds
          ? "medium"
          : "short",

      timeZone:
        options.timeZone ??
        DEFAULT_TIME_ZONE,
    },
  ).format(date);
}

/**
 * Formats a timestamp for a native datetime-local input.
 *
 * datetime-local intentionally contains no timezone designator.
 */
export function toDateTimeLocalValue(
  value:
    | string
    | Date
    | null
    | undefined,
): string {
  const date =
    parseDate(value);

  if (!date) {
    return "";
  }

  const year =
    date.getFullYear();

  const month =
    pad2(
      date.getMonth() + 1,
    );

  const day =
    pad2(
      date.getDate(),
    );

  const hours =
    pad2(
      date.getHours(),
    );

  const minutes =
    pad2(
      date.getMinutes(),
    );

  return `${year}-${month}-${day}T${hours}:${minutes}`;
}

/**
 * Parses a datetime-local input using the browser's local timezone and
 * converts it to a Date.
 */
export function fromDateTimeLocalValue(
  value: string,
): Date | null {
  const normalized =
    value.trim();

  if (!normalized) {
    return null;
  }

  const date =
    new Date(normalized);

  if (
    Number.isNaN(
      date.getTime(),
    )
  ) {
    return null;
  }

  return date;
}

export function isValidDate(
  value: unknown,
): value is Date {
  return (
    value instanceof Date &&
    !Number.isNaN(
      value.getTime(),
    )
  );
}

/**
 * Returns true when from <= to.
 */
export function isValidDateRange(
  range: DateRange,
): boolean {
  if (
    !isValidDate(range.from) ||
    !isValidDate(range.to)
  ) {
    return false;
  }

  return (
    range.from.getTime() <=
    range.to.getTime()
  );
}

/**
 * Converts a date range into the query values expected by reporting routes:
 *
 *   ?from=<RFC3339>&to=<RFC3339>
 */
export function reportingPeriodQuery(
  range: DateRange,
): {
  from: RFC3339Timestamp;
  to: RFC3339Timestamp;
} {
  if (!isValidDateRange(range)) {
    throw new Error(
      "Reporting period is invalid.",
    );
  }

  return {
    from:
      toRFC3339(range.from),

    to:
      toRFC3339(range.to),
  };
}

/**
 * Returns the start of the browser-local calendar day.
 */
export function startOfDay(
  value: Date,
): Date {
  assertValidDate(value);

  const result =
    new Date(value);

  result.setHours(
    0,
    0,
    0,
    0,
  );

  return result;
}

/**
 * Returns the final millisecond of the browser-local calendar day.
 */
export function endOfDay(
  value: Date,
): Date {
  assertValidDate(value);

  const result =
    new Date(value);

  result.setHours(
    23,
    59,
    59,
    999,
  );

  return result;
}

/**
 * Adds calendar days without mutating the original Date.
 */
export function addDays(
  value: Date,
  days: number,
): Date {
  assertValidDate(value);

  if (!Number.isInteger(days)) {
    throw new Error(
      "days must be an integer",
    );
  }

  const result =
    new Date(value);

  result.setDate(
    result.getDate() + days,
  );

  return result;
}

/**
 * Returns a human-readable relative label for recent operational events.
 */
export function formatRelativeTime(
  value:
    | string
    | Date
    | null
    | undefined,
  now = new Date(),
): string {
  const date =
    parseDate(value);

  if (!date) {
    return "—";
  }

  assertValidDate(now);

  const differenceSeconds =
    Math.round(
      (
        date.getTime() -
        now.getTime()
      ) / 1000,
    );

  const absoluteSeconds =
    Math.abs(
      differenceSeconds,
    );

  const formatter =
    new Intl.RelativeTimeFormat(
      DEFAULT_LOCALE,
      {
        numeric: "auto",
      },
    );

  if (absoluteSeconds < 60) {
    return formatter.format(
      differenceSeconds,
      "second",
    );
  }

  const minutes =
    Math.round(
      differenceSeconds / 60,
    );

  if (
    Math.abs(minutes) < 60
  ) {
    return formatter.format(
      minutes,
      "minute",
    );
  }

  const hours =
    Math.round(
      differenceSeconds / 3600,
    );

  if (
    Math.abs(hours) < 24
  ) {
    return formatter.format(
      hours,
      "hour",
    );
  }

  const days =
    Math.round(
      differenceSeconds / 86400,
    );

  if (
    Math.abs(days) < 30
  ) {
    return formatter.format(
      days,
      "day",
    );
  }

  return formatDateTime(date);
}

function assertValidDate(
  value: Date,
): void {
  if (!isValidDate(value)) {
    throw new Error(
      "Invalid Date value.",
    );
  }
}

function pad2(
  value: number,
): string {
  return String(value).padStart(
    2,
    "0",
  );
}
