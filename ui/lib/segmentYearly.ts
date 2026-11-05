import type { components } from "./openapi";
export type YearlyBest = components["schemas"]["YearlyBest"];
export function improvementLabel(seconds: number | null) {
  if (seconds == null) return "--";
  if (seconds === 0) return "No change";
  return (
    Math.abs(seconds).toFixed(1) + "s " + (seconds > 0 ? "faster" : "slower")
  );
}
