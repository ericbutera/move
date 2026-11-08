import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import type { useSegmentReport } from "@/lib/useSegmentReport";
import { segmentFixture } from "@/tests/fixtures/segment";
import SegmentReportResults from "./SegmentReportResults";
vi.mock("../segment-detail/SegmentSplitAnalysis", () => ({
  default: () => <p>Saved splits</p>,
}));
vi.mock("../segment-detail/SegmentYearlyBests", () => ({
  default: () => <p>Saved yearly bests</p>,
}));
function state(isError = false) {
  return {
    id: "segment",
    query: {
      data: segmentFixture,
      isPending: false,
      isError,
      refetch: vi.fn(),
    },
  } as unknown as ReturnType<typeof useSegmentReport>;
}
test("each destination renders its saved analysis without the redundant segment link", () => {
  for (const [kind, expected] of [
    ["analysis", "Saved splits"],
    ["progress", "Saved yearly bests"],
  ] as const) {
    const html = renderToStaticMarkup(
      <SegmentReportResults state={state()} kind={kind} />,
    );
    expect(html).toContain(expected);
    expect(html).not.toContain("View segment");
  }
});
test("a failed metadata refresh retains the completed report and offers retry", () => {
  const html = renderToStaticMarkup(
    <SegmentReportResults state={state(true)} kind="progress" />,
  );
  expect(html).toContain("Saved yearly bests");
  expect(html).toContain("Retry");
});
test("analysis stays mounted while segment choices and metadata load", () => {
  const loading = {
    id: "",
    list: { query: { isPending: true } },
    query: { isPending: true, isError: false },
  } as unknown as ReturnType<typeof useSegmentReport>;
  const html = renderToStaticMarkup(
    <SegmentReportResults state={loading} kind="analysis" />,
  );
  expect(html).toContain("Saved splits");
  expect(html).not.toContain("Loading selected segment");
});
test("analysis omits the repeated selected segment title and its empty spacer", () => {
  const html = renderToStaticMarkup(
    <SegmentReportResults state={state()} kind="analysis" />,
  );
  expect(html).toContain("Saved splits");
  expect(html).not.toContain("<h2");
  expect(html).not.toContain(segmentFixture.title);
  expect(html).not.toContain("min-h-16");
});
