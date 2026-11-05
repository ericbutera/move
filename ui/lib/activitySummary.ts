import type { components } from "./openapi";

export type ActivitySummary = components["schemas"]["Saved"];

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
