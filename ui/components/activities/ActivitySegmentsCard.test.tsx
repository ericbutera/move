import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import type { SegmentGroup, SegmentGroups } from "@/lib/activitySegments";
import {
  activityRunsFixture,
  activitySegmentsFixture,
} from "@/tests/fixtures/activitySegments";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";
import { expectMarkup } from "@/tests/markup";
import ActivitySegmentResults from "./ActivitySegmentResults";

let segmentData: SegmentGroups;
vi.mock("@/lib/useActivitySegments", () => ({
  useActivitySegments: () => savedPage(segmentData),
  useActivitySegmentRuns: (_activityID: string, segmentID: string) => {
    const group = segmentData.groups.find(
      (row) => row.segment_id === segmentID,
    );
    return savedPage({
      ...activityRunsFixture,
      page: 1,
      total: group?.effort_count ?? 0,
      efforts: Array.from({ length: group?.effort_count ?? 0 }, (_, index) => ({
        ...activityRunsFixture.efforts[0],
        segment_id: segmentID,
        id: `${segmentID}-run-${index + 1}`,
      })),
    });
  },
}));
vi.mock("../segments/SegmentStar", () => ({ default: () => null }));
vi.mock("./ActivityRunPlot", () => ({ default: () => null }));
vi.mock("next/navigation", () => ({ usePathname: () => "/activities/ride" }));

function savedPage<T extends { page: number }>(data: T) {
  return {
    query: { data, isError: false, isPending: false, refetch: vi.fn() },
    page: data.page,
    setPage: vi.fn(),
  };
}

function renderCard(groups: SegmentGroup[]) {
  segmentData = {
    ...activitySegmentsFixture,
    groups,
    status: groups.length ? "ready" : "empty",
    total: groups.length,
  };
  return renderToStaticMarkup(
    <ActivitySegmentResults id="ride" data={emptyActivityAnalysis} />,
  );
}

const hill = { ...activitySegmentsFixture.groups[0], effort_count: 1 };
const loop = { ...hill, segment_id: "loop", title: "Test loop" };

test("shows the empty state when no segments match", () => {
  const html = renderCard([]);
  expect(html).toContain("No matched segments.");
  expect(html).not.toContain("<details");
});

test.each([
  { name: "one segment with one run", groups: [hill] },
  { name: "two distinct segments with one run each", groups: [hill, loop] },
  {
    name: "two distinct segments with one and three runs",
    groups: [hill, { ...loop, effort_count: 3 }],
  },
])("renders $name with every run under its segment", ({ groups }) => {
  const rows = renderCard(groups).match(/<details\b[\s\S]*?<\/details>/g) ?? [];
  expect(rows).toHaveLength(groups.length);
  groups.forEach(({ segment_id, title, effort_count }, index) => {
    const row = rows[index];
    expectMarkup(row, [
      `href="/segments/${segment_id}"`,
      `>${title}</a>`,
      `>${effort_count} ${effort_count === 1 ? "run" : "runs"}</span>`,
    ]);
    expect(row.match(/View on route/g)).toHaveLength(effort_count);
    for (let run = 1; run <= effort_count; run++) {
      expect(row).toContain(
        `efforts=${segment_id}-run-${run}#activity-route-map`,
      );
    }
  });
});
