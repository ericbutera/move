// Bike's display conventions; all persisted values remain in SI units.
import type { components } from "./openapi";

export type UnitSystem = components["schemas"]["Profile"]["unit_system"];
export const DEFAULT_UNIT_SYSTEM: UnitSystem = "imperial";

export function formatDistance(
  value?: number | null,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  if (value == null) return "--";
  const distance = value / (units === "imperial" ? 1609.344 : 1000);
  return `${distance.toFixed(distance >= 100 ? 0 : 1)} ${units === "imperial" ? "mi" : "km"}`;
}

export function formatDuration(value?: number | null) {
  if (value == null) return "--";
  const total = Math.max(0, Math.round(value));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = total % 60;
  if (hours > 0) return `${hours}h ${String(minutes).padStart(2, "0")}m`;
  if (minutes > 0) return `${minutes}m ${String(seconds).padStart(2, "0")}s`;
  return `${seconds}s`;
}

export function formatElevation(
  value?: number | null,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  if (value == null) return "--";
  const amount = units === "imperial" ? value * 3.28084 : value;
  return `${Math.round(amount).toLocaleString()} ${units === "imperial" ? "ft" : "m"}`;
}

export function formatSpeed(
  value?: number | null,
  units: UnitSystem = DEFAULT_UNIT_SYSTEM,
) {
  if (value == null) return "--";
  const amount = value * (units === "metric" ? 3.6 : 2.236936);
  return `${amount.toFixed(1)} ${units === "metric" ? "km/h" : "mph"}`;
}

export function formatHeartRate(value?: number | null) {
  return value == null ? "--" : `${Math.round(value)} bpm`;
}

export function formatCadence(value?: number | null) {
  return value == null ? "--" : `${Math.round(value)} rpm`;
}

export function formatPower(value?: number | null) {
  return value == null ? "--" : `${Math.round(value)} W`;
}

export function formatCalories(energyJ?: number | null) {
  return energyJ == null ? "--" : `${Math.round(energyJ / 4184)} kcal`;
}

export function formatGrade(value?: number | null) {
  return value == null ? "--" : `${value.toFixed(1)}%`;
}

export function formatRelativeEffort(value?: number | null) {
  return value == null ? "--" : String(Math.round(value));
}
