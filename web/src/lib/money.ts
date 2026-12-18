import type {
  Money,
} from "@/types/api";

const DEFAULT_LOCALE = "en-ZA";
const DEFAULT_CURRENCY = "ZAR";

const CURRENCY_PATTERN =
  /^[A-Z]{3}$/;

/**
 * Normalizes an ISO-style three-letter currency code.
 */
export function normalizeCurrency(
  currency: string,
): string {
  return currency
    .trim()
    .toUpperCase();
}

/**
 * Validates the transport-level currency format.
 *
 * This verifies the expected three-letter representation. The backend remains
 * authoritative for currencies accepted by the business domain.
 */
export function isValidCurrency(
  currency: string,
): boolean {
  return CURRENCY_PATTERN.test(
    normalizeCurrency(currency),
  );
}

/**
 * Creates a normalized Money value.
 */
export function money(
  minor: number,
  currency = DEFAULT_CURRENCY,
): Money {
  assertMinorUnits(minor);

  const normalizedCurrency =
    normalizeCurrency(currency);

  if (
    !isValidCurrency(
      normalizedCurrency,
    )
  ) {
    throw new Error(
      `Invalid currency: ${currency}`,
    );
  }

  return {
    currency:
      normalizedCurrency,

    minor,
  };
}

export function zeroMoney(
  currency = DEFAULT_CURRENCY,
): Money {
  return money(
    0,
    currency,
  );
}

/**
 * Returns true when both amounts use the same normalized currency.
 */
export function sameCurrency(
  left: Money,
  right: Money,
): boolean {
  return (
    normalizeCurrency(
      left.currency,
    ) ===
    normalizeCurrency(
      right.currency,
    )
  );
}

/**
 * Adds two monetary values.
 *
 * Cross-currency arithmetic is intentionally rejected.
 */
export function addMoney(
  left: Money,
  right: Money,
): Money {
  assertSameCurrency(
    left,
    right,
  );

  return money(
    left.minor +
      right.minor,

    left.currency,
  );
}

/**
 * Subtracts right from left.
 */
export function subtractMoney(
  left: Money,
  right: Money,
): Money {
  assertSameCurrency(
    left,
    right,
  );

  return money(
    left.minor -
      right.minor,

    left.currency,
  );
}

/**
 * Returns a monetary value with the sign inverted.
 */
export function negateMoney(
  value: Money,
): Money {
  return money(
    -value.minor,
    value.currency,
  );
}

/**
 * Compares two values with the same currency.
 *
 * Returns:
 *
 *   -1 when left < right
 *    0 when equal
 *    1 when left > right
 */
export function compareMoney(
  left: Money,
  right: Money,
): -1 | 0 | 1 {
  assertSameCurrency(
    left,
    right,
  );

  if (
    left.minor <
    right.minor
  ) {
    return -1;
  }

  if (
    left.minor >
    right.minor
  ) {
    return 1;
  }

  return 0;
}

/**
 * Formats exact minor units for display using Intl.NumberFormat.
 *
 * The authoritative value remains the integer `minor` amount. Conversion to
 * a decimal number is performed only for UI formatting.
 */
export function formatMoney(
  value:
    | Money
    | null
    | undefined,
  locale = DEFAULT_LOCALE,
): string {
  if (!value) {
    return "—";
  }

  assertMinorUnits(
    value.minor,
  );

  const currency =
    normalizeCurrency(
      value.currency,
    );

  if (!isValidCurrency(currency)) {
    return `${value.minor} ${currency || "?"}`;
  }

  const fractionDigits =
    currencyFractionDigits(
      currency,
      locale,
    );

  const divisor =
    10 ** fractionDigits;

  const major =
    value.minor / divisor;

  try {
    return new Intl.NumberFormat(
      locale,
      {
        style: "currency",
        currency,
      },
    ).format(major);
  } catch {
    // Preserve the exact underlying amount if the runtime cannot format the
    // supplied currency.
    return `${major.toFixed(
      fractionDigits,
    )} ${currency}`;
  }
}

/**
 * Formats raw minor units without first constructing a Money object.
 */
export function formatMinorUnits(
  minor: number,
  currency = DEFAULT_CURRENCY,
  locale = DEFAULT_LOCALE,
): string {
  return formatMoney(
    money(
      minor,
      currency,
    ),
    locale,
  );
}

/**
 * Converts a decimal user-entered amount into integer minor units.
 *
 * This helper is intended for form input. Authoritative arithmetic should
 * continue using minor units.
 *
 * Example:
 *
 *   majorToMinor("1250.50", "ZAR") -> 125050
 */
