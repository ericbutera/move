import { expect, test } from "vitest";
import { improvementLabel } from "./segmentYearly";
test.each([
  [null, "--"],
  [0, "No change"],
  [5.25, "5.3s faster"],
  [-4, "4.0s slower"],
] as const)("formats saved improvement %s", (value, label) =>
  expect(improvementLabel(value)).toBe(label),
);
