import { expect, test } from "vitest";
import { localRidingCenter, overviewPoints } from "./heatmapOverviewData";
const locations = [
  { longitude: -85.1, latitude: 45.1 },
  { longitude: -85.2, latitude: 45.2 },
  { longitude: -120, latitude: 30 },
];
test("each saved ride contributes one overview point", () => {
  expect(
    overviewPoints(locations).features.map(
      (point) => point.geometry.coordinates,
    ),
  ).toEqual([
    [-85.1, 45.1],
    [-85.2, 45.2],
    [-120, 30],
  ]);
});
test("the initial camera uses the busiest riding area", () => {
  const center = localRidingCenter(locations);
  expect(center?.[0]).toBeCloseTo(-85.15);
  expect(center?.[1]).toBeCloseTo(45.15);
  expect(localRidingCenter([])).toBeUndefined();
});