export function majorToMinor(
  value: string,
  currency = DEFAULT_CURRENCY,
  locale = DEFAULT_LOCALE,
): number {
  const normalized =
    value.trim();

  if (!normalized) {
    throw new Error(
      "Amount is required.",
    );
  }

  // Form input sent to this helper must use a decimal point. Locale display
  // formatting is intentionally kept separate from transport/form parsing.
  if (
    !/^-?\d+(?:\.\d+)?$/.test(
      normalized,
    )
  ) {
    throw new Error(
      "Amount must be a valid decimal number.",
    );
  }

  const fractionDigits =
    currencyFractionDigits(
      normalizeCurrency(
        currency,
      ),
      locale,
    );

  const [
    integerPart = "",
    fractionPart = "",
  ] = normalized.split(".");

  if (
    fractionPart.length >
    fractionDigits
  ) {
    throw new Error(
      `Amount has more than ${fractionDigits} decimal places.`,
    );
  }

  const negative =
    integerPart.startsWith("-");

  const unsignedInteger =
    negative
      ? integerPart.slice(1)
      : integerPart;

  const paddedFraction =
    fractionPart.padEnd(
      fractionDigits,
      "0",
    );

  const multiplier =
    10 ** fractionDigits;

  const integerMinor =
    Number(unsignedInteger) *
    multiplier;

  const fractionMinor =
    paddedFraction
      ? Number(paddedFraction)
      : 0;

  const result =
    integerMinor +
    fractionMinor;

  if (!Number.isSafeInteger(result)) {
    throw new Error(
      "Amount is too large.",
    );
  }

  return negative
    ? -result
    : result;
}

/**
 * Converts exact minor units into a decimal string suitable for a form input.
 *
 * It deliberately returns a string rather than floating-point business state.
 */
export function minorToMajorString(
  minor: number,
  currency = DEFAULT_CURRENCY,
  locale = DEFAULT_LOCALE,
): string {
  assertMinorUnits(minor);

  const fractionDigits =
    currencyFractionDigits(
      normalizeCurrency(
        currency,
      ),
      locale,
    );

  const multiplier =
    10 ** fractionDigits;

  const negative =
    minor < 0;

  const absolute =
    Math.abs(minor);

  const integerPart =
    Math.floor(
      absolute / multiplier,
    );

  if (fractionDigits === 0) {
    return `${negative ? "-" : ""}${integerPart}`;
  }

  const fraction =
    String(
      absolute % multiplier,
    ).padStart(
      fractionDigits,
      "0",
    );

  return `${negative ? "-" : ""}${integerPart}.${fraction}`;
}

/**
 * Groups monetary values by currency without combining unrelated currencies.
 */
export function sumMoneyByCurrency(
  values: readonly Money[],
): Money[] {
  const totals =
    new Map<string, number>();

  for (const value of values) {
    assertMinorUnits(
      value.minor,
    );

    const currency =
      normalizeCurrency(
        value.currency,
      );

    if (!isValidCurrency(currency)) {
      throw new Error(
        `Invalid currency: ${value.currency}`,
      );
    }

    totals.set(
      currency,
      (
        totals.get(currency) ??
        0
      ) + value.minor,
    );
  }

  return Array.from(
    totals.entries(),
  )
    .sort(
      ([left], [right]) =>
        left.localeCompare(right),
    )
    .map(
      ([currency, minor]) =>
        money(
          minor,
          currency,
        ),
    );
}

export function currencyFractionDigits(
  currency: string,
  locale = DEFAULT_LOCALE,
): number {
  const normalized =
    normalizeCurrency(currency);

  if (!isValidCurrency(normalized)) {
    throw new Error(
      `Invalid currency: ${currency}`,
    );
  }

  try {
    return new Intl.NumberFormat(
      locale,
      {
        style: "currency",
        currency:
          normalized,
      },
    ).resolvedOptions()
      .maximumFractionDigits ?? 2;
  } catch {
    // Most currencies use two minor digits. This fallback is only for
    // environments that cannot resolve the currency through Intl.
    return 2;
  }
}

function assertSameCurrency(
  left: Money,
  right: Money,
): void {
  if (
    !sameCurrency(
      left,
      right,
    )
  ) {
    throw new Error(
      `Cannot combine ${left.currency} and ${right.currency}.`,
    );
  }
}

function assertMinorUnits(
  value: number,
): void {
  if (!Number.isSafeInteger(value)) {
    throw new Error(
      "Money minor units must be a safe integer.",
    );
  }
}
