import { expect, test } from "vitest";
import { activityFixture } from "@/tests/fixtures/activity";
import { activityDuration } from "./activityDuration";

test.each([
  { seconds: [0, 60, 90], label: "Moving time", value: "0s" },
  { seconds: [30, 60, 90], label: "Moving time", value: "30s" },
  { seconds: [null, 0, 90], label: "Timer time", value: "0s" },
  { seconds: [null, 60, 90], label: "Timer time", value: "1m 00s" },
  { seconds: [null, null, 90], label: "Elapsed time", value: "1m 30s" },
  { seconds: [null, null, null], label: "Elapsed time", value: "--" },
] as const)(
  "identifies $label from $seconds",
  ({ seconds: [moving, timer, elapsed], label, value }) => {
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
