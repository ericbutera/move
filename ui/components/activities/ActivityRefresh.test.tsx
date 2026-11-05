import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityDetail from "./ActivityDetail";
import ActivityAnalysisSections from "./ActivityAnalysisSections";
import ActivitySegmentResults from "./ActivitySegmentResults";
import ActivitySegmentRuns from "./ActivitySegmentRuns";
import { activityDetailsFixture } from "@/tests/fixtures/activity";
import {
  activitySegmentsFixture,
  activityRunsFixture,
} from "@/tests/fixtures/activitySegments";
import { emptyActivityAnalysis } from "@/tests/fixtures/activityAnalysis";
import { expectMarkup } from "@/tests/markup";
const state = vi.hoisted(() => ({ status: 503, loaded: true }));
function query<T>(data: T) {
  return {
    data: state.loaded ? data : undefined,
    isPending: false,
    isError: true,
    error: { response: { status: state.status } },
    refetch: vi.fn(),
  };
}
vi.mock("@/lib/useApi", () => ({
  useApi: () => ({ useQuery: () => query(activityDetailsFixture) }),
}));
vi.mock("@/lib/useActivityAnalysis", () => ({
  useActivityAnalysis: () => ({
    query: query(emptyActivityAnalysis),
    retry: vi.fn(),
    pages: {},
    paginate: vi.fn(),
  }),
}));
vi.mock("@/lib/useActivitySegments", () => ({
  useActivitySegmentRuns: () => ({
    query: query(activityRunsFixture),
    page: 1,
    setPage: vi.fn(),
  }),
  useActivitySegments: () => ({
    query: query(activitySegmentsFixture),
    page: 1,
    setPage: vi.fn(),
  }),
}));
vi.mock("./ActivityHeaderActions", () => ({ default: () => null }));
vi.mock("./ActivityRouteMap", () => ({ default: () => null }));
vi.mock("./ActivityAnalysisCards", () => ({ default: () => "Saved analysis" }));
vi.mock("./ActivitySegmentsTable", () => ({
  default: () => "Saved segment rows",
}));
vi.mock("./ActivityRunChart", () => ({ default: () => "Saved run chart" }));
const surfaces = [
  [
    "runs",
    () => (
      <ActivitySegmentRuns
        id="ride"
        recordingID="recording"
        group={activitySegmentsFixture.groups[0]}
        color="#123456"
      />
    ),
    "Saved run chart",
  ],
  ["activity", () => <ActivityDetail id="ride" />, "Morning ride"],
  ["analysis", () => <ActivityAnalysisSections id="ride" />, "Saved analysis"],
  [
    "segments",
    () => <ActivitySegmentResults id="ride" data={emptyActivityAnalysis} />,
    "Saved segment rows",
  ],
] as const;
test.each(surfaces)(
  "%s retains saved results after a transient refresh failure",
  (_name, render, saved) => {
    state.loaded = true;
    state.status = 503;
    expectMarkup(renderToStaticMarkup(render()), [
      saved,
      "Showing last loaded results",
      "Retry",
    ]);
  },
);
test.each(surfaces)(
  "%s never invents a result after an initial load failure",
  (_name, render, saved) => {
    state.loaded = false;
    state.status = 503;
    const html = renderToStaticMarkup(render());
    expect(html).toContain('role="alert"');
    expect(html).not.toContain(saved);
  },
);
test.each(surfaces)(
  "%s hides stale results on source conflicts or denied access",
  (_name, render, saved) => {
    state.loaded = true;
    for (const status of [403, 409]) {
      state.status = status;
      expect(renderToStaticMarkup(render())).not.toContain(saved);
    }
  },
);
