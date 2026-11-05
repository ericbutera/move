import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import SegmentYearlyResults from "./SegmentYearlyResults";
vi.mock("./SegmentYearlyChart", () => ({
  default: () => <div>Yearly chart</div>,
}));
const page = {
  years: [],
  total: 0,
  page: 1,
  per_page: 25,
  calculated_at: null,
};
test("distinguishes missing publication from completed empty history", () => {
  expect(
    renderToStaticMarkup(
      <SegmentYearlyResults data={page} segmentID="segment" />,
    ),
  ).toContain("awaiting calculation");
  expect(
    renderToStaticMarkup(
      <SegmentYearlyResults
        data={{ ...page, calculated_at: "2026-01-01T00:00:00Z" }}
        segmentID="segment"
      />,
    ),
  ).toContain("No dated, timed attempts");
});
test("shows saved year, deltas, date and links using shared grid controls", () => {
  const html = renderToStaticMarkup(
    <SegmentYearlyResults
      segmentID="segment"
      data={{
        ...page,
        total: 1,
        calculated_at: "2026-01-01T00:00:00Z",
        years: [
          {
            year: 2025,
            effort_id: "effort",
            activity_id: "ride",
            title: "Test ride",
            started_at: "2025-01-05T19:05:00Z",
            duration_seconds: 30,
            improvement_previous_seconds: 5,
            improvement_first_seconds: 10,
          },
        ],
      }}
    />,
  );
  expectMarkup(html, [
    "Yearly chart",
    "30s",
    "5.0s faster",
    "10.0s faster",
    "January 5, 2025 7:05pm",
    "/segments/segment?efforts=effort",
    "/activities/ride",
  ]);

  expect(html).not.toContain("awaiting calculation");
});
