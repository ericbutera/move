import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivitySegmentsTable from "./ActivitySegmentsTable";
import ActivitySegmentFacts from "./ActivitySegmentFacts";
import ActivityRunLinks from "./ActivityRunLinks";
import {
  activitySegmentsFixture,
  activityRunsFixture,
} from "@/tests/fixtures/activitySegments";
import { runRows } from "@/lib/activitySegments";
import { expectMarkup } from "@/tests/markup";
vi.mock("../segments/SegmentStar", () => ({ default: () => null }));
vi.mock("next/navigation", () => ({ usePathname: () => "/activities/ride" }));
test("one segment row shows the complete run count and saved best", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentsTable id="ride" data={activitySegmentsFixture} />,
  );
  expectMarkup(html, ["26", "runs", "Test hill", "PR", "<details"]);
  expect(html.match(/class="list-row/g)).toHaveLength(1);
});
test("full-run facts do not change with the displayed attempt page", () => {
  const html = renderToStaticMarkup(
    <ActivitySegmentFacts group={activitySegmentsFixture.groups[0]} />,
  );
  expect(html).toMatch(/Best.*30s.*Peak HR.*180.*faster/s);
});
test("each saved run retains its number, earned award and exact route selection", () => {
  const html = renderToStaticMarkup(
    <ActivityRunLinks rows={runRows(activityRunsFixture)} />,
  );
  expect(html).toContain(
    'href="/activities/ride?segment=segment&amp;efforts=last-effort#activity-route-map"',
  );
  expectMarkup(html, [
    "26",
    "30s",
    "PR",
    "efforts=last-effort",
    "View on route",
  ]);
});
test.each(["pending", "empty"] as const)(
  "empty %s matching keeps its truthful state",
  (status) => {
    const html = renderToStaticMarkup(
      <ActivitySegmentsTable
        id="ride"
        data={{ ...activitySegmentsFixture, groups: [], status }}
      />,
    );
    expect(html.includes("No matched segments")).toBe(status === "empty");
  },
);

vi.mock("./ActivitySegmentRuns", () => ({ default: () => null }));
