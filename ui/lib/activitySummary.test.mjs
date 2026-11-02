import assert from "node:assert/strict";
import test from "node:test";
import { recordedTime, metric, sportLabel } from "./activitySummary.ts";

test("missing recording times remain unavailable", () => {
  assert.equal(recordedTime(null, null), "Recorded time unavailable");
});

test("recorded offsets are retained independently of the viewer timezone", () => {
  const label = recordedTime("2026-11-01T13:00:00Z", -18000);
  assert.match(label, /8:00:00/);
  assert.match(label, /UTC−05:00$/);
  assert.match(recordedTime("2026-11-01T13:00:00Z", 19800), /UTC\+05:30$/);
  assert.match(recordedTime("2026-11-01T13:00:00Z", null), / UTC$/);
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
