import { expect, test } from "vitest";
import { effortAttempt } from "@/tests/fixtures/effort";
import { liveRows } from "./segmentDetail";
import { gapLabel, liveSpeedLabel } from "./effortLabels";
test("rounded zero differences do not display misleading signs", () => {
  const row = {
    ...liveRows([effortAttempt("rider")], 0)[0],
    isLeader: false,
    speedDelta: -0.0001,
    gap: 0.0001,
  };
  expect(gapLabel(row)).toBe("0.0s");
  expect(liveSpeedLabel(row, "imperial")).toBe("0.0 mph");
});
