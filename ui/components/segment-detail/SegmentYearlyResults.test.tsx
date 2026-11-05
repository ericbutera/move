import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import { yearlyPageFixture } from "@/tests/fixtures/yearly";
import SegmentYearlyResults from "./SegmentYearlyResults";
vi.mock("./SegmentYearlyChart", () => ({
  default: () => <div>Yearly chart</div>,
}));
function render(data = yearlyPageFixture) {
  return renderToStaticMarkup(
    <SegmentYearlyResults data={data} segmentID="segment" />,
  );
}
test("distinguishes missing publication from completed empty history", () => {
  expect(render({ ...yearlyPageFixture, calculated_at: null })).toContain(
    "awaiting calculation",
  );
  expect(render({ ...yearlyPageFixture, total: 0, years: [] })).toContain(
    "No dated, timed attempts",
  );
});
test("shows saved results in Bike's yearly grid with shared dates and links", () => {
  const html = render();
  expectMarkup(html, [
    "Yearly chart",
    "Fastest",
    "YoY",
    "Since first",
    "Ride",
    "Date",
    "5.0s faster",
    "10.0s faster",
    "January 5, 2025 7:05pm",
    "/segments/segment?efforts=effort",
    "/activities/ride",
  ]);
  expect(html.match(/<td/g)).toHaveLength(5);
});
