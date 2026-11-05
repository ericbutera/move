import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityEffortSelection from "./ActivityEffortSelection";
import { segmentEffortFixture } from "@/tests/fixtures/activityAnalysis";

vi.mock("next/navigation", () => ({ usePathname: () => "/activities/ride" }));

test.each(["pending", "failed", "empty"] as const)(
  "%s effort does not expose playback",
  (status) => {
    const html = renderToStaticMarkup(
      <ActivityEffortSelection
        effort={{ ...segmentEffortFixture, playback_status: status }}
      />,
    );
    expect(html).not.toContain("efforts=");
    expect(html).not.toContain("View on route");
  },
);

test("completed effort exposes its saved playback points", () => {
  const html = renderToStaticMarkup(
    <ActivityEffortSelection effort={segmentEffortFixture} />,
  );
  expect(html).toContain("/activities/ride?segment=segment&amp;efforts=effort");
  expect(html).toContain("View on route");
});
