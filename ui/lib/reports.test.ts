import { expect, test } from "vitest";
import { REPORTS, findReport } from "./reports";
import { reportBounds, shiftReportBounds } from "./reportRange";
import {
  reportDuration,
  reportValue,
  entryValue,
  coverage,
} from "./reportFormatting";
import { reportExportURL } from "./reportExport";
import type { ReportEntry } from "./reports";

test("catalog supplies every requested report with one shared definition", () => {
  expect(REPORTS).toHaveLength(7);
  expect(findReport("summary")?.title).toBe("Summary");
  expect(findReport("bad")).toBeUndefined();
});
test("date presets include today and preserve calendar month ends", () => {
  const now = new Date(2026, 10, 10, 12);
  expect(reportBounds("all", now)).toEqual({ start_date: "", end_date: "" });
  expect(reportBounds("7", now)).toEqual({
    start_date: "2026-11-04",
    end_date: "2026-11-10",
  });
  expect(reportBounds("1y", now)).toEqual({
    start_date: "2025-11-11",
    end_date: "2026-11-10",
  });
  expect(reportBounds("6m", new Date(2026, 7, 31, 12)).start_date).toBe(
    "2026-03-01",
  );
  expect(shiftReportBounds("2026-11-04", "2026-11-10", -1)).toEqual({
    start_date: "2026-10-28",
    end_date: "2026-11-03",
  });
});
test("report formatting distinguishes null from saved zero and retains long durations", () => {
  expect(reportDuration(1069346)).toBe("297:02:26");
  expect(reportValue(1609.344, "distance", "imperial")).toBe("1.00 mi");
  expect(reportValue(1000, "distance", "metric")).toBe("1.00 km");
  expect(reportValue(null, "time", "imperial")).toBe("--");
  expect(reportValue(0, "ascent", "imperial")).toBe("0 ft");
  expect(coverage({ value: 0, known: 3 }, 5)).toBe(
    "3 of 5 activities with data",
  );
});
test("entry grid chooses the explicit duration without fallback", () => {
  const entry = {
    moving_seconds: null,
    elapsed_seconds: 4200,
    timer_seconds: 3600,
  } as ReportEntry;
  const definition = findReport("total-activity-time")!;
  expect(entryValue(entry, definition, "moving")).toBeNull();
  expect(entryValue(entry, definition, "elapsed")).toBe(4200);
  expect(entryValue(entry, definition, "timer")).toBe(3600);
});
test("export carries applied multi-type and date filters while excluding pagination", () => {
  const url = new URL(
    reportExportURL("https://move.example/api", {
      report: "summary",
      sports: ["mountain_bike", "run"],
      page: 4,
      start_date: "2026-01-01",
    }),
  );
  expect(url.searchParams.getAll("sports")).toEqual(["mountain_bike", "run"]);
  expect(url.searchParams.has("page")).toBe(false);
  expect(url.searchParams.get("start_date")).toBe("2026-01-01");
});
