import { describe, expect, test } from "vitest";
import {
  liveRows,
  comparePosition,
  parseSelectedEffortIdsParam,
  pointAt,
} from "./segmentDetail";
import {
  effortAttempt as attempt,
  effortPoints,
} from "@/tests/fixtures/effort";
const points = effortPoints();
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

test("uses arrival time at leader progress when the leader is stationary", () => {
  const leader = attempt("leader"),
    follower = attempt("follower", 2);
  leader.points.splice(2, 0, { ...leader.points[1], elapsed_seconds: 10 });
  const rows = liveRows([follower, leader], 8);
  expect(rows[1].isLeader).toBe(true);
  expect(rows[0].gap).toBe(5);
});
test("ranks finishers by duration, retains markers, and clears live sensors", () => {
  const rows = liveRows([attempt("slow", 2), attempt("fast")], 45);
  expect([...rows].sort(comparePosition).map((row) => row.effort.id)).toEqual([
    "fast",
    "slow",
  ]);
  expect(rows[0]).toMatchObject({
    gap: 20,
    finished: true,
    telemetry: null,
    speedDelta: null,
    point: { progress: 1 },
  });
});
test("calculates speed difference against the current leader", () => {
  const rows = liveRows([attempt("slow", 2), attempt("fast")], 5);
  expect(rows[0].speedDelta).toBe(-2);
  expect(rows[1].speedDelta).toBe(0);
});
