import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityDetail from "./ActivityDetail";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import { segmentEffortFixture } from "@/tests/fixtures/activityAnalysis";
import { expectMarkup } from "@/tests/markup";
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({ useQuery: () => ({ data: activityDetailsFixture }) }),
}));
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
    <ActivitySegmentsTable efforts={[segmentEffortFixture]} />,
  );
  expectMarkup(html, [
    'aria-label="Matched segments"',
    "<details",
    "collapse-title",
    "Test hill",
    "PR",
    "Ascent",
    "Grade",
    "View on route",
  ]);
  expect(html).not.toContain("<table");
});
