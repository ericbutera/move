import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySegmentRow from "./ActivitySegmentRow";
import { segmentEffortFixture } from "@/tests/fixtures/activityAnalysis";

vi.mock("next/navigation", () => ({ usePathname: () => "/activities/ride" }));

test.each(["pending", "failed", "empty"] as const)(
  "%s effort keeps its segment link without exposing playback",
  (status) => {
    const html = renderToStaticMarkup(
      <ActivitySegmentRow
        effort={{ ...segmentEffortFixture, playback_status: status }}
      />,
    );
    expect(html).toContain('href="/segments/segment"');
    expect(html).not.toContain("efforts=");
    expect(html).not.toContain("View on route");
  },
);

test("completed effort exposes its saved playback points", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentRow effort={segmentEffortFixture} />,
  );
  expect(html).toContain("/segments/segment?efforts=effort");
  expect(html).toContain("View on route");
});
