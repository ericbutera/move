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

test("expanded runs stay on separate lines within a keyboard-scrollable three-row list", () => {
  const data = {
    ...activityRunsFixture,
    page: 1,
    efforts: Array.from({ length: 5 }, (_, index) => ({
      ...activityRunsFixture.efforts[0],
      id: `effort-${index}`,
    })),
  };
  const html = renderToStaticMarkup(<ActivityRunLinks rows={runRows(data)} />);
  expectMarkup(html, [
    "max-h-24 overflow-y-auto",
    'tabindex="0"',
    "h-8 items-center",
    "whitespace-nowrap",
    "Run 1:",
    "Run 5:",
  ]);
  expect(html.match(/<li /g)).toHaveLength(5);
  expect(html).not.toContain("flex-wrap");
  expect(html).toContain("PR");
});

test("scrolling run rows preserve earned awards after their current ranks leave the top ten", () => {
  const data = {
    ...activityRunsFixture,
    efforts: [
      {
        ...activityRunsFixture.efforts[0],
        personal_rank: 78,
        award: "personal-best",
      },
    ],
  };
  const html = renderToStaticMarkup(<ActivityRunLinks rows={runRows(data)} />);
  expect(html).toContain("PR");
  expect(html).not.toContain("Current rank in your segment history");
});
