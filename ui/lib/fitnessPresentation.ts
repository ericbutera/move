import type { FitnessDay } from "./fitness";
export const FITNESS_COLORS = {
  training_load: "#94a3b8",
  fitness: "#2563eb",
  fatigue: "#7c3aed",
  form: "#059669",
};
export const FITNESS_FORM_ZONES = [
  {
    label: "High risk",
    ceiling: -25,
    inclusive: true,
    badge: "badge-error",
    color: "#dc2626",
    description:
      "You are carrying deep fatigue. A recovery block is likely due.",
  },
  {
    label: "Build",
    ceiling: -10,
    inclusive: true,
    badge: "badge-warning",
    color: "#f59e0b",
    description:
      "Fatigue is above fitness, which is where most fitness gains happen.",
  },
  {
    label: "Neutral",
    ceiling: 5,
    inclusive: false,
    badge: "badge-ghost",
    color: "#94a3b8",
    description: "A balanced zone between loading and recovering.",
  },
  {
    label: "Fresh",
    ceiling: 20,
    inclusive: false,
    badge: "badge-success",
    color: "#22c55e",
    description: "Fatigue is down while fitness is still elevated.",
  },
  {
    label: "Race ready",
    ceiling: Infinity,
    inclusive: false,
    badge: "badge-info",
    color: "#0ea5e9",
    description: "You are fresh and carrying good fitness for a goal effort.",
  },
] as const;
const EMPTY_FORM_ZONE = {
  label: "No form",
  badge: "badge-ghost",
  description: "Import more activities to establish a training history.",
};
const FORM_DEFAULT_EXTENT = 30;
const FORM_AXIS_STEP = 5;
export function currentFormZone(value?: number) {
  if (value == null || !Number.isFinite(value)) return EMPTY_FORM_ZONE;
  return (
    FITNESS_FORM_ZONES.find((zone) =>
      zone.inclusive ? value <= zone.ceiling : value < zone.ceiling,
    ) ?? EMPTY_FORM_ZONE
  );
}
export function fitnessMetricRange(
  points: FitnessDay[],
  key: "fitness" | "fatigue" | "training_load" | "form",
) {
  let min: number | undefined, max: number | undefined;
  for (const point of points) {
    const value = point[key];
    if (!Number.isFinite(value)) continue;
    min = Math.min(min ?? value, value);
    max = Math.max(max ?? value, value);
  }
  return { min, max };
}
export function fitnessFormDomain(points: FitnessDay[]): [number, number] {
  const { min, max } = fitnessMetricRange(points, "form");
  return [
    Math.floor(
      (Math.min(min ?? 0, -FORM_DEFAULT_EXTENT) - FORM_AXIS_STEP) /
        FORM_AXIS_STEP,
    ) * FORM_AXIS_STEP,
    Math.ceil(
      (Math.max(max ?? 0, FORM_DEFAULT_EXTENT) + FORM_AXIS_STEP) /
        FORM_AXIS_STEP,
    ) * FORM_AXIS_STEP,
  ];
}
export function fitnessFormBands(points: FitnessDay[]) {
  const domain = fitnessFormDomain(points);
  return FITNESS_FORM_ZONES.map((zone, index) => ({
    ...zone,
    start: FITNESS_FORM_ZONES[index - 1]?.ceiling ?? domain[0],
    end: Number.isFinite(zone.ceiling) ? zone.ceiling : domain[1],
  }));
}
export function formZoneRange(index: number) {
  const zone = FITNESS_FORM_ZONES[index];
  const previous = FITNESS_FORM_ZONES[index - 1];
  const parts = [];
  if (previous)
    parts.push((previous.inclusive ? "> " : "≥ ") + previous.ceiling);
  if (Number.isFinite(zone.ceiling))
    parts.push((zone.inclusive ? "≤ " : "< ") + zone.ceiling);
  return parts.join(" to ");
}
