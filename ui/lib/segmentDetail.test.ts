import { describe, expect, test } from "vitest";
import {
  liveRows,
  parseSelectedEffortIdsParam,
  pointAt,
  type Attempt,
  type EffortPoint,
} from "./segmentDetail";
const points: EffortPoint[] = [
  {
    progress: 0,
    elapsed_seconds: 0,
    latitude: 40,
    longitude: -83,
    elevation_m: null,
    heart_rate_bpm: null,
    power_w: null,
    speed_mps: null,
  },
  {
    progress: 0.5,
    elapsed_seconds: 5,
    latitude: 40,
    longitude: -82.5,
    elevation_m: null,
    heart_rate_bpm: null,
    power_w: null,
    speed_mps: null,
  },
  {
    progress: 1,
    elapsed_seconds: 20,
    latitude: 40,
    longitude: -82,
    elevation_m: null,
    heart_rate_bpm: null,
    power_w: null,
    speed_mps: null,
  },
];
function attempt(id: string, multiplier: number): Attempt {
  return {
    id,
    activity_id: id,
    title: id,
    started_at: null,
    duration_seconds: 20 * multiplier,
    distance_m: 100,
    rank: null,
    award: null,
    points: points.map((point) => ({
      ...point,
      elapsed_seconds: point.elapsed_seconds * multiplier,
    })),
  };
}
describe("Bike comparison behavior with saved Move observations", () => {
  test("interpolates the actual irregular timing instead of assuming constant speed", () => {
    expect(pointAt(points, 10, "elapsed_seconds")?.progress).toBeCloseTo(2 / 3);
    expect(pointAt(points, 0.5, "progress")?.elapsed_seconds).toBe(5);
    expect(pointAt([], 1, "progress")).toBeNull();
  });
  test("preserves rider order while live leaders and finish gaps change", () => {
    const selected = [attempt("slow", 2), attempt("fast", 1)];
    const during = liveRows(selected, 10);
    expect(during.map((row) => row.effort.id)).toEqual(["slow", "fast"]);
    expect(during[1].gap).toBe(0);
    expect(during[0].gap).toBeGreaterThan(0);
    const finish = liveRows(selected, 45);
    expect(finish[0].gap).toBe(20);
    expect(finish[1].gap).toBe(0);
  });
  test("ignores malformed IDs and keeps stable deduplicated selections", () => {
    const id = "00000000-0000-4000-8000-000000000001";
    expect(parseSelectedEffortIdsParam(`${id},bad,${id}`)).toEqual([id]);
  });
});
