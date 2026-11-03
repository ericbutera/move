import { expect, test } from "vitest";
import { elapsedAxisLabel, signalRows, signalSeries } from "./activitySignals";
import { signalPoint } from "@/tests/fixtures/activityAnalysis";

test("ride-signal presentation preserves zero sensors and explicit route/time gaps", () => {
  const points = [
    signalPoint,
    { ...signalPoint, elapsed_seconds: 60, power_w: 200, break: true },
  ];
  const series = signalSeries(points);
  expect(series.find((entry) => entry.key === "power")?.summary).toBe(
    "Shown peak 200 W",
  );
  const rows = signalRows(points);
  expect(rows).toHaveLength(3);
  expect(rows[0]?.power).toBe(0);
  expect(rows[1]?.heartRate).toBeNull();
  expect(rows[2]?.heartRate).toBe(120);
  expect(elapsedAxisLabel(3660)).toBe("1h 1m");
});

test("empty and missing sensor data do not invent zero signal series", () => {
  expect(signalSeries([])).toEqual([]);
  expect(signalSeries([signalPoint])).toEqual([]);
  expect(
    signalSeries([signalPoint, { ...signalPoint, heart_rate_bpm: null }]).map(
      (series) => series.key,
    ),
  ).not.toContain("heartRate");
});
