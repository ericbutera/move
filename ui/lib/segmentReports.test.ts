import { expect, test } from "vitest";
import { segmentReportHref } from "./segmentReports";
test("analysis links retain selected attempts while progress links identify only the segment", () => {
  expect(segmentReportHref("analysis", "segment", "first,second")).toBe(
    "/segments/analysis?segment_id=segment&efforts=first%2Csecond",
  );
  expect(segmentReportHref("progress", "segment", "first")).toBe(
    "/segments/progress?segment_id=segment",
  );
  expect(segmentReportHref("analysis", "other")).toBe(
    "/segments/analysis?segment_id=other",
  );
});
test("progress segment changes preserve the selected range/date and reset table pages", async () => {
  const { segmentReportSelectionHref } = await import("./segmentReports");
  const params = new URLSearchParams(
    "range=week&date=2026-11-08&page=2&efforts=old",
  );
  expect(segmentReportSelectionHref("progress", "other", params)).toBe(
    "/segments/progress?segment_id=other&range=week&date=2026-11-08",
  );
  expect(segmentReportSelectionHref("analysis", "other", params)).toBe(
    "/segments/analysis?segment_id=other",
  );
});
