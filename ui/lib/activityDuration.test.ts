import { expect, test } from "vitest";
import { activityFixture } from "@/tests/fixtures/activity";
import { activityDuration } from "./activityDuration";

test.each([
  [0, 60, 90, "Moving time", "0s"],
  [30, 60, 90, "Moving time", "30s"],
  [null, 0, 90, "Timer time", "0s"],
  [null, 60, 90, "Timer time", "1m 00s"],
  [null, null, 90, "Elapsed time", "1m 30s"],
  [null, null, null, "Elapsed time", "--"],
] as const)(
  "identifies the duration source for %s/%s/%s",
  (moving, timer, elapsed, label, value) => {
    expect(
      activityDuration({
        ...activityFixture.metrics,
        moving_seconds: moving,
        timer_seconds: timer,
        elapsed_seconds: elapsed,
      }),
    ).toEqual({ label, value });
  },
);
