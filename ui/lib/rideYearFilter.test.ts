import { expect, test } from "vitest";
import {
  recentRideYears,
  rideYearBounds,
  rideYearSearch,
} from "./rideYearFilter";
test("ride years include this year and the preceding four", () => {
  expect(recentRideYears(new Date(2026, 10, 8))).toEqual([
    "2026",
    "2025",
    "2024",
    "2023",
    "2022",
  ]);
});
test("year bounds use the rider's calendar year and an exclusive end", () => {
  expect(rideYearBounds("2024")).toEqual({
    from: new Date(2024, 0, 1).toISOString(),
    to: new Date(2025, 0, 1).toISOString(),
  });
  expect(rideYearBounds("")).toEqual({});
});
test("applying and clearing years preserve the segment and selected ride", () => {
  const params = new URLSearchParams(
    "segment_id=segment&efforts=ride&page=3&from=old&to=old&sort=overall",
  );
  const filtered = rideYearSearch(params, "2024");
  expect(Object.fromEntries(filtered)).toEqual({
    segment_id: "segment",
    efforts: "ride",
    year: "2024",
  });
  expect(Object.fromEntries(rideYearSearch(filtered, ""))).toEqual({
    segment_id: "segment",
    efforts: "ride",
  });
  expect(params.get("page")).toBe("3");
});
