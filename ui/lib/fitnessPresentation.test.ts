import { expect, test } from "vitest";
import { fitnessPoints } from "@/tests/fixtures/fitness";
import {
  currentFormZone,
  fitnessMetricRange,
  fitnessFormDomain,
  fitnessFormBands,
} from "./fitnessPresentation";
test.each([
  [-25, "High risk"],
  [-24.9, "Build"],
  [-10, "Build"],
  [-9.9, "Neutral"],
  [5, "Fresh"],
  [19.9, "Fresh"],
  [20, "Race ready"],
  [NaN, "No form"],
])("form %s uses the %s band", (value, label) => {
  expect(currentFormZone(value).label).toBe(label);
});
test("period extrema retain finite saved values, including negative form", () => {
  const points = fitnessPoints();
  points[0].form = -45;
  points[1].form = 52;
  points[2].form = NaN;
  expect(fitnessMetricRange(points, "form")).toEqual({ min: -45, max: 52 });
  expect(fitnessFormDomain(points)).toEqual([-50, 60]);
  expect(
    fitnessFormBands(points).map(({ start, end }) => [start, end]),
  ).toEqual([
    [-50, -25],
    [-25, -10],
    [-10, 5],
    [5, 20],
    [20, 60],
  ]);
});
test("empty history has no invented min or max and keeps readable form bands", () => {
  expect(fitnessMetricRange([], "fitness")).toEqual({
    min: undefined,
    max: undefined,
  });
  expect(fitnessFormDomain([])).toEqual([-35, 35]);
  expect(currentFormZone().label).toBe("No form");
});
