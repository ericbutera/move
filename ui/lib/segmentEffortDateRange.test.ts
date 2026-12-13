import { expect, test } from "vitest";
import { effortDateBounds } from "./segmentEffortDateRange";

test.each([
  ["day", "2024-02-29", "2024-03-01"],
  ["week", "2024-02-26", "2024-03-04"],
  ["month", "2024-02-01", "2024-03-01"],
  ["year", "2024-01-01", "2025-01-01"],
] as const)(
  "the %s preset returns its UTC calendar bounds",
  (preset, from, to) => {
    const now = new Date("2024-02-29T23:55:00Z");
    expect(effortDateBounds(preset, now)).toEqual({
      from: from + "T00:00:00.000Z",
      to: to + "T00:00:00.000Z",
    });
  },
);

test("weeks start Monday in UTC, even when the local calendar shows Sunday", () => {
  const now = new Date("2026-01-04T23:30:00-05:00");
  expect(effortDateBounds("week", now)).toEqual({
    from: "2026-01-05T00:00:00.000Z",
    to: "2026-01-12T00:00:00.000Z",
  });
});
