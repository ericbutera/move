import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityDetail from "./ActivityDetail";
import ActivityDetailHeader from "./ActivityDetailHeader";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import { activitySegmentsFixture } from "@/tests/fixtures/activitySegments";
import { expectMarkup } from "@/tests/markup";
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({ useQuery: () => ({ data: activityDetailsFixture }) }),
}));
vi.mock("../segments/SegmentStar", () => ({ default: () => null }));
vi.mock("./ActivityHeaderActions", () => ({ default: () => null }));
vi.mock("./ActivityRouteMap", () => ({ default: () => "Route map" }));
vi.mock("./ActivityAnalysisSections", () => ({ default: () => "Analysis" }));
vi.mock("next/navigation", () => ({ usePathname: () => "/activities/ride" }));

test("detail retains Bike's summary, data, route and analysis order", () => {
  const html = renderToStaticMarkup(<ActivityDetail id="ride" />);
  const labels = [
    "Morning ride",
    "Activity summary",
    "Activity data",
    "Route map",
    "Analysis",
  ];
  const positions = labels.map((label) => html.indexOf(label));
  expect(positions.every((position) => position >= 0)).toBe(true);
  expect(positions).toEqual([...positions].sort((left, right) => left - right));
});

test("matched results use expandable rows with saved metrics and awards", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentsTable id="ride" data={activitySegmentsFixture} />,
  );
  expectMarkup(html, [
    'aria-label="Matched segments"',
    "<details",
    "Test hill",
    "PR",
    "26",
    "runs",
  ]);
  expect(html).not.toContain("<table");
});

test("detail keeps the complete filename title from a native archive", () => {
  const title = "athlete@example.com_12345678901234567890";
  const html = renderToStaticMarkup(
    <ActivityDetailHeader activity={{ ...activityDetailsFixture, title }} />,
  );
  expect(html).toContain(title);
});

vi.mock("./ActivitySegmentRuns", () => ({ default: () => null }));
