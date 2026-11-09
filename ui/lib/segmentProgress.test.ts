import { expect, test } from "vitest";
import {
  progressPageFixture,
  progressPointFixture,
} from "@/tests/fixtures/progress";
import {
  PROGRESS_RANGES,
  progressPeriod,
  progressRange,
  progressSummary,
  progressTick,
} from "./segmentProgress";
test("all six ranges retain their requested detail and display UTC period labels", () => {
  expect(PROGRESS_RANGES.map((range) => range.value)).toEqual([
    "all",
    "year",
    "six_months",
    "month",
    "week",
    "day",
  ]);
  expect(progressRange("day")).toBe("day");
  expect(progressRange("invalid")).toBe("all");
  expect(progressPeriod("2026-01-01", "year")).toBe("2026");
  expect(progressPeriod("2026-01-01", "month")).toBe("Jan 2026");
  expect(progressTick(Date.parse("2026-01-05T19:05:00Z"), "day")).toBe(
    "7:05 PM",
  );
  expect(progressTick(Date.parse("2026-01-05T19:05:00Z"), "six_months")).toBe(
    "Jan",
  );
});
test("all-time text renders saved changes without claiming a partial history is complete", () => {
  const earlier = {
    ...progressPointFixture,
    period: "2020-01-01",
    duration_seconds: 40,
  };
  const points = [progressPointFixture, earlier];
  expect(
    progressSummary({ ...progressPageFixture, total: 2 }, points),
  ).toContain("10.0s faster from 2020 to 2026");
  expect(progressSummary({ ...progressPageFixture, total: 3 }, points)).toBe(
    "",
  );
  expect(
    progressSummary(
      { ...progressPageFixture, grain: "effort", total: 30 },
      points,
    ),
  ).toBe("");
  expect(progressSummary(undefined, [])).toBe("");
});
test("chart positioning keeps every effort and uses calendar bucket dates for summary points", async () => {
  const { progressPlotPoints, progressToday } =
    await import("./segmentProgress");
  const repeated = [
    progressPointFixture,
    { ...progressPointFixture, effort_id: "another" },
  ];
  expect(progressPlotPoints(repeated, "day")).toHaveLength(2);
  expect(progressPlotPoints(repeated, "year")[0].position).toBe(
    Date.parse("2026-01-01"),
  );
  expect(progressPlotPoints(repeated, "day")[0].position).toBe(
    Date.parse(progressPointFixture.started_at),
  );
  expect(progressToday(new Date(2026, 10, 8))).toBe("2026-11-08");
});
