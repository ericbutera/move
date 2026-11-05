import { expect, test } from "vitest";
import {
  splitRoute,
  splitFeatures,
  splitLabel,
  splitSeconds,
} from "./segmentSplits";
const points = [0, 10, 20, 30, 40].map((distance_meters) => ({
  distance_meters,
  latitude: 40,
  longitude: distance_meters / 100,
  elevation_m: null,
}));
test("section geometry retains interior vertices and interpolates exact display boundaries", () => {
  expect(
    splitRoute(points, 5, 2).map((point) => point.distance_meters),
  ).toEqual([8, 10, 16]);
  const features = splitFeatures(points, 5, 2).features;
  expect(features).toHaveLength(5);
  expect(features[1].properties.focused).toBe(true);
  expect(features[0].properties.focused).toBe(false);
  expect(splitFeatures([], 5, 1).features).toEqual([]);
});
test("split labels retain fractional seconds and a measured zero gap", () => {
  expect(splitLabel(2, 5)).toBe("20–40%");
  expect(splitSeconds(0)).toBe("0.0s");
  expect(splitSeconds(2.75)).toBe("2.8s");
  expect(splitSeconds(null)).toBe("--");
});
