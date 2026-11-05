const dateTimeFormatter = new Intl.DateTimeFormat("en-US", {
  month: "long",
  day: "numeric",
  year: "numeric",
  hour: "numeric",
  minute: "2-digit",
  hour12: true,
  timeZone: "UTC",
});

// Preserve the recorded local offset when supplied; otherwise render the UTC instant.
export function formatDateTime(
  instant: string | null | undefined,
  offsetSeconds: number | null = null,
) {
  if (!instant) return "Recorded time unavailable";
  const milliseconds = Date.parse(instant) + (offsetSeconds ?? 0) * 1000;
  if (!Number.isFinite(milliseconds)) return "Recorded time unavailable";
  const parts = new Map(
    dateTimeFormatter
      .formatToParts(new Date(milliseconds))
      .map(({ type, value }) => [type, value]),
  );
  const date = `${parts.get("month")} ${parts.get("day")}, ${parts.get("year")}`;
  // Calendar dates have no recorded time; do not invent midnight.
  if (/^\d{4}-\d{2}-\d{2}$/.test(instant)) return date;
  return `${date} ${parts.get("hour")}:${parts.get("minute")}${parts.get("dayPeriod")?.toLowerCase()}`;
}
