import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { splitAnalysisFixture } from "@/tests/fixtures/splits";
import { expectMarkup } from "@/tests/markup";
import type { SplitAnalysis } from "@/lib/segmentSplits";
import SegmentSplitResults from "./SegmentSplitResults";
vi.mock("./SegmentSplitMap", () => ({
  default: ({ children }: { children: React.ReactNode }) => (
    <div className="h-96">Section map{children}</div>
  ),
}));
vi.mock("./SegmentSplitChart", () => ({
  default: () => <div>Section chart</div>,
}));
vi.mock("@/lib/unitPreferences", () => ({ useUnitSystem: () => "metric" }));
function markup(data?: SplitAnalysis) {
  return renderToStaticMarkup(
    <SegmentSplitResults data={data} points={[]} count={5} change={vi.fn()} />,
  );
}
test("renders saved theoretical best, available time and section winners without the repeated ride title", () => {
  const html = markup(splitAnalysisFixture);
  expectMarkup(html, [
    "8.0s",
    "6.0s",
    "Section map",
    "Section chart",
    "Top splits",
    "/activities/best-ride",
  ]);
  expect(html).not.toContain("Native ride");
  expect(html).not.toContain("January 5, 2026 7:05pm");
});
test.each(["pending", "empty"] as const)(
  "keeps %s output distinct inside the same reserved cards",
  (status) => {
    const html = markup({ ...splitAnalysisFixture, status });
    expect(html).toContain(
      status === "pending" ? "awaiting calculation" : "No complete, continuous",
    );
    expectMarkup(html, [
      "Theoretical best",
      "h-96",
      "h-72",
      "h-[28rem]",
      "Segment split times",
    ]);
  },
);
test("loading reserves the summary, map, chart and table dimensions before results arrive", () => {
  const html = markup();
  expect(html).not.toContain("Section chart");
  expectMarkup(html, [
    "Theoretical best",
    "h-96",
    "h-72",
    "h-[28rem]",
    "Segment split times",
    "Loading split analysis",
  ]);
});
test("missing selected data retains published bests and the chart's reserved space", () => {
  const html = markup({
    ...splitAnalysisFixture,
    selected: null,
    selected_status: "unavailable",
  });
  expectMarkup(html, ["8.0s", "Choose another effort above", "h-72"]);
  expect(html).not.toContain("Section chart");
});
