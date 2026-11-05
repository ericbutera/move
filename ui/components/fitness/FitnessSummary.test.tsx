import { expectMarkup } from "@/tests/markup";
import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import FitnessSummary from "./FitnessSummary";
import FitnessStatus from "./FitnessStatus";
import { fitnessHistory } from "@/tests/fixtures/fitness";

test("fitness cards read saved values and sum only the trailing week", () => {
  const html = renderToStaticMarkup(
    <FitnessSummary history={fitnessHistory()} />,
  );
  for (const text of ["Current fitness", "12.0", "15.0", "-3.0", "70.0"])
    expect(html).toContain(text);
  expectMarkup(html, [
    "Period min/max 12.0 / 12.0",
    "42 day load average",
    "7 day load average",
    "badge-ghost",
    "Neutral",
  ]);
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

test("history errors keep the API explanation visible", () => {
  const message =
    "Fitness history is too large to display at once; choose a date range";
  const html = renderToStaticMarkup(
    <FitnessStatus loading={false} failed error={new Error(message)} />,
  );
  expect(html).toContain(message);
});
