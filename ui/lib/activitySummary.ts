import type { components } from "./openapi";

export type ActivitySummary = components["schemas"]["Saved"];

export function recordedTime(instant: string | null, offset: number | null) {
  if (!instant) return "Recorded time unavailable";
  const local = new Date(Date.parse(instant) + (offset ?? 0) * 1000);
  let zone = "UTC";
  if (offset !== null) {
    const minutes = Math.abs(offset) / 60;
    const hours = Math.floor(minutes / 60)
      .toString()
      .padStart(2, "0");
    const remainder = (minutes % 60).toString().padStart(2, "0");
    zone += `${offset < 0 ? "−" : "+"}${hours}:${remainder}`;
  }
  return local.toLocaleString(undefined, { timeZone: "UTC" }) + ` ${zone}`;
}

export function metric(value: number | null | undefined, unit: string) {
  if (value === null || value === undefined) return "Unavailable";
  return `${new Intl.NumberFormat(undefined, { maximumFractionDigits: 1 }).format(value)} ${unit}`;
}

export function sportLabel(sport: string) {
  if (!sport) return "Unknown";
  return sport
    .replaceAll("_", " ")
    .replace(/^./, (letter) => letter.toUpperCase());
}
