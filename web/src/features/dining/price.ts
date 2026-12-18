function fractionDigits(currency: string): number {
  const digits = new Intl.NumberFormat("en", { style: "currency", currency }).resolvedOptions().maximumFractionDigits;
  if (digits === undefined) throw new Error("Cannot determine the currency precision.");
  return digits;
}

export function parseMenuPrice(value: string, currency: string): number {
  const digits = fractionDigits(currency);
  if (value.length > 32) throw new Error("The price is too large.");
  const match = /^(\d+)(?:\.(\d+))?$/.exec(value.trim());
  if (!match || match[1] === undefined || (match[2]?.length ?? 0) > digits) {
    throw new Error(`Enter a non-negative price with at most ${digits} decimal places.`);
  }
  const minor = BigInt(match[1]) * 10n ** BigInt(digits) + BigInt((match[2] ?? "").padEnd(digits, "0") || "0");
  if (minor > BigInt(Number.MAX_SAFE_INTEGER)) {
    throw new Error("The price is too large.");
  }
  return Number(minor);
}

export function menuPriceInput(minor: number, currency: string): string {
  if (!Number.isSafeInteger(minor) || minor < 0) throw new Error("Invalid menu price.");
  const digits = fractionDigits(currency);
  if (digits === 0) return String(minor);
  const value = String(minor).padStart(digits + 1, "0");
  return `${value.slice(0, -digits)}.${value.slice(-digits)}`;
}
