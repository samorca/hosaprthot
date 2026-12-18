export interface HubClockValue {
  time: string;
  date: string;
  greeting: string;
}

export function formatHubClock(now: Date, timeZone: string): HubClockValue | null {
  try {
    const timeFormatter = new Intl.DateTimeFormat("en-GB", {
      timeZone,
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hourCycle: "h23",
    });
    const hour = Number(timeFormatter.formatToParts(now).find((part) => part.type === "hour")?.value);
    if (!Number.isInteger(hour) || hour < 0 || hour > 23) {
      throw new Error("Could not determine the property-local hour.");
    }

    return {
      time: timeFormatter.format(now),
      date: new Intl.DateTimeFormat("en-GB", {
        timeZone,
        weekday: "long",
        day: "numeric",
        month: "long",
        year: "numeric",
      }).format(now),
      greeting: hour < 12 ? "Good morning" : hour < 18 ? "Good afternoon" : "Good evening",
    };
  } catch (error) {
    if (error instanceof RangeError) return null;
    throw error;
  }
}
