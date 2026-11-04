import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import FitnessSummary from "./FitnessSummary";
import FitnessStatus from "./FitnessStatus";
import type { FitnessDay } from "@/lib/fitness";

function points(): FitnessDay[] {
  return Array.from({ length: 10 }, (_, index) => ({
    date: `2026-11-${String(index + 1).padStart(2, "0")}`,
    training_load: 10,
    activity_count: 1,
    estimated_count: 0,
    fitness: 12,
    fatigue: 15,
    form: -3,
  }));
}

test("fitness cards read saved values and sum only the trailing week", () => {
  const html = renderToStaticMarkup(<FitnessSummary points={points()} />);
  for (const text of ["Current fitness", "12.0", "15.0", "-3.0", "70.0"])
    expect(html).toContain(text);
  expect(html).not.toContain("100.0");
});

test("a failed rebuild is visible instead of an empty or completed history", () => {
  const html = renderToStaticMarkup(
    <FitnessStatus
      loading={false}
      failed={false}
      history={{
        points: [],
        pending: true,
        last_error: "Rebuild failed",
        through_day: null,
        fitness_window_days: 42,
        fatigue_window_days: 7,
      }}
    />,
  );
  expect(html).toContain('role="alert"');
  expect(html).toContain("Rebuild failed");
  expect(html).not.toContain("Saved through");
});
