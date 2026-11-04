import { expect, test } from "vitest";
import { effortAttempt, effortPoints } from "@/tests/fixtures/effort";
import { pointAt, liveRows } from "./segmentDetail";
import { comparisonChartRows } from "./effortChart";

const sensors = [
  "heart_rate_bpm",
  "cadence_rpm",
  "power_w",
  "speed_mps",
  "elevation_m",
] as const;

test.each([
  ["heart_rate_bpm", 120, 150],
  ["cadence_rpm", 40, 90],
  ["power_w", 100, 250],
  ["speed_mps", 6, 10],
  ["elevation_m", 110, 130],
] as const)("interpolates %s on both axes", (field, elapsed, progress) => {
  const points = effortPoints();
  expect(pointAt(points, 2.5, "elapsed_seconds")?.[field]).toBe(elapsed);
  expect(pointAt(points, 0.75, "progress")?.[field]).toBe(progress);
  expect(pointAt(points, 0.75, "progress")?.sample_no).toBeNull();
});

test.each(sensors)("does not fill missing %s from its neighbor", (field) => {
  const points = effortPoints();
  points[1][field] = null;
  expect(pointAt(points, 0.25, "progress")?.[field]).toBeNull();
  expect(pointAt(points, 0.75, "progress")?.[field]).toBeNull();
  expect(pointAt(points, 0.5, "progress")).toBe(points[1]);
});

test("returns exact observations at endpoints and clamps outside the effort", () => {
  const points = effortPoints();
  for (const point of points) {
    expect(pointAt(points, point.progress, "progress")).toBe(point);
    expect(pointAt(points, point.elapsed_seconds, "elapsed_seconds")).toBe(
      point,
    );
  }
  expect(pointAt(points, -1, "progress")).toBe(points[0]);
  expect(pointAt(points, 25, "elapsed_seconds")).toBe(points[2]);
});

test("does not interpolate across a saved break but retains its exact endpoint", () => {
  const points = effortPoints();
  points[1].break_before = true;
  expect(pointAt(points, 2.5, "elapsed_seconds")).toBeNull();
  expect(pointAt(points, 0.25, "progress")).toBeNull();
  expect(pointAt(points, 5, "elapsed_seconds")).toBe(points[1]);
});

test("keeps stationary progress while sensors change with real time", () => {
  const points = effortPoints();
  points[1].progress = 0;
  expect(pointAt(points, 2.5, "elapsed_seconds")).toMatchObject({
    progress: 0,
    power_w: 100,
  });
  expect(pointAt(points, 0, "progress")).toBe(points[0]);
});

test("shares interpolated cadence between comparison and race playback", () => {
  const effort = effortAttempt("rider");
  expect(comparisonChartRows([effort], "cadence_rpm")[25]).toEqual({
    progress: 25,
    rider: 40,
  });
  expect(liveRows([effort], 2.5)[0].point?.cadence_rpm).toBe(40);
  effort.points[1].break_before = true;
  expect(comparisonChartRows([effort], "cadence_rpm")[25]).toEqual({
    progress: 25,
    rider: null,
  });
  expect(liveRows([effort], 2.5)[0]).toMatchObject({ point: null, gap: null });
});
