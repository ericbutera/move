import { expect, test } from "vitest";
import { islandRegions, datelineRegion } from "@/tests/fixtures/mapRegions";
import { findMapRegion } from "./mapRegionGeometry";
test("region selection respects holes and fits all islands", () => {
  expect(findMapRegion(islandRegions, [1.5, 1.5])).toBeUndefined();
  expect(findMapRegion(islandRegions, [20, 20])).toBeUndefined();
  expect(findMapRegion(islandRegions, [11, 11])).toEqual({
    name: "Islands",
    bounds: [0, 0, 12, 12],
  });
});
test("dateline regions fit their short longitude span", () => {
  expect(findMapRegion(datelineRegion, [-173, 2])?.bounds).toEqual([
    170, 0, 190, 5,
  ]);
});
