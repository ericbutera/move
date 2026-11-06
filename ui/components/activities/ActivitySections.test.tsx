import { activityProcessingControls } from "@/tests/fixtures/activityProcessing";
import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityDetail from "./ActivityDetail";
import ActivityAnalysisSections from "./ActivityAnalysisSections";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import { activitySegmentsFixture } from "@/tests/fixtures/activitySegments";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";

vi.mock("@/lib/useInvalidateActivity", () => ({
  useInvalidateActivity: () => vi.fn(),
}));

const fixture = vi.hoisted(() => ({ failed: false }));
vi.mock("@/lib/useActivityActions", () => ({
  useActivityActions: () => ({
    editing: false,
    processing: activityProcessingControls(),
    setEditing: vi.fn(),
    changeSport: vi.fn(),
    change: vi.fn(),
    remove: vi.fn(),
    mutations: { update: {}, remove: {} },
  }),
}));
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({
    useMutation: () => ({ mutateAsync: vi.fn() }),
    useQuery: (_method: string, path: string) => {
      if (path === "/activities/{id}") return { data: activityDetailsFixture };
      if (path.endsWith("/segments"))
        return {
          data: {
            ...activitySegmentsFixture,
            groups: [],
            total: 0,
            status: "empty",
          },
        };
      if (path.endsWith("/analysis"))
        return {
          data: fixture.failed ? undefined : emptyActivityAnalysis,
          isError: fixture.failed,
          refetch: vi.fn(),
        };
      return { data: undefined };
    },
  }),
}));

test("the detail page shows Bike's cards in order with honest empty analysis sections", () => {
  fixture.failed = false;
  const html = renderToStaticMarkup(<ActivityDetail id="ride" />);
  const titles = [
    "Activity summary",
    "Activity data",
    "Route map",
    "Segments and climbs",
    "Zone distribution",
    "Ride signals",
    "Lap splits",
  ];
  let previous = -1;
  for (const title of titles) {
    const index = html.indexOf(title);
    expect(index).toBeGreaterThan(previous);
    previous = index;
  }
  expect(html).toContain("Edit activity");
  expect(html).toContain("Reprocess original");
  expect(html).toContain("Rebuild analysis");
  expect(html).toContain("Delete activity");
  expect(html).toContain("No matched segments");
  expect(html).toContain('aria-label="Climbs"');
  expect(html).toContain("Heart-rate zone analysis is unavailable");
  expect(html).toContain("No ride signals are available");
  expect(html).toContain("No lap splits are available");
});

test("analysis request failures remain errors instead of becoming empty activity facts", () => {
  fixture.failed = true;
  const html = renderToStaticMarkup(<ActivityAnalysisSections id="ride" />);
  expect(html).toContain("Activity details could not be loaded");
  expect(html).toContain("Try again");
  expect(html).not.toContain("No ride signals");
});
