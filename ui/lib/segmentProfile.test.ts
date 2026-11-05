import { expect, test } from "vitest";
import { effortAttempt, effortPoints } from "@/tests/fixtures/effort";
import { profileChartRows, profilePointAt } from "./segmentProfile";
import { effortRouteParts } from "./effortRoute";
const profile = effortPoints().map((point) => ({
  latitude: point.latitude,
  longitude: point.longitude,
  elevation_m: point.elevation_m,
  distance_meters: point.progress * 100,
}));
test("uses saved distance for the elevation and elapsed-time axes", () => {
  expect(profileChartRows(profile, [effortAttempt("rider")])).toEqual([
    { distance: 0, elevation: 100, rider: 0 },
    { distance: 50, elevation: 120, rider: 5 },
    { distance: 100, elevation: 140, rider: 20 },
  ]);
  expect(profilePointAt(profile, 25)).toMatchObject({
    distance_meters: 25,
    elevation_m: 110,
    longitude: -82.75,
  });
});
test("never bridges a recorded gap in the chart or map overlay", () => {
  const effort = effortAttempt("rider");
  effort.points[1].break_before = true;
  expect(profileChartRows(profile, [effort])).toContainEqual({
    distance: 25,
    elevation: 110,
    rider: null,
  });
  expect(effortRouteParts(effort.points)).toEqual([
    { points: effort.points.slice(1) },
  ]);
});
