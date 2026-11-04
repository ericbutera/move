import { describe, expect, test } from "vitest";
import {
  liveRows,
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
