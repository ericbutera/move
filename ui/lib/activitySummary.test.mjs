import assert from "node:assert/strict";
import test from "node:test";
import { metric, sportLabel } from "./activitySummary.ts";
import { formatDateTime } from "./dateFormatting.ts";

test("missing recording times remain unavailable", () => {
  assert.equal(formatDateTime(null, null), "Recorded time unavailable");
});

test("all display instants share the requested date and clock format", () => {
  const examples = [
    ["2026-01-06T00:05:00Z", -18000, "January 5, 2026 7:05pm"],
    ["2026-10-05T23:00:00Z", -14400, "October 5, 2026 7:00pm"],
    ["2026-11-01T13:00:00Z", 19800, "November 1, 2026 6:30pm"],
    ["2026-01-05T00:00:00Z", null, "January 5, 2026 12:00am"],
    ["2026-01-05T12:00:00Z", 0, "January 5, 2026 12:00pm"],
    ["2026-01-05", null, "January 5, 2026"],
  ];
  for (const [instant, offset, expected] of examples) {
    assert.equal(formatDateTime(instant, offset), expected);
  }
  assert.equal(formatDateTime("invalid"), "Recorded time unavailable");
});

test("zero metrics are distinct from missing metrics", () => {
  assert.equal(metric(0, "m"), "0 m");
  assert.equal(metric(null, "s"), "Unavailable");
  assert.equal(metric(undefined, "s"), "Unavailable");
});

test("normalized sports have readable labels", () => {
  assert.equal(sportLabel("mountain_bike"), "Mountain bike");
  assert.equal(sportLabel("road_ride"), "Road ride");
  assert.equal(sportLabel("indoor_trainer_ride"), "Indoor trainer ride");
  assert.equal(sportLabel("ride"), "Ride");
  assert.equal(sportLabel(""), "Unknown");
});
