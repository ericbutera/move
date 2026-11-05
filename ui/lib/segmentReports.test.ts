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
