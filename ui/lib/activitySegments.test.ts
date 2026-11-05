import { expect, test } from "vitest";
import { runRows, segmentRefetchInterval } from "./activitySegments";
import {
  activityRunsFixture,
  activitySegmentsFixture,
} from "@/tests/fixtures/activitySegments";
test("run numbers remain absolute across pages and untimed runs stay missing", () => {
  const data = {
    ...activityRunsFixture,
    efforts: [{ ...activityRunsFixture.efforts[0], duration_seconds: null }],
  };
  expect(runRows(data)[0]).toMatchObject({ run: 26, seconds: null });
});
test("polls pending matching and playback but stops on completed or failed reads", () => {
  expect(
    segmentRefetchInterval({ ...activitySegmentsFixture, status: "pending" }),
  ).toBe(1500);
  expect(
    segmentRefetchInterval({
      ...activityRunsFixture,
      efforts: [
        { ...activityRunsFixture.efforts[0], playback_status: "pending" },
      ],
    }),
  ).toBe(1500);
  for (const status of ["ready", "empty", "failed"] as const) {
    expect(segmentRefetchInterval({ ...activitySegmentsFixture, status })).toBe(
      false,
    );
  }
  expect(segmentRefetchInterval(undefined)).toBe(false);
});
