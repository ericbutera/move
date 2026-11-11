import { expect, test } from "vitest";
import {
  REPORT_RANGES,
  applyReportPreset,
  reportBounds,
  reportPreset,
  shiftReportBounds,
} from "./reportRange";
import { defaultReportRange } from "./useReportSelection";
import { findReport } from "./reports";
const now = new Date(2026, 10, 11, 12);
test.each([
  ["1d", "2026-11-11", "day"],
  ["1w", "2026-11-05", "day"],
  ["1m", "2026-10-12", "day"],
  ["6m", "2026-05-12", "month"],
  ["1y", "2025-11-12", "month"],
  ["2y", "2024-11-12", "month"],
  ["3y", "2023-11-12", "month"],
  ["5y", "2021-11-12", "year"],
  ["10y", "2016-11-12", "year"],
] as const)(
  "%s uses inclusive calendar bounds and %s grouping",
  (range, start, grouping) => {
    expect(reportBounds(range, now)).toEqual({
      start_date: start,
      end_date: "2026-11-11",
    });
    expect(reportPreset(range).interval).toBe(grouping);
  },
);
test("presets include exactly the requested choices and sensible report defaults", () => {
  expect(REPORT_RANGES.map((range) => range.label)).toEqual([
    "Day",
    "Week",
    "Month",
    "6 months",
    "Year",
    "2 years",
    "3 years",
    "5 years",
    "10 years",
  ]);
  expect(defaultReportRange(findReport("summary")!)).toBe("10y");
  expect(defaultReportRange(findReport("total-distance")!)).toBe("1y");
});
test("choosing a preset resets grouping and preserves activity and duration choices", () => {
  const manual = {
    sports: ["mountain_bike", "run"],
    time_basis: "elapsed",
    interval: "year",
    timezone: "America/Detroit",
  } as const;
  const original = { ...manual, sports: [...manual.sports] };
  const weekly = applyReportPreset(original, "1w", now);
  expect(weekly).toMatchObject({
    sports: manual.sports,
    time_basis: "elapsed",
    interval: "day",
    timezone: "America/Detroit",
  });
  expect(
    applyReportPreset({ ...weekly, interval: "month" }, "5y", now).interval,
  ).toBe("year");
  expect(original.interval).toBe("year");
});
test("calendar ranges preserve month and leap-year ends and custom shifts", () => {
  expect(reportBounds("1m", new Date(2026, 7, 31, 12)).start_date).toBe(
    "2026-08-01",
  );
  expect(reportBounds("1m", new Date(2024, 2, 31, 12)).start_date).toBe(
    "2024-03-01",
  );
  expect(reportBounds("1y", new Date(2024, 1, 29, 12)).start_date).toBe(
    "2023-03-01",
  );
  expect(shiftReportBounds("2026-11-05", "2026-11-11", -1)).toEqual({
    start_date: "2026-10-29",
    end_date: "2026-11-04",
  });
});
