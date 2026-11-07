import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { activitySegmentsFixture } from "@/tests/fixtures/activitySegments";
import ActivitySegmentRow from "./ActivitySegmentRow";
vi.mock("../segments/SegmentStar", () => ({ default: () => "Star" }));
vi.mock("./ActivitySegmentRuns", () => ({ default: () => "Saved runs" }));
vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
}));
test.each([true, false])(
  "starred=%s controls the initial expanded runs",
  (starred) => {
    const html = renderToStaticMarkup(
      <ActivitySegmentRow
        id="ride"
        recordingID="recording"
        group={{ ...activitySegmentsFixture.groups[0], starred }}
        color="#008080"
      />,
    );
    expect(html.includes('open=""')).toBe(starred);
    expect(html.includes("Saved runs")).toBe(starred);
    expect(html).toContain("Star");
  },
);
