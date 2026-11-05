import { expect, test } from "vitest";
import { yearlyBestFixture, yearlyPageFixture } from "@/tests/fixtures/yearly";
import { improvementLabel, yearlyProgressSummary } from "./segmentYearly";
test.each([
  [null, "--"],
  [0, "No change"],
  [5.25, "5.3s faster"],
  [-4, "4.0s slower"],
] as const)("formats saved improvement %s", (value, label) =>
  expect(improvementLabel(value)).toBe(label),
);

test("summarizes the complete saved history using its published improvement", () => {
  const first = { ...yearlyBestFixture, year: 2020, duration_seconds: 40 };
  expect(
    yearlyProgressSummary({
      ...yearlyPageFixture,
      total: 2,
      years: [yearlyBestFixture, first],
    }),
  ).toBe("Overall change: 40s to 30s, 10.0s faster from 2020 to 2025.");
});
test("describes a single recorded year", () => {
  expect(yearlyProgressSummary(yearlyPageFixture)).toBe(
    "Only 2025 has a recorded result so far: 30s.",
  );
});
test("does not describe a partial page as a complete history", () => {
  expect(yearlyProgressSummary({ ...yearlyPageFixture, total: 26 })).toBeNull();
});
