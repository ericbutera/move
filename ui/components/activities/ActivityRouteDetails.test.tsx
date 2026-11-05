import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityRouteDetails from "./ActivityRouteDetails";
import {
  climbFixture,
  emptyActivityAnalysis,
} from "@/tests/fixtures/activityAnalysis";

vi.mock("./ActivitySegmentResults", () => ({
  default: () => <p>Segment results</p>,
}));

test.each([
  ["empty", "ready", "Climb 1"],
  ["ready", "ready", "Segment results"],
  ["pending", "ready", "Segment results"],
  ["failed", "ready", "Segment results"],
  ["empty", "failed", "Segment results"],
  ["empty", "empty", "Segment results"],
] as const)(
  "initial route panel respects %s segments, %s climbs results",
  (segments, climbs, text) => {
    const data = {
      ...emptyActivityAnalysis,
      climbs: [climbFixture],
      climb_count: climbs === "empty" ? 0 : 1,
      status: { ...emptyActivityAnalysis.status, segments, climbs },
    };
    const html = renderToStaticMarkup(
      <ActivityRouteDetails id="ride" data={data} />,
    );
    expect(html).toContain(text);
    expect(html).toContain('aria-label="Segments"');
  },
);
