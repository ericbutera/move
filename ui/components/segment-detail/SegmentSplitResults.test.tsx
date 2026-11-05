import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { splitAnalysisFixture } from "@/tests/fixtures/splits";
import { expectMarkup } from "@/tests/markup";
import SegmentSplitResults from "./SegmentSplitResults";
vi.mock("./SegmentSplitMap", () => ({ default: () => <div>Section map</div> }));
vi.mock("./SegmentSplitChart", () => ({
  default: () => <div>Section chart</div>,
}));
vi.mock("@/lib/unitPreferences", () => ({ useUnitSystem: () => "metric" }));
test("renders saved theoretical best, available time and section winners", () => {
  const html = renderToStaticMarkup(
    <SegmentSplitResults data={splitAnalysisFixture} points={[]} />,
  );
  expectMarkup(html, [
    "8.0s",
    "6.0s",
    "Native ride",
    "January 5, 2026 7:05pm",
    "Section map",
    "Section chart",
    "Top splits",
    "/activities/best-ride",
  ]);

  expect(html).not.toContain("awaiting calculation");
});
test.each(["pending", "empty"] as const)(
  "keeps %s output distinct",
  (status) => {
    const html = renderToStaticMarkup(
      <SegmentSplitResults
        data={{ ...splitAnalysisFixture, status }}
        points={[]}
      />,
    );
    expect(html).toContain(
      status === "pending" ? "awaiting calculation" : "No complete, continuous",
    );
    expect(html).not.toContain("Theoretical best");
  },
);
test("missing selected data retains published bests without inventing gaps", () => {
  const html = renderToStaticMarkup(
    <SegmentSplitResults
      data={{
        ...splitAnalysisFixture,
        selected: null,
        selected_status: "unavailable",
      }}
      points={[]}
    />,
  );
  expectMarkup(html, ["8.0s", "Choose another effort above"]);
  expect(html).not.toContain("Section chart");
});
