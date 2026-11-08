import { beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { splitAnalysisFixture } from "@/tests/fixtures/splits";
import { effortAttempt } from "@/tests/fixtures/effort";
import SegmentSplitEffortPicker from "./SegmentSplitEffortPicker";
const mocks = vi.hoisted(() => ({ pending: false, error: false }));
vi.mock("@/lib/useSegmentRideChoices", () => ({
  useSegmentRideChoices: () => ({
    value: "effort",
    efforts: [effortAttempt("effort")],
    year: "",
    select: vi.fn(),
    filter: vi.fn(),
    query: {
      isPending: mocks.pending,
      isFetchingNextPage: mocks.pending,
      isError: mocks.error,
      refetch: vi.fn(),
    },
  }),
}));
beforeEach(() => {
  mocks.pending = false;
  mocks.error = false;
});
test("places the filter after the dropdown and the selected activity action after the filter", () => {
  const html = renderToStaticMarkup(
    <SegmentSplitEffortPicker
      id="segment"
      selected={splitAnalysisFixture.selected}
    />,
  );
  expect(html.indexOf("</select>")).toBeLessThan(
    html.indexOf("Filter rides by year"),
  );
  expect(html.indexOf("Filter rides by year")).toBeLessThan(
    html.indexOf("View selected ride"),
  );
  expect(html).toContain('href="/activities/ride"');
});
test("loading the initial or additional ride pages adds no loading text or toolbar rows", () => {
  mocks.pending = true;
  const html = renderToStaticMarkup(<SegmentSplitEffortPicker id="segment" />);
  expect(html).not.toContain("Loading");
  expect(html).not.toMatch(/<p(?:\s|>)/);
  expect(html).toContain('disabled=""');
  expect(html).toContain("View selected ride");
});
test("failed ride reads remain retryable", () => {
  mocks.error = true;
  const html = renderToStaticMarkup(<SegmentSplitEffortPicker id="segment" />);
  expect(html).toContain("Rides could not be loaded.");
  expect(html).toContain("Retry");
});
