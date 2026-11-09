import { expect, test } from "vitest";
import { backgroundPoints, performanceColor } from "./progressPerformance";
import { progressPlotPoints } from "./segmentProgress";
import { progressPointFixture } from "@/tests/fixtures/progress";
test("performance colors run from weaker red to stronger green and preserve unknown values", () => {
  expect(performanceColor(0)).toBe("#dc2626");
  expect(performanceColor(50)).toBe("#d97706");
  expect(performanceColor(100)).toBe("#16a34a");
  expect(performanceColor(null)).toBe("#64748b");
});
test("background coordinates use saved daily values and the chart's public scales", () => {
  const data = progressPlotPoints(
    [progressPointFixture, { ...progressPointFixture, effort_id: "second" }],
    "month",
  );
  const points = backgroundPoints(data, {
    x: () => 40,
    y: (value) => value * 2,
    plot: { x: 10, y: 0, width: 100, height: 100 },
  });
  expect(points).toEqual([
    { x: 40, y: 50, color: "#16a34a" },
    { x: 40, y: 50, color: "#16a34a" },
  ]);
});
test("a single saved result extends its constant background across the plot", () => {
  const data = progressPlotPoints([progressPointFixture], "year");
  const axes = {
    x: () => 40,
    y: (value: number) => value,
    plot: { x: 10, y: 0, width: 100, height: 100 },
  };
  expect(backgroundPoints(data, axes)).toEqual([
    { x: 10, y: 30, color: "#d97706" },
    { x: 110, y: 30, color: "#d97706" },
  ]);
  expect(
    backgroundPoints([{ ...data[0], background_seconds: null }], axes),
  ).toEqual([]);
  expect(
    backgroundPoints(data, { ...axes, plot: { ...axes.plot, width: 0 } }),
  ).toEqual([]);
});
