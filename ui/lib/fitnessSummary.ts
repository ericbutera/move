import type { components } from "./openapi";
import { fitnessNumber, type FitnessDay } from "./fitness";
import {
  FITNESS_COLORS,
  currentFormZone,
  fitnessMetricRange,
} from "./fitnessPresentation";
export type FitnessHistoryData = components["schemas"]["FitnessHistory"];
export type FitnessMetric = {
  label: string;
  value?: number;
  accent?: string;
  description: string;
  detail?: string;
  badge?: { label: string; className: string };
};
function periodRange(
  points: FitnessDay[],
  key: "fitness" | "fatigue" | "training_load",
) {
  const range = fitnessMetricRange(points, key);
  return (
    "Period min/max " +
    fitnessNumber(range.min) +
    " / " +
    fitnessNumber(range.max)
  );
}
function averageSummary(
  history: FitnessHistoryData,
  metric: "fitness" | "fatigue",
): FitnessMetric {
  const window =
    metric === "fitness"
      ? history.fitness_window_days
      : history.fatigue_window_days;
  return {
    label: "Current " + metric,
    value: history.points.at(-1)?.[metric],
    accent: FITNESS_COLORS[metric],
    description: window + " day load average",
    detail: periodRange(history.points, metric),
  };
}
function formSummary(points: FitnessDay[]): FitnessMetric {
  const value = points.at(-1)?.form,
    zone = currentFormZone(value);
  return {
    label: "Current form",
    value,
    accent: FITNESS_COLORS.form,
    description: zone.description,
    badge: { label: zone.label, className: zone.badge },
  };
}
function weeklySummary(points: FitnessDay[]): FitnessMetric {
  const DAYS_PER_WEEK = 7;
  return {
    label: "Last 7 day load",
    value: points
      .slice(-DAYS_PER_WEEK)
      .reduce((sum, day) => sum + day.training_load, 0),
    description: "Sum of estimated daily load across the trailing week",
    detail: periodRange(points, "training_load"),
  };
}
export function fitnessSummary(history: FitnessHistoryData) {
  return [
    averageSummary(history, "fitness"),
    averageSummary(history, "fatigue"),
    formSummary(history.points),
    weeklySummary(history.points),
  ];
}
